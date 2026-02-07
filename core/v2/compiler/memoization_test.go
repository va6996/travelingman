package compiler

import (
	"context"
	"testing"

	pb "github.com/va6996/travelingman/pb/v2"
)

func TestEngine_Memoization(t *testing.T) {
	engine := NewEngine()

	// Create a simple executor that counts executions
	execCount := 0
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_START, &countingExecutor{count: &execCount})
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, &simpleExecutor{
		outputs: map[string]*pb.VariableValue{
			"options": {Type: pb.VariableType_VAR_TYPE_LIST, Value: &pb.VariableValue_ListVal{}},
		},
		next: "return",
	})
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_SELECT, &simpleExecutor{})
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_RETURN, &simpleExecutor{})

	blueprint := &pb.Blueprint{
		Id:           "test-bp",
		StartBlockId: "start",
		Blocks: []*pb.Block{
			{
				Id:   "start",
				Name: "Start",
				Type: pb.BlockType_BLOCK_TYPE_START,
				Inputs: map[string]*pb.Argument{
					"origin": {Value: &pb.Argument_Literal{Literal: "SFO"}},
				},
				Outputs: map[string]*pb.VariableDefinition{
					"out": {Type: pb.VariableType_VAR_TYPE_STRING},
				},
				Next: map[string]string{"next": "search"},
			},
			{
				Id:   "search",
				Name: "Search Flights",
				Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
				Inputs: map[string]*pb.Argument{
					"origin": {Value: &pb.Argument_Reference{Reference: &pb.Reference{Ref: "start.out"}}},
				},
				Outputs: map[string]*pb.VariableDefinition{
					"options": {Type: pb.VariableType_VAR_TYPE_LIST},
				},
				Next: map[string]string{"next": "return"},
			},
			{
				Id:   "return",
				Name: "Return",
				Type: pb.BlockType_BLOCK_TYPE_RETURN,
			},
		},
	}

	// First execution - all blocks should execute
	ctx := context.Background()
	execCount = 0

	ctx1, err := engine.Execute(ctx, blueprint, map[string]*pb.VariableValue{})
	if err != nil {
		t.Fatalf("First execution failed: %v", err)
	}

	firstCount := execCount
	if firstCount != 1 {
		t.Errorf("First execution: expected 1 block execution, got %d", firstCount)
	}

	// Resume with same inputs - should skip execution due to memoization
	execCount = 0

	ctx2, err := engine.Resume(ctx, blueprint, ctx1, map[string]*pb.VariableValue{})
	if err != nil {
		t.Fatalf("Second execution failed: %v", err)
	}

	secondCount := execCount
	if secondCount != 0 {
		t.Errorf("Second execution (same inputs): expected 0 block executions, got %d", secondCount)
	}

	// Verify context preserved
	if len(ctx2.Variables) != len(ctx1.Variables) {
		t.Errorf("Context variables changed: before=%d, after=%d", len(ctx1.Variables), len(ctx2.Variables))
	}
}

func TestEngine_Memoization_InvalidatesOnInputChange(t *testing.T) {
	engine := NewEngine()

	execCount := 0
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_START, &countingExecutor{count: &execCount})
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, &countingExecutor{count: &execCount})
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_RETURN, &countingExecutor{count: &execCount})

	blueprint := &pb.Blueprint{
		Id:           "test-bp",
		StartBlockId: "start",
		Blocks: []*pb.Block{
			{
				Id:   "start",
				Name: "Start",
				Type: pb.BlockType_BLOCK_TYPE_START,
				Inputs: map[string]*pb.Argument{
					"origin": {Value: &pb.Argument_Literal{Literal: "SFO"}},
				},
				Outputs: map[string]*pb.VariableDefinition{
					"out": {Type: pb.VariableType_VAR_TYPE_STRING},
				},
				Next: map[string]string{"next": "search"},
			},
			{
				Id:   "search",
				Name: "Search Flights",
				Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
				Inputs: map[string]*pb.Argument{
					"origin": {Value: &pb.Argument_Reference{Reference: &pb.Reference{Ref: "start.out"}}},
				},
				Outputs: map[string]*pb.VariableDefinition{
					"options": {Type: pb.VariableType_VAR_TYPE_LIST},
				},
				Next: map[string]string{"next": "return"},
			},
			{
				Id:   "return",
				Name: "Return",
				Type: pb.BlockType_BLOCK_TYPE_RETURN,
			},
		},
	}

	ctx := context.Background()
	execCount = 0

	// First execution with SFO
	_, err := engine.Execute(ctx, blueprint, map[string]*pb.VariableValue{})
	if err != nil {
		t.Fatalf("First execution failed: %v", err)
	}

	firstCount := execCount
	_ = firstCount

	// Second execution with different input - should re-execute
	execCount = 0

	blueprint.GlobalInputs = map[string]*pb.VariableValue{
		"origin": {Type: pb.VariableType_VAR_TYPE_STRING, Value: &pb.VariableValue_StringVal{StringVal: "JFK"}},
	}

	_, err = engine.Execute(ctx, blueprint, map[string]*pb.VariableValue{})
	if err != nil {
		t.Fatalf("Second execution failed: %v", err)
	}

	secondCount := execCount

	// Since the global input changed, blocks should re-execute
	if secondCount == 0 {
		t.Errorf("Second execution (different input): expected block re-execution, got 0")
	}
}

func TestEngine_BlockHistoryPreserved(t *testing.T) {
	engine := NewEngine()

	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_START, &simpleExecutor{
		outputs: map[string]*pb.VariableValue{
			"out": {Type: pb.VariableType_VAR_TYPE_STRING, Value: &pb.VariableValue_StringVal{StringVal: "test"}},
		},
		next: "return",
	})
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, &simpleExecutor{
		outputs: map[string]*pb.VariableValue{
			"options": {Type: pb.VariableType_VAR_TYPE_LIST, Value: &pb.VariableValue_ListVal{}},
		},
		next: "return",
	})
	engine.RegisterExecutor(pb.BlockType_BLOCK_TYPE_RETURN, &simpleExecutor{})

	blueprint := &pb.Blueprint{
		Id:           "test-bp",
		StartBlockId: "start",
		Blocks: []*pb.Block{
			{
				Id:   "start",
				Name: "Start",
				Type: pb.BlockType_BLOCK_TYPE_START,
				Next: map[string]string{"next": "search"},
			},
			{
				Id:   "search",
				Name: "Search",
				Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
				Next: map[string]string{"next": "return"},
			},
			{
				Id:   "return",
				Name: "Return",
				Type: pb.BlockType_BLOCK_TYPE_RETURN,
			},
		},
	}

	ctx := context.Background()

	ctx1, err := engine.Execute(ctx, blueprint, map[string]*pb.VariableValue{})
	if err != nil {
		t.Fatalf("Execution failed: %v", err)
	}

	// Check that block history was created
	if ctx1.BlockHistory == nil {
		t.Fatal("BlockHistory is nil")
	}

	if len(ctx1.BlockHistory) != 3 {
		t.Errorf("Expected 3 entries in BlockHistory, got %d", len(ctx1.BlockHistory))
	}

	// Check that each block has an input hash
	for blockID, record := range ctx1.BlockHistory {
		if record.InputHash == "" {
			t.Errorf("Block %s has empty InputHash", blockID)
		}
		if record.ExecutedAt == 0 {
			t.Errorf("Block %s has zero ExecutedAt", blockID)
		}
	}
}

// Helper executors for testing

type countingExecutor struct {
	count *int
}

func (e *countingExecutor) Execute(ctx context.Context, block *pb.Block, inputs map[string]*pb.VariableValue, st *SymbolTable) (map[string]*pb.VariableValue, string, error) {
	*e.count++
	return map[string]*pb.VariableValue{}, "", nil
}

type simpleExecutor struct {
	outputs map[string]*pb.VariableValue
	next    string
}

func (e *simpleExecutor) Execute(ctx context.Context, block *pb.Block, inputs map[string]*pb.VariableValue, st *SymbolTable) (map[string]*pb.VariableValue, string, error) {
	if e.outputs == nil {
		e.outputs = make(map[string]*pb.VariableValue)
	}
	return e.outputs, e.next, nil
}
