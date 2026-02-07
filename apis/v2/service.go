package v2

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	agents_v2 "github.com/va6996/travelingman/agents/v2"
	"github.com/va6996/travelingman/core/v2/analyzer"
	"github.com/va6996/travelingman/core/v2/differ"
	orm "github.com/va6996/travelingman/orm/v2"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm"
)

type TravelServiceServer struct {
	agent        agents_v2.TravelAgent
	db           *gorm.DB
	versionRepo  *orm.ItineraryVersionRepository
	lastSeenRepo *orm.UserLastSeenRepository
	lockRepo     *orm.BlockLockRepository
}

func NewTravelServiceServer(agent agents_v2.TravelAgent, db *gorm.DB) *TravelServiceServer {
	return &TravelServiceServer{
		agent:        agent,
		db:           db,
		versionRepo:  orm.NewItineraryVersionRepository(db),
		lastSeenRepo: orm.NewUserLastSeenRepository(db),
		lockRepo:     orm.NewBlockLockRepository(db),
	}
}

func (s *TravelServiceServer) Plan(ctx context.Context, req *connect.Request[pb_v2.PlanRequest]) (*connect.Response[pb_v2.PlanResponse], error) {
	execCtx, bp, err := s.agent.PlanNewTrip(ctx, req.Msg.Query)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// Serialize Blueprint
	bpBlob, err := proto.Marshal(bp)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal blueprint: %w", err))
	}

	// Serialize Context
	ctxBlob, err := proto.Marshal(execCtx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal execution context: %w", err))
	}

	// Store state in DB
	session := orm.Session{
		ExecutionID:   execCtx.ExecutionId,
		BlueprintID:   bp.Id,
		BlueprintBlob: bpBlob,
		ContextBlob:   ctxBlob,
	}

	if err := s.db.Create(&session).Error; err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to save session: %w", err))
	}

	// Create Initial Version
	version := &orm.ItineraryVersion{
		VersionID:       uuid.New().String(),
		ExecutionID:     execCtx.ExecutionId,
		ParentVersionID: nil,
		ContextBlob:     ctxBlob,
		BlueprintBlob:   bpBlob,
		Metadata:        "Initial Plan",
	}
	if err := s.versionRepo.Create(version); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to create version: %w", err))
	}

	return connect.NewResponse(&pb_v2.PlanResponse{
		Blueprint: bp,
		Context:   execCtx,
	}), nil
}

func (s *TravelServiceServer) Resume(ctx context.Context, req *connect.Request[pb_v2.ResumeRequest]) (*connect.Response[pb_v2.ResumeResponse], error) {
	// Retrieve State from DB
	var session orm.Session
	if err := s.db.First(&session, "execution_id = ?", req.Msg.ExecutionId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("execution context not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to retrieve session: %w", err))
	}

	// Unmarshal Blueprint
	bp := &pb_v2.Blueprint{}
	if err := proto.Unmarshal(session.BlueprintBlob, bp); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal blueprint: %w", err))
	}

	// Unmarshal Context
	prevCtx := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(session.ContextBlob, prevCtx); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal execution context: %w", err))
	}

	// Initialize user selections map if nil
	userSelections := prevCtx.GetUserSelections()
	if userSelections == nil {
		userSelections = make(map[string]string)
	}

	// Prepare Inputs
	inputs := req.Msg.Inputs
	if inputs == nil {
		inputs = make(map[string]*pb_v2.VariableValue)
	}

	// Handle Input (single selection)
	if req.Msg.Input != nil {
		// We assume this input is for the paused block
		// Block ID is req.Msg.BlockId
		// Key: "{block_id}.selection"
		key := fmt.Sprintf("%s.selection", req.Msg.BlockId)
		inputs[key] = req.Msg.Input

		// Also add the simple key (without prefix) for the block to find
		inputs["selection"] = req.Msg.Input

		// Track user attribution if user_id is provided
		if req.Msg.GetUserId() != "" {
			userSelections[key] = req.Msg.GetUserId()
		}
	}

	// Handle Inputs map - prefix keys with block_id for SELECT blocks
	// This ensures the SelectExecutor can find inputs like "block_id.selection"
	// Note: We must collect the prefixed keys first to avoid modifying the map while iterating
	if req.Msg.Inputs != nil && req.Msg.BlockId != "" {
		keysToAdd := make(map[string]*pb_v2.VariableValue)
		for k, v := range req.Msg.Inputs {
			prefixedKey := fmt.Sprintf("%s.%s", req.Msg.BlockId, k)
			if _, exists := inputs[prefixedKey]; !exists {
				keysToAdd[prefixedKey] = v
			}
		}
		// Now add the collected keys
		for k, v := range keysToAdd {
			inputs[k] = v
		}
	}

	// Update previous context with user selections
	prevCtx.UserSelections = userSelections

	newCtx, err := s.agent.ResumeTrip(ctx, bp, prevCtx, inputs)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// Preserve user selections from previous context
	if newCtx.UserSelections == nil {
		newCtx.UserSelections = make(map[string]string)
	}
	for k, v := range userSelections {
		newCtx.UserSelections[k] = v
	}

	// Serialize New Context
	newCtxBlob, err := proto.Marshal(newCtx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal new execution context: %w", err))
	}

	// Update Store
	session.ContextBlob = newCtxBlob
	if err := s.db.Save(&session).Error; err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to update session: %w", err))
	}

	// Create New Version
	latest, _ := s.versionRepo.GetLatestVersion(req.Msg.ExecutionId)
	var parentID *string
	if latest != nil {
		parentID = &latest.VersionID
	}

	version := &orm.ItineraryVersion{
		VersionID:       uuid.New().String(),
		ExecutionID:     newCtx.ExecutionId,
		ParentVersionID: parentID,
		ContextBlob:     newCtxBlob,
		BlueprintBlob:   session.BlueprintBlob,
		Metadata:        fmt.Sprintf("Resumed at block %s", req.Msg.BlockId),
	}
	if err := s.versionRepo.Create(version); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to create version: %w", err))
	}

	return connect.NewResponse(&pb_v2.ResumeResponse{
		Blueprint: bp,
		Context:   newCtx,
	}), nil
}

func (s *TravelServiceServer) GetVersionHistory(ctx context.Context, req *connect.Request[pb_v2.GetVersionHistoryRequest]) (*connect.Response[pb_v2.GetVersionHistoryResponse], error) {
	versions, err := s.versionRepo.GetHistory(req.Msg.ExecutionId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to get history: %w", err))
	}

	var pbVersions []*pb_v2.ItineraryVersion
	for _, v := range versions {
		parentID := ""
		if v.ParentVersionID != nil {
			parentID = *v.ParentVersionID
		}
		pbVersions = append(pbVersions, &pb_v2.ItineraryVersion{
			VersionId:       v.VersionID,
			ParentVersionId: parentID,
			Metadata:        v.Metadata,
			CreatedAt:       v.CreatedAt.Format(time.RFC3339),
		})
	}

	return connect.NewResponse(&pb_v2.GetVersionHistoryResponse{
		Versions: pbVersions,
	}), nil
}

func (s *TravelServiceServer) RevertToVersion(ctx context.Context, req *connect.Request[pb_v2.RevertToVersionRequest]) (*connect.Response[pb_v2.RevertToVersionResponse], error) {
	// 1. Get Target Version
	targetVersion, err := s.versionRepo.GetByVersionID(req.Msg.VersionId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("version not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to get version: %w", err))
	}

	// 2. Deserialize Context and Blueprint
	bp := &pb_v2.Blueprint{}
	if err := proto.Unmarshal(targetVersion.BlueprintBlob, bp); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal blueprint: %w", err))
	}

	execCtx := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(targetVersion.ContextBlob, execCtx); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context: %w", err))
	}

	// 3. Create NEW Version (Branching from target)
	newVersionID := uuid.New().String()
	newVersion := &orm.ItineraryVersion{
		VersionID:       newVersionID,
		ExecutionID:     req.Msg.ExecutionId,
		ParentVersionID: &targetVersion.VersionID,
		ContextBlob:     targetVersion.ContextBlob,
		BlueprintBlob:   targetVersion.BlueprintBlob,
		Metadata:        fmt.Sprintf("Reverted to version %s", targetVersion.VersionID),
	}

	if err := s.versionRepo.Create(newVersion); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to create revert version: %w", err))
	}

	// 4. Update the Active Session
	var session orm.Session
	if err := s.db.First(&session, "execution_id = ?", req.Msg.ExecutionId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("session not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to retrieve session: %w", err))
	}

	session.ContextBlob = targetVersion.ContextBlob
	session.BlueprintBlob = targetVersion.BlueprintBlob
	if err := s.db.Save(&session).Error; err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to update session: %w", err))
	}

	return connect.NewResponse(&pb_v2.RevertToVersionResponse{
		Blueprint: bp,
		Context:   execCtx,
	}), nil
}

func (s *TravelServiceServer) CompareVersions(ctx context.Context, req *connect.Request[pb_v2.CompareVersionsRequest]) (*connect.Response[pb_v2.CompareVersionsResponse], error) {
	// 1. Get Versions
	verA, err := s.versionRepo.GetByVersionID(req.Msg.VersionIdA)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("version A not found"))
	}
	verB, err := s.versionRepo.GetByVersionID(req.Msg.VersionIdB)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("version B not found"))
	}

	// 2. Deserialize Contexts
	ctxA := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(verA.ContextBlob, ctxA); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context A"))
	}
	ctxB := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(verB.ContextBlob, ctxB); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context B"))
	}

	// 3. Diff
	d := differ.New()
	diffs, err := d.Compare(ctxA, ctxB)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to compare: %w", err))
	}

	// 4. Analyze Ripple Effects (dependency trace)
	var rippleEffects []*pb_v2.RippleEffect
	if len(diffs) > 0 {
		// Use blueprint from version B (the newer version) for dependency analysis
		bpB := &pb_v2.Blueprint{}
		if err := proto.Unmarshal(verB.BlueprintBlob, bpB); err == nil {
			ra := analyzer.NewRippleAnalyzer(bpB)
			effects := ra.AnalyzeRipple(diffs)

			// Convert to proto format
			for _, effect := range effects {
				rippleEffects = append(rippleEffects, &pb_v2.RippleEffect{
					RootNodeId:        effect.RootNodeID,
					AffectedNodeIds:   effect.AffectedNodeIDs,
					ImpactDescription: effect.ImpactDescription,
					ChangeCategory:    effect.ChangeCategory,
				})
			}
		}
	}

	return connect.NewResponse(&pb_v2.CompareVersionsResponse{
		Diffs:         diffs,
		RippleEffects: rippleEffects,
	}), nil
}

func (s *TravelServiceServer) GetDiff(ctx context.Context, req *connect.Request[pb_v2.GetDiffRequest]) (*connect.Response[pb_v2.GetDiffResponse], error) {
	// 1. Get Versions
	verA, err := s.versionRepo.GetByVersionID(req.Msg.VersionIdA)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("version A not found"))
	}
	verB, err := s.versionRepo.GetByVersionID(req.Msg.VersionIdB)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("version B not found"))
	}

	// 2. Deserialize Contexts
	ctxA := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(verA.ContextBlob, ctxA); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context A"))
	}
	ctxB := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(verB.ContextBlob, ctxB); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context B"))
	}

	// 3. Diff
	d := differ.New()
	diffs, err := d.Compare(ctxA, ctxB)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to compare: %w", err))
	}

	// 4. Analyze Ripple Effects
	var rippleEffects []*pb_v2.RippleEffect
	if len(diffs) > 0 {
		bpB := &pb_v2.Blueprint{}
		if err := proto.Unmarshal(verB.BlueprintBlob, bpB); err == nil {
			ra := analyzer.NewRippleAnalyzer(bpB)
			effects := ra.AnalyzeRipple(diffs)

			for _, effect := range effects {
				rippleEffects = append(rippleEffects, &pb_v2.RippleEffect{
					RootNodeId:        effect.RootNodeID,
					AffectedNodeIds:   effect.AffectedNodeIDs,
					ImpactDescription: effect.ImpactDescription,
					ChangeCategory:    effect.ChangeCategory,
				})
			}
		}
	}

	// 5. Get user's last seen version
	lastSeenVersionID, _ := s.lastSeenRepo.GetLastSeenVersion(req.Msg.ExecutionId, req.Msg.UserId)

	return connect.NewResponse(&pb_v2.GetDiffResponse{
		Diffs:             diffs,
		RippleEffects:     rippleEffects,
		LastSeenVersionId: lastSeenVersionID,
	}), nil
}

func (s *TravelServiceServer) MarkAsSeen(ctx context.Context, req *connect.Request[pb_v2.MarkAsSeenRequest]) (*connect.Response[pb_v2.MarkAsSeenResponse], error) {
	err := s.lastSeenRepo.MarkAsSeen(req.Msg.ExecutionId, req.Msg.UserId, req.Msg.VersionId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to mark as seen: %w", err))
	}

	return connect.NewResponse(&pb_v2.MarkAsSeenResponse{
		Success: true,
	}), nil
}

const lockDuration = 5 * time.Minute

func (s *TravelServiceServer) AcquireLock(ctx context.Context, req *connect.Request[pb_v2.AcquireLockRequest]) (*connect.Response[pb_v2.AcquireLockResponse], error) {
	// Clean up expired locks first
	if err := s.lockRepo.CleanupExpiredLocks(req.Msg.ExecutionId); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to cleanup locks: %w", err))
	}

	// Try to acquire lock - use userID as userName for simplicity
	lock, err := s.lockRepo.AcquireLock(req.Msg.ExecutionId, req.Msg.BlockId, req.Msg.UserId, req.Msg.UserId, lockDuration)
	if err != nil {
		if err == orm.ErrLockAlreadyHeld {
			// Get the existing lock to return who holds it
			existingLock, _ := s.lockRepo.GetLock(req.Msg.ExecutionId, req.Msg.BlockId)
			lockedBy := ""
			if existingLock != nil {
				lockedBy = existingLock.LockedBy
			}
			return connect.NewResponse(&pb_v2.AcquireLockResponse{
				Success:  false,
				LockedBy: lockedBy,
			}), nil
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to acquire lock: %w", err))
	}

	return connect.NewResponse(&pb_v2.AcquireLockResponse{
		Success:   true,
		LockId:    lock.LockID,
		ExpiresAt: lock.ExpiresAt.Unix(),
	}), nil
}

func (s *TravelServiceServer) ReleaseLock(ctx context.Context, req *connect.Request[pb_v2.ReleaseLockRequest]) (*connect.Response[pb_v2.ReleaseLockResponse], error) {
	err := s.lockRepo.ReleaseLock(req.Msg.ExecutionId, req.Msg.BlockId, req.Msg.UserId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("lock not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to release lock: %w", err))
	}

	return connect.NewResponse(&pb_v2.ReleaseLockResponse{
		Success: true,
	}), nil
}

func (s *TravelServiceServer) GetLocks(ctx context.Context, req *connect.Request[pb_v2.GetLocksRequest]) (*connect.Response[pb_v2.GetLocksResponse], error) {
	locks, err := s.lockRepo.GetAllLocksForExecution(req.Msg.ExecutionId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to get locks: %w", err))
	}

	var pbLocks []*pb_v2.BlockLockInfo
	for _, lock := range locks {
		pbLocks = append(pbLocks, &pb_v2.BlockLockInfo{
			LockId:    lock.LockID,
			BlockId:   lock.BlockID,
			LockedBy:  lock.LockedBy,
			ExpiresAt: lock.ExpiresAt.Unix(),
		})
	}

	return connect.NewResponse(&pb_v2.GetLocksResponse{
		Locks: pbLocks,
	}), nil
}
