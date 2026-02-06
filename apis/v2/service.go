package v2

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	agents_v2 "github.com/va6996/travelingman/agents/v2"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
)

type TravelServiceServer struct {
	agent *agents_v2.TravelAgentV2
	// We need a persistence layer to store/retrieve ExecutionContext by ID
	// For now, in-memory map?
	contexts   map[string]*pb_v2.ExecutionContext
	blueprints map[string]*pb_v2.Blueprint
}

func NewTravelServiceServer(agent *agents_v2.TravelAgentV2) *TravelServiceServer {
	return &TravelServiceServer{
		agent:      agent,
		contexts:   make(map[string]*pb_v2.ExecutionContext),
		blueprints: make(map[string]*pb_v2.Blueprint),
	}
}

func (s *TravelServiceServer) Plan(ctx context.Context, req *connect.Request[pb_v2.PlanRequest]) (*connect.Response[pb_v2.PlanResponse], error) {
	execCtx, bp, err := s.agent.PlanNewTrip(ctx, req.Msg.Query)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// Store state
	s.contexts[execCtx.ExecutionId] = execCtx
	s.blueprints[bp.Id] = bp

	return connect.NewResponse(&pb_v2.PlanResponse{
		Blueprint: bp,
		Context:   execCtx,
	}), nil
}

func (s *TravelServiceServer) Resume(ctx context.Context, req *connect.Request[pb_v2.ResumeRequest]) (*connect.Response[pb_v2.ResumeResponse], error) {
	// Retrieve State
	prevCtx, ok := s.contexts[req.Msg.ExecutionId]
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("execution context not found"))
	}
	bp, ok := s.blueprints[prevCtx.BlueprintId]
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("blueprint not found"))
	}

	// Prepare Inputs
	inputs := req.Msg.Inputs
	if inputs == nil {
		inputs = make(map[string]*pb_v2.VariableValue)
	}

	// Handle Single Input (backwards compat logic or shorthand)
	if req.Msg.Input != nil {
		// We assume this input is for the paused block
		// Block ID is req.Msg.BlockId
		// Key: "{block_id}.selection"
		key := fmt.Sprintf("%s.selection", req.Msg.BlockId)
		inputs[key] = req.Msg.Input
	}

	newCtx, err := s.agent.ResumeTrip(ctx, bp, prevCtx, inputs)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// Update Store
	s.contexts[newCtx.ExecutionId] = newCtx

	return connect.NewResponse(&pb_v2.ResumeResponse{
		Blueprint: bp,
		Context:   newCtx,
	}), nil
}
