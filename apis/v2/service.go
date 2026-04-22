package v2

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	agents_v2 "github.com/va6996/travelingman/agents/v2"
	"github.com/va6996/travelingman/core/v2/analyzer"
	"github.com/va6996/travelingman/core/v2/differ"
	"github.com/va6996/travelingman/log"
	orm "github.com/va6996/travelingman/orm/v2"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	"gorm.io/gorm"
)

type TravelServiceServer struct {
	agent        agents_v2.TravelAgent
	intentAgent  *agents_v2.IntentAgent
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

func NewIntentServiceServer(intentAgent *agents_v2.IntentAgent, db *gorm.DB) *TravelServiceServer {
	return &TravelServiceServer{
		intentAgent:  intentAgent,
		agent:        intentAgent,
		db:           db,
		versionRepo:  orm.NewItineraryVersionRepository(db),
		lastSeenRepo: orm.NewUserLastSeenRepository(db),
		lockRepo:     orm.NewBlockLockRepository(db),
	}
}

func (s *TravelServiceServer) Plan(ctx context.Context, req *connect.Request[pb_v2.PlanRequest]) (*connect.Response[pb_v2.PlanResponse], error) {
	log.Debugf(ctx, "V2 Plan endpoint called with query: %s", req.Msg.Query)
	execCtx, bp, err := s.agent.PlanNewTrip(ctx, req.Msg.Query)
	if err != nil {
		log.Errorf(ctx, "V2 Plan failed: %v", err)
		return nil, err
	}
	log.Infof(ctx, "V2 Plan succeeded, execution ID: %s, blocks: %d", execCtx.ExecutionId, len(bp.Blocks))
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

func (s *TravelServiceServer) PlanMock(ctx context.Context, req *connect.Request[pb_v2.PlanRequest]) (*connect.Response[pb_v2.PlanResponse], error) {
	log.Debugf(ctx, "V2 PlanMock endpoint called with query: %s (MOCK DATA)", req.Msg.Query)

	executionID := uuid.New().String()

	execCtx := &pb_v2.ExecutionContext{
		ExecutionId:    executionID,
		BlueprintId:    "",
		IsPaused:       true,
		PauseReason:    "waiting_for_selection",
		CurrentBlockId: "block_select_flight",
		Variables: map[string]*pb_v2.VariableValue{
			"origin": {
				Type: pb_v2.VariableType_VAR_TYPE_LOCATION,
				Value: &pb_v2.VariableValue_LocationVal{
					LocationVal: &pb.Location{
						City:      "San Francisco",
						IataCodes: []string{"SFO"},
					},
				},
			},
			"destination": {
				Type: pb_v2.VariableType_VAR_TYPE_LOCATION,
				Value: &pb_v2.VariableValue_LocationVal{
					LocationVal: &pb.Location{
						City:      "New York",
						IataCodes: []string{"JFK"},
					},
				},
			},
			"departure_date": {
				Type:  pb_v2.VariableType_VAR_TYPE_DATE,
				Value: &pb_v2.VariableValue_DateVal{DateVal: "2026-03-15"},
			},
			"return_date": {
				Type:  pb_v2.VariableType_VAR_TYPE_DATE,
				Value: &pb_v2.VariableValue_DateVal{DateVal: "2026-03-20"},
			},
			"block_search_flight.flight_options": {
				Type: pb_v2.VariableType_VAR_TYPE_OBJECT,
				Value: &pb_v2.VariableValue_ObjectVal{
					ObjectVal: &structpb.Struct{
						Fields: map[string]*structpb.Value{
							"values": {
								Kind: &structpb.Value_ListValue{
									ListValue: &structpb.ListValue{
										Values: []*structpb.Value{
											{Kind: &structpb.Value_StructValue{StructValue: &structpb.Struct{
												Fields: map[string]*structpb.Value{
													"carrierCode":   {Kind: &structpb.Value_StringValue{StringValue: "UA"}},
													"flightNumber":  {Kind: &structpb.Value_StringValue{StringValue: "1234"}},
													"departureTime": {Kind: &structpb.Value_StringValue{StringValue: "2026-03-15T10:00:00Z"}},
													"cost":          {Kind: &structpb.Value_NumberValue{NumberValue: 450.00}},
													"currency":      {Kind: &structpb.Value_StringValue{StringValue: "USD"}},
												},
											}}},
											{Kind: &structpb.Value_StructValue{StructValue: &structpb.Struct{
												Fields: map[string]*structpb.Value{
													"carrierCode":   {Kind: &structpb.Value_StringValue{StringValue: "AA"}},
													"flightNumber":  {Kind: &structpb.Value_StringValue{StringValue: "5678"}},
													"departureTime": {Kind: &structpb.Value_StringValue{StringValue: "2026-03-15T12:00:00Z"}},
													"cost":          {Kind: &structpb.Value_NumberValue{NumberValue: 525.00}},
													"currency":      {Kind: &structpb.Value_StringValue{StringValue: "USD"}},
												},
											}}},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		UserSelections: make(map[string]string),
		BlockHistory: map[string]*pb_v2.BlockExecutionRecord{
			"block_start": {
				ExecutedAt:    time.Now().Unix(),
				ChangedFields: map[string]string{},
			},
			"block_search_flight": {
				ExecutedAt: time.Now().Unix(),
				Outputs: map[string]*pb_v2.VariableValue{
					"flight_options": {
						Type: pb_v2.VariableType_VAR_TYPE_OBJECT,
					},
				},
				ChangedFields: map[string]string{"flight_options": ""},
			},
		},
	}

	bp := &pb_v2.Blueprint{
		Id:          uuid.New().String(),
		Name:        "Mock Travel Plan",
		Description: "A mock travel plan for testing",
		Blocks: []*pb_v2.Block{
			{
				Id:   "block_start",
				Type: pb_v2.BlockType_BLOCK_TYPE_START,
				Name: "Start",
				Next: map[string]string{"default": "block_search_flight"},
			},
			{
				Id:   "block_search_flight",
				Type: pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
				Name: "Search Flights",
				Inputs: map[string]*pb_v2.Argument{
					"origin":      {Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "origin"}}},
					"destination": {Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "destination"}}},
					"date":        {Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "departure_date"}}},
				},
				Outputs: map[string]*pb_v2.VariableDefinition{
					"flight_options": {
						Name:        "flight_options",
						Type:        pb_v2.VariableType_VAR_TYPE_TRANSPORT,
						Description: "Available flight options",
					},
				},
				Next: map[string]string{"default": "block_select_flight"},
			},
			{
				Id:   "block_select_flight",
				Type: pb_v2.BlockType_BLOCK_TYPE_SELECT,
				Name: "Select Flight",
				Inputs: map[string]*pb_v2.Argument{
					"options": {Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "block_search_flight.flight_options"}}},
				},
				Outputs: map[string]*pb_v2.VariableDefinition{
					"selection": {
						Name:        "selection",
						Type:        pb_v2.VariableType_VAR_TYPE_TRANSPORT,
						Description: "Selected flight",
					},
				},
				Next: map[string]string{"default": "block_search_hotel"},
			},
			{
				Id:   "block_search_hotel",
				Type: pb_v2.BlockType_BLOCK_TYPE_SEARCH_HOTEL,
				Name: "Search Hotels",
				Inputs: map[string]*pb_v2.Argument{
					"location":  {Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "destination"}}},
					"check_in":  {Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "departure_date"}}},
					"check_out": {Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "return_date"}}},
				},
				Outputs: map[string]*pb_v2.VariableDefinition{
					"hotel_options": {
						Name:        "hotel_options",
						Type:        pb_v2.VariableType_VAR_TYPE_LIST,
						Description: "Available hotel options",
					},
				},
				Next: map[string]string{"default": "block_select_hotel"},
			},
			{
				Id:   "block_select_hotel",
				Type: pb_v2.BlockType_BLOCK_TYPE_SELECT,
				Name: "Select Hotel",
				Inputs: map[string]*pb_v2.Argument{
					"options": {Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "block_search_hotel.hotel_options"}}},
				},
				Outputs: map[string]*pb_v2.VariableDefinition{
					"selection": {
						Name:        "selection",
						Type:        pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
						Description: "Selected hotel",
					},
				},
				Next: map[string]string{"default": "block_return"},
			},
			{
				Id:   "block_return",
				Type: pb_v2.BlockType_BLOCK_TYPE_RETURN,
				Name: "Complete",
				Next: map[string]string{},
			},
		},
		GlobalInputs: map[string]*pb_v2.VariableValue{
			"origin":         execCtx.Variables["origin"],
			"destination":    execCtx.Variables["destination"],
			"departure_date": execCtx.Variables["departure_date"],
			"return_date":    execCtx.Variables["return_date"],
		},
		StartBlockId: "block_start",
	}

	log.Infof(ctx, "V2 PlanMock succeeded, execution ID: %s, blocks: %d", execCtx.ExecutionId, len(bp.Blocks))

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
		Metadata:        "Initial Plan (Mock)",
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
	log.Debugf(ctx, "V2 Resume endpoint called for execution: %s, block: %s", req.Msg.ExecutionId, req.Msg.BlockId)

	// Log what we received
	if req.Msg.Input != nil {
		log.Debugf(ctx, "V2 Resume: received input with type: %v", req.Msg.Input.Type)
	} else {
		log.Debugf(ctx, "V2 Resume: input is nil")
	}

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

// ==================== Scenario Management ====================

func (s *TravelServiceServer) GetScenarios(ctx context.Context, req *connect.Request[pb_v2.GetScenariosRequest]) (*connect.Response[pb_v2.GetScenariosResponse], error) {
	// 1. Get Session
	var session orm.Session
	if err := s.db.First(&session, "execution_id = ?", req.Msg.ExecutionId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("execution context not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to retrieve session: %w", err))
	}

	// 2. Unmarshal Context
	execCtx := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(session.ContextBlob, execCtx); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context: %w", err))
	}

	// 3. Build ScenarioInfo list from execution context
	var scenarios []*pb_v2.ScenarioInfo

	// If no explicit scenarios, return primary scenario
	if len(execCtx.ActiveScenarios) == 0 {
		scenarios = append(scenarios, &pb_v2.ScenarioInfo{
			ScenarioId: "primary",
			IsPrimary:  true,
			TotalCost:  calculateTotalCost(execCtx.Variables),
			Currency:   extractCurrency(execCtx.Variables),
			Summary:    buildScenarioSummary(execCtx.Variables),
		})
	} else {
		for _, scenarioID := range execCtx.ActiveScenarios {
			isPrimary := scenarioID == "primary"
			sourceBlock := ""
			if execCtx.ScenarioSourceBlocks != nil {
				sourceBlock = execCtx.ScenarioSourceBlocks[scenarioID]
			}

			// Extract scenario-specific variables (those prefixed with scenario ID)
			scenarioVars := extractScenarioVariables(execCtx.Variables, scenarioID)

			scenarios = append(scenarios, &pb_v2.ScenarioInfo{
				ScenarioId:    scenarioID,
				SourceBlockId: sourceBlock,
				IsPrimary:     isPrimary,
				TotalCost:     calculateTotalCost(scenarioVars),
				Currency:      extractCurrency(scenarioVars),
				Summary:       buildScenarioSummary(scenarioVars),
			})
		}
	}

	return connect.NewResponse(&pb_v2.GetScenariosResponse{
		Scenarios:      scenarios,
		ActiveScenario: execCtx.CurrentScenario,
	}), nil
}

func (s *TravelServiceServer) PromoteScenario(ctx context.Context, req *connect.Request[pb_v2.PromoteScenarioRequest]) (*connect.Response[pb_v2.PromoteScenarioResponse], error) {
	// 1. Get Session
	var session orm.Session
	if err := s.db.First(&session, "execution_id = ?", req.Msg.ExecutionId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("execution context not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to retrieve session: %w", err))
	}

	// 2. Unmarshal Blueprint and Context
	bp := &pb_v2.Blueprint{}
	if err := proto.Unmarshal(session.BlueprintBlob, bp); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal blueprint: %w", err))
	}

	execCtx := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(session.ContextBlob, execCtx); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context: %w", err))
	}

	// 3. Promote the scenario
	// Move promoted scenario variables to primary scope
	promotedVars := extractScenarioVariables(execCtx.Variables, req.Msg.ScenarioId)
	for k, v := range promotedVars {
		execCtx.Variables[k] = v
	}

	// Update active scenarios - keep promoted as primary, others as alternatives
	newActiveScenarios := []string{"primary"}
	for _, id := range execCtx.ActiveScenarios {
		if id != req.Msg.ScenarioId && id != "primary" {
			newActiveScenarios = append(newActiveScenarios, id)
		}
	}
	execCtx.ActiveScenarios = newActiveScenarios
	execCtx.CurrentScenario = "primary"

	// 4. Serialize and save
	ctxBlob, err := proto.Marshal(execCtx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal context: %w", err))
	}

	session.ContextBlob = ctxBlob
	if err := s.db.Save(&session).Error; err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to save session: %w", err))
	}

	// 5. Create new version
	latest, _ := s.versionRepo.GetLatestVersion(req.Msg.ExecutionId)
	var parentID *string
	if latest != nil {
		parentID = &latest.VersionID
	}

	newVersionID := uuid.New().String()
	version := &orm.ItineraryVersion{
		VersionID:       newVersionID,
		ExecutionID:     req.Msg.ExecutionId,
		ParentVersionID: parentID,
		ContextBlob:     ctxBlob,
		BlueprintBlob:   session.BlueprintBlob,
		Metadata:        fmt.Sprintf("Promoted scenario %s", req.Msg.ScenarioId),
	}
	if err := s.versionRepo.Create(version); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to create version: %w", err))
	}

	return connect.NewResponse(&pb_v2.PromoteScenarioResponse{
		Blueprint:    bp,
		Context:      execCtx,
		NewVersionId: newVersionID,
	}), nil
}

func (s *TravelServiceServer) CompareScenarios(ctx context.Context, req *connect.Request[pb_v2.CompareScenariosRequest]) (*connect.Response[pb_v2.CompareScenariosResponse], error) {
	// 1. Get Session
	var session orm.Session
	if err := s.db.First(&session, "execution_id = ?", req.Msg.ExecutionId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("execution context not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to retrieve session: %w", err))
	}

	// 2. Unmarshal Context
	execCtx := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(session.ContextBlob, execCtx); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context: %w", err))
	}

	// 3. Build comparisons for requested scenarios
	var comparisons []*pb_v2.ScenarioComparison
	allKeys := make(map[string]bool)

	for _, scenarioID := range req.Msg.ScenarioIds {
		scenarioVars := extractScenarioVariables(execCtx.Variables, scenarioID)

		// Track all keys for diff detection
		for k := range scenarioVars {
			allKeys[k] = true
		}

		comparisons = append(comparisons, &pb_v2.ScenarioComparison{
			ScenarioId: scenarioID,
			Variables:  scenarioVars,
			TotalCost:  calculateTotalCost(scenarioVars),
			Currency:   extractCurrency(scenarioVars),
		})
	}

	// 4. Find differing fields
	var differingFields []string
	for key := range allKeys {
		values := make(map[string]string)
		for _, comp := range comparisons {
			if v, ok := comp.Variables[key]; ok {
				values[comp.ScenarioId] = variableValueToString(v)
			} else {
				values[comp.ScenarioId] = ""
			}
		}

		// Check if values differ across scenarios
		firstVal := ""
		differs := false
		for _, v := range values {
			if firstVal == "" {
				firstVal = v
			} else if v != firstVal {
				differs = true
				break
			}
		}
		if differs {
			differingFields = append(differingFields, key)
		}
	}

	return connect.NewResponse(&pb_v2.CompareScenariosResponse{
		Scenarios:       comparisons,
		DifferingFields: differingFields,
	}), nil
}

func (s *TravelServiceServer) ResumeWithScenario(ctx context.Context, req *connect.Request[pb_v2.ResumeWithScenarioRequest]) (*connect.Response[pb_v2.ResumeWithScenarioResponse], error) {
	// 1. Get Session
	var session orm.Session
	if err := s.db.First(&session, "execution_id = ?", req.Msg.ExecutionId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("execution context not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to retrieve session: %w", err))
	}

	// 2. Unmarshal Blueprint and Context
	bp := &pb_v2.Blueprint{}
	if err := proto.Unmarshal(session.BlueprintBlob, bp); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal blueprint: %w", err))
	}

	prevCtx := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(session.ContextBlob, prevCtx); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context: %w", err))
	}

	// 3. Set current scenario and prepare inputs
	prevCtx.CurrentScenario = req.Msg.ScenarioId

	inputs := req.Msg.Inputs
	if inputs == nil {
		inputs = make(map[string]*pb_v2.VariableValue)
	}

	// Prefix inputs with block_id if provided
	if req.Msg.BlockId != "" {
		keysToAdd := make(map[string]*pb_v2.VariableValue)
		for k, v := range req.Msg.Inputs {
			prefixedKey := fmt.Sprintf("%s.%s", req.Msg.BlockId, k)
			if _, exists := inputs[prefixedKey]; !exists {
				keysToAdd[prefixedKey] = v
			}
		}
		for k, v := range keysToAdd {
			inputs[k] = v
		}
	}

	// Track user attribution
	if req.Msg.UserId != "" && req.Msg.BlockId != "" {
		if prevCtx.UserSelections == nil {
			prevCtx.UserSelections = make(map[string]string)
		}
		key := fmt.Sprintf("%s.selection", req.Msg.BlockId)
		prevCtx.UserSelections[key] = req.Msg.UserId
	}

	// 4. Resume via agent
	newCtx, err := s.agent.ResumeTrip(ctx, bp, prevCtx, inputs)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// 5. Save updated context
	ctxBlob, err := proto.Marshal(newCtx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal context: %w", err))
	}

	session.ContextBlob = ctxBlob
	if err := s.db.Save(&session).Error; err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to save session: %w", err))
	}

	// 6. Create version
	latest, _ := s.versionRepo.GetLatestVersion(req.Msg.ExecutionId)
	var parentID *string
	if latest != nil {
		parentID = &latest.VersionID
	}

	version := &orm.ItineraryVersion{
		VersionID:       uuid.New().String(),
		ExecutionID:     req.Msg.ExecutionId,
		ParentVersionID: parentID,
		ContextBlob:     ctxBlob,
		BlueprintBlob:   session.BlueprintBlob,
		Metadata:        fmt.Sprintf("Resumed scenario %s at block %s", req.Msg.ScenarioId, req.Msg.BlockId),
	}
	if err := s.versionRepo.Create(version); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to create version: %w", err))
	}

	return connect.NewResponse(&pb_v2.ResumeWithScenarioResponse{
		Blueprint: bp,
		Context:   newCtx,
	}), nil
}

// ==================== Helper Functions ====================

// extractScenarioVariables extracts variables belonging to a specific scenario
func extractScenarioVariables(allVars map[string]*pb_v2.VariableValue, scenarioID string) map[string]*pb_v2.VariableValue {
	result := make(map[string]*pb_v2.VariableValue)

	prefix := scenarioID + "."
	for k, v := range allVars {
		// Include variables that are:
		// 1. Prefixed with the scenario ID
		// 2. Global variables (no scenario prefix) when looking at primary
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			// Strip the scenario prefix for cleaner output
			cleanKey := k[len(prefix):]
			result[cleanKey] = v
		} else if scenarioID == "primary" && !hasScenarioPrefix(k) {
			result[k] = v
		}
	}

	return result
}

// hasScenarioPrefix checks if a key has a scenario prefix
func hasScenarioPrefix(key string) bool {
	return len(key) > 9 && key[:9] == "scenario_"
}

// calculateTotalCost sums up cost.value from all variables
func calculateTotalCost(vars map[string]*pb_v2.VariableValue) float64 {
	var total float64
	for _, v := range vars {
		if v == nil {
			continue
		}
		// Check for transport cost
		if t := v.GetTransportVal(); t != nil && t.Cost != nil {
			total += t.Cost.Value
		}
		// Check for accommodation cost
		if a := v.GetAccommodationVal(); a != nil && a.Cost != nil {
			total += a.Cost.Value
		}
	}
	return total
}

// extractCurrency finds the currency from variables
func extractCurrency(vars map[string]*pb_v2.VariableValue) string {
	for _, v := range vars {
		if v == nil {
			continue
		}
		if t := v.GetTransportVal(); t != nil && t.Cost != nil && t.Cost.Currency != "" {
			return t.Cost.Currency
		}
		if a := v.GetAccommodationVal(); a != nil && a.Cost != nil && a.Cost.Currency != "" {
			return a.Cost.Currency
		}
	}
	return "USD"
}

// buildScenarioSummary creates a human-readable summary of key scenario attributes
func buildScenarioSummary(vars map[string]*pb_v2.VariableValue) map[string]string {
	summary := make(map[string]string)

	for key, v := range vars {
		if v == nil {
			continue
		}

		// Extract key dates and locations
		if t := v.GetTransportVal(); t != nil {
			if t.GetFlight() != nil {
				if key == "selection" || (len(key) > 10 && key[len(key)-10:] == ".selection") {
					if t.OriginLocation != nil && len(t.OriginLocation.IataCodes) > 0 {
						summary["origin"] = t.OriginLocation.IataCodes[0]
					}
					if t.DestinationLocation != nil && len(t.DestinationLocation.IataCodes) > 0 {
						summary["destination"] = t.DestinationLocation.IataCodes[0]
					}
					if t.GetFlight().DepartureTime != nil {
						summary["departure"] = t.GetFlight().DepartureTime.AsTime().Format("2006-01-02")
					}
				}
			}
		}

		if a := v.GetAccommodationVal(); a != nil {
			if key == "selection" || (len(key) > 10 && key[len(key)-10:] == ".selection") {
				if a.Name != "" {
					summary["hotel"] = a.Name
				}
				if a.CheckIn != nil {
					summary["check_in"] = a.CheckIn.AsTime().Format("2006-01-02")
				}
				if a.CheckOut != nil {
					summary["check_out"] = a.CheckOut.AsTime().Format("2006-01-02")
				}
			}
		}
	}

	return summary
}

// variableValueToString converts a VariableValue to a comparable string
func variableValueToString(v *pb_v2.VariableValue) string {
	if v == nil {
		return ""
	}

	switch v.Type {
	case pb_v2.VariableType_VAR_TYPE_STRING:
		return v.GetStringVal()
	case pb_v2.VariableType_VAR_TYPE_INT:
		return fmt.Sprintf("%d", v.GetIntVal())
	case pb_v2.VariableType_VAR_TYPE_BOOL:
		return fmt.Sprintf("%t", v.GetBoolVal())
	default:
		return fmt.Sprintf("%v", v)
	}
}

func (s *TravelServiceServer) GenerateIntent(ctx context.Context, req *connect.Request[pb_v2.GenerateIntentRequest]) (*connect.Response[pb_v2.GenerateIntentResponse], error) {
	log.Debugf(ctx, "GenerateIntent called with query: %s", req.Msg.Query)

	if s.intentAgent == nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("intent agent not configured"))
	}

	// Try to generate intent with potential clarification
	result, err := s.intentAgent.GenerateWithClarification(ctx, req.Msg.Query)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// Return either intent or clarification needed
	if result.ClarificationNeeded != nil {
		log.Infof(ctx, "Returning clarification needed with %d questions", len(result.ClarificationNeeded.Questions))
		return connect.NewResponse(&pb_v2.GenerateIntentResponse{
			Result: &pb_v2.GenerateIntentResponse_ClarificationNeeded{
				ClarificationNeeded: result.ClarificationNeeded,
			},
		}), nil
	}

	return connect.NewResponse(&pb_v2.GenerateIntentResponse{
		Result: &pb_v2.GenerateIntentResponse_Intent{
			Intent: result.Intent,
		},
	}), nil
}

func (s *TravelServiceServer) PreviewPlan(ctx context.Context, req *connect.Request[pb_v2.PreviewPlanRequest]) (*connect.Response[pb_v2.PreviewPlanResponse], error) {
	log.Debugf(ctx, "PreviewPlan called for intent: %s", req.Msg.Intent.Name)

	if s.intentAgent == nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("intent agent not configured"))
	}

	blueprint, err := s.intentAgent.PreviewPlan(ctx, req.Msg.Intent)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	preview := &pb_v2.IntentExecution{
		ExecutionId: uuid.New().String(),
		IntentId:    blueprint.Id,
		State:       pb_v2.ExecutionState_EXECUTION_STATE_PENDING,
	}

	return connect.NewResponse(&pb_v2.PreviewPlanResponse{
		Blueprint: blueprint,
		Preview:   preview,
	}), nil
}

func (s *TravelServiceServer) ExecuteIntent(ctx context.Context, req *connect.Request[pb_v2.ExecuteIntentRequest]) (*connect.Response[pb_v2.ExecuteIntentResponse], error) {
	log.Debugf(ctx, "ExecuteIntent called for intent: %s", req.Msg.Intent.Name)

	if s.intentAgent == nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("intent agent not configured"))
	}

	execCtx, blueprint, err := s.intentAgent.ExecuteIntent(ctx, req.Msg.Intent)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	bpBlob, err := proto.Marshal(blueprint)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal blueprint: %w", err))
	}

	ctxBlob, err := proto.Marshal(execCtx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal context: %w", err))
	}

	session := &orm.Session{
		ExecutionID:   execCtx.ExecutionId,
		BlueprintID:   blueprint.Id,
		BlueprintBlob: bpBlob,
		ContextBlob:   ctxBlob,
	}

	if err := s.db.Create(session).Error; err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to save session: %w", err))
	}

	execution := &pb_v2.IntentExecution{
		ExecutionId: execCtx.ExecutionId,
		IntentId:    blueprint.Id,
		State:       pb_v2.ExecutionState_EXECUTION_STATE_RUNNING,
	}

	if execCtx.IsPaused {
		execution.State = pb_v2.ExecutionState_EXECUTION_STATE_PAUSED
		execution.PauseReason = pb_v2.PauseReason(pb_v2.PauseReason_value[execCtx.PauseReason])
	}

	return connect.NewResponse(&pb_v2.ExecuteIntentResponse{
		Blueprint: blueprint,
		Execution: execution,
	}), nil
}

func (s *TravelServiceServer) ContinueExecution(ctx context.Context, req *connect.Request[pb_v2.ContinueExecutionRequest]) (*connect.Response[pb_v2.ContinueExecutionResponse], error) {
	log.Debugf(ctx, "ContinueExecution called for execution: %s", req.Msg.ExecutionId)

	var session orm.Session
	if err := s.db.First(&session, "execution_id = ?", req.Msg.ExecutionId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("execution not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to retrieve session: %w", err))
	}

	bp := &pb_v2.Blueprint{}
	if err := proto.Unmarshal(session.BlueprintBlob, bp); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal blueprint: %w", err))
	}

	prevCtx := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(session.ContextBlob, prevCtx); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context: %w", err))
	}

	agent := s.agent
	if s.intentAgent != nil {
		agent = s.intentAgent
	}

	newCtx, err := agent.ResumeTrip(ctx, bp, prevCtx, req.Msg.Inputs)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	newCtxBlob, err := proto.Marshal(newCtx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal context: %w", err))
	}

	session.ContextBlob = newCtxBlob
	if err := s.db.Save(&session).Error; err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to update session: %w", err))
	}

	execution := &pb_v2.IntentExecution{
		ExecutionId: newCtx.ExecutionId,
		IntentId:    bp.Id,
		State:       pb_v2.ExecutionState_EXECUTION_STATE_RUNNING,
	}

	if newCtx.IsPaused {
		execution.State = pb_v2.ExecutionState_EXECUTION_STATE_PAUSED
	}

	return connect.NewResponse(&pb_v2.ContinueExecutionResponse{
		Blueprint: bp,
		Execution: execution,
	}), nil
}

func (s *TravelServiceServer) UpdateIntentViaChat(ctx context.Context, req *connect.Request[pb_v2.ChatUpdateRequest]) (*connect.Response[pb_v2.ChatUpdateResponse], error) {
	log.Debugf(ctx, "UpdateIntentViaChat called for execution: %s with message: %s", req.Msg.ExecutionId, req.Msg.Message)

	if s.intentAgent == nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("intent agent not configured"))
	}

	var session orm.Session
	if err := s.db.First(&session, "execution_id = ?", req.Msg.ExecutionId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("execution not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to retrieve session: %w", err))
	}

	bp := &pb_v2.Blueprint{}
	if err := proto.Unmarshal(session.BlueprintBlob, bp); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal blueprint: %w", err))
	}

	prevCtx := &pb_v2.ExecutionContext{}
	if err := proto.Unmarshal(session.ContextBlob, prevCtx); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal context: %w", err))
	}

	intent := s.reconstructIntentFromBlueprint(bp, prevCtx)

	update := &pb_v2.IntentUpdate{
		Update: &pb_v2.IntentUpdate_NaturalLanguage{
			NaturalLanguage: req.Msg.Message,
		},
	}

	updatedIntent, err := s.intentAgent.UpdateIntent(ctx, intent, update)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to update intent: %w", err))
	}

	newBlueprint, err := s.intentAgent.PreviewPlan(ctx, updatedIntent)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to compile updated intent: %w", err))
	}

	execCtx, err := s.intentAgent.ResumeTrip(ctx, newBlueprint, prevCtx, nil)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to execute updated intent: %w", err))
	}

	newCtxBlob, err := proto.Marshal(execCtx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal context: %w", err))
	}

	newBpBlob, err := proto.Marshal(newBlueprint)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal blueprint: %w", err))
	}

	session.BlueprintBlob = newBpBlob
	session.ContextBlob = newCtxBlob
	if err := s.db.Save(&session).Error; err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to update session: %w", err))
	}

	execution := &pb_v2.IntentExecution{
		ExecutionId: execCtx.ExecutionId,
		IntentId:    newBlueprint.Id,
		State:       pb_v2.ExecutionState_EXECUTION_STATE_RUNNING,
	}

	return connect.NewResponse(&pb_v2.ChatUpdateResponse{
		Intent:    updatedIntent,
		Blueprint: newBlueprint,
		Execution: execution,
	}), nil
}

func (s *TravelServiceServer) reconstructIntentFromBlueprint(bp *pb_v2.Blueprint, execCtx *pb_v2.ExecutionContext) *pb_v2.Intent {
	intent := &pb_v2.Intent{
		Version:     "2.0",
		Name:        bp.Name,
		Preferences: &pb_v2.Preferences{},
		Segments:    make(map[string]*pb_v2.Segment),
	}

	for _, block := range bp.Blocks {
		switch block.Type {
		case pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT:
			segName := strings.TrimPrefix(block.Id, "search_")
			from := getLiteralInput(block, "origin")
			to := getLiteralInput(block, "destination")
			date := getLiteralInput(block, "date")
			intent.Segments[segName] = &pb_v2.Segment{
				Type: pb_v2.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb_v2.Segment_Flight{
					Flight: &pb_v2.FlightSegment{
						From: from,
						To:   to,
						Date: date,
					},
				},
			}
		case pb_v2.BlockType_BLOCK_TYPE_SEARCH_HOTEL:
			segName := strings.TrimPrefix(block.Id, "search_")
			location := getLiteralInput(block, "location")
			intent.Segments[segName] = &pb_v2.Segment{
				Type: pb_v2.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb_v2.Segment_Hotel{
					Hotel: &pb_v2.HotelSegment{
						Location: location,
					},
				},
			}
		}
	}

	return intent
}

func getLiteralInput(block *pb_v2.Block, name string) string {
	if arg, ok := block.Inputs[name]; ok {
		if lit := arg.GetLiteral(); lit != "" {
			return lit
		}
	}
	return ""
}
