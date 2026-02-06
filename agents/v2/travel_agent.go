package v2

import (
	"context"
	"fmt"

	"github.com/va6996/travelingman/core/v2/compiler"
	"github.com/va6996/travelingman/core/v2/compiler/executors"
	"github.com/va6996/travelingman/log"
	pb "github.com/va6996/travelingman/pb/v2"
	"github.com/va6996/travelingman/plugins/amadeus"
)

// TravelAgentV2 orchestrates the V2 planning process
type TravelAgentV2 struct {
	planner *BlueprintPlanner
	engine  *compiler.Engine
}

func NewTravelAgentV2(planner *BlueprintPlanner, amadeusClient *amadeus.Client) *TravelAgentV2 {
	// Initialize Engine with executors
	engine := compiler.NewEngine()
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, &executors.AmadeusFlightExecutor{Client: amadeusClient})
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_SEARCH_HOTEL, &executors.AmadeusHotelExecutor{Client: amadeusClient})
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_SELECT, &executors.SelectExecutor{})

	return &TravelAgentV2{
		planner: planner,
		engine:  engine,
	}
}

// PlanNewTrip generates a blueprint and starts execution
func (ta *TravelAgentV2) PlanNewTrip(ctx context.Context, query string) (*pb.ExecutionContext, *pb.Blueprint, error) {
	log.Infof(ctx, "V2: Planning new trip for: %s", query)

	// 1. Generate Blueprint
	blueprint, err := ta.planner.GenerateBlueprint(ctx, query)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate blueprint: %w", err)
	}

	// 2. Initial Execution
	execCtx, err := ta.engine.Execute(ctx, blueprint, nil)
	if err != nil {
		return nil, blueprint, fmt.Errorf("initial execution failed: %w", err)
	}

	return execCtx, blueprint, nil
}

// ResumeTrip continues execution with user input
func (ta *TravelAgentV2) ResumeTrip(ctx context.Context, blueprint *pb.Blueprint, previousContext *pb.ExecutionContext, input map[string]*pb.VariableValue) (*pb.ExecutionContext, error) {
	log.Infof(ctx, "V2: Resuming trip %s", blueprint.Id)

	// TODO: We need to modify Engine.Execute to support "Resuming"
	// For now, we would re-run with the inputs injected into the symbol table at the right spot?
	// Or better, the Engine should support `Resume(ctx, state, input)`

	// Since Engine.Execute is stateless regarding *past* runs (it takes a blueprint),
	// we need to Hydrate the state.

	// For this prototype, we'll assume we pass the *full* previous variables as inputs,
	// and the Engine logic needs to be smart enough to skip already-executed blocks
	// or we implement a proper Resume function in Engine.

	// Let's rely on the variables map.
	// Merge input into variables
	inputs := previousContext.Variables
	for k, v := range input {
		inputs[k] = v
	}

	return ta.engine.Execute(ctx, blueprint, inputs)
}
