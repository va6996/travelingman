package compiler

import (
	"context"
	"fmt"
	"time"

	"github.com/va6996/travelingman/log"
	pb "github.com/va6996/travelingman/pb/v2"
)

// BlockExecutor defines the interface for executing a specific block type
type BlockExecutor interface {
	Execute(ctx context.Context, block *pb.Block, inputs map[string]*pb.VariableValue, st *SymbolTable) (map[string]*pb.VariableValue, string, error)
}

// Engine is the core runtime for Blueprints
type Engine struct {
	executors map[pb.BlockType]BlockExecutor
}

// NewEngine creates a new compiler engine
func NewEngine() *Engine {
	return &Engine{
		executors: make(map[pb.BlockType]BlockExecutor),
	}
}

// RegisterExecutor registers a handler for a block type
func (e *Engine) RegisterExecutor(t pb.BlockType, exec BlockExecutor) {
	e.executors[t] = exec
}

// Execute runs a Blueprint
func (e *Engine) Execute(ctx context.Context, blueprint *pb.Blueprint, initialInputs map[string]*pb.VariableValue) (*pb.ExecutionContext, error) {
	// Initialize Context
	execCtx := &pb.ExecutionContext{
		ExecutionId: fmt.Sprintf("exec_%d", time.Now().UnixNano()),
		BlueprintId: blueprint.Id,
		Variables:   make(map[string]*pb.VariableValue),
		IsPaused:    false,
	}

	// Load Global Inputs into Symbol Table
	// Note: For now we flatten the symbol table into the proto map for storage
	// In memory we use the SymbolTable struct
	st := NewSymbolTable(nil)
	for k, v := range initialInputs {
		st.Set(k, v)
	}
	for k, v := range blueprint.GlobalInputs {
		st.Set(k, v)
	}

	// Start at the beginning
	currentBlockID := blueprint.StartBlockId
	if currentBlockID == "" && len(blueprint.Blocks) > 0 {
		currentBlockID = blueprint.Blocks[0].Id
	}

	// Build Block Map for quick lookup
	blockMap := make(map[string]*pb.Block)
	for _, b := range blueprint.Blocks {
		blockMap[b.Id] = b
	}

	// Execution Loop
	for currentBlockID != "" {
		block, exists := blockMap[currentBlockID]
		if !exists {
			return nil, fmt.Errorf("block %s not found", currentBlockID)
		}

		log.Infof(ctx, "Executing Block: %s (%s)", block.Name, block.Type)

		// Resolve Inputs
		inputs := make(map[string]*pb.VariableValue)
		for name, arg := range block.Inputs {
			val, err := e.resolveArgument(st, arg)
			if err != nil {
				return nil, fmt.Errorf("failed to resolve input '%s' for block '%s': %w", name, block.Name, err)
			}
			inputs[name] = val
		}

		// Execute Block Logic
		executor, ok := e.executors[block.Type]
		if !ok {
			return nil, fmt.Errorf("no executor for block type %v", block.Type)
		}

		outputs, nextBlockID, err := executor.Execute(ctx, block, inputs, st)
		if err != nil {
			return nil, fmt.Errorf("execution failed at block '%s': %w", block.Name, err)
		}

		// Store Outputs
		for k, v := range outputs {
			// Convention: Output variables are scoped globally or namespaced by block ID?
			// To support "block1.output", we should probably namespace them or rely on the resolve logic
			// For now, let's prefix them: "blockID.outputName"
			st.Set(fmt.Sprintf("%s.%s", block.Id, k), v)
		}

		// Move to next
		currentBlockID = nextBlockID

		// Handle "Select" block (pause execution)
		if block.Type == pb.BlockType_BLOCK_TYPE_SELECT {
			// Only pause if the executor did NOT produce an output (meaning it needs input)
			// If it produced output, it implies we successfully resumed/found the value.
			if len(outputs) == 0 {
				execCtx.IsPaused = true
				execCtx.PauseReason = "waiting_for_user_selection"
				// We stay on this block ID so the UI knows where we are
				execCtx.CurrentBlockId = block.Id
				break
			}
		}
	}

	// Persist final state
	execCtx.Variables = st.variables

	return execCtx, nil
}

// resolveArgument evaluates an argument to a concrete value
func (e *Engine) resolveArgument(st *SymbolTable, arg *pb.Argument) (*pb.VariableValue, error) {
	if arg == nil {
		return nil, nil
	}

	switch v := arg.Value.(type) {
	case *pb.Argument_Literal:
		// TODO: Infer type from literal string? Or assume string?
		return &pb.VariableValue{
			Type:  pb.VariableType_VAR_TYPE_STRING,
			Value: &pb.VariableValue_StringVal{StringVal: v.Literal},
		}, nil

	case *pb.Argument_Reference:
		return st.ResolveReference(v.Reference.Ref)

	case *pb.Argument_Expression:
		return e.evaluateExpression(st, v.Expression)

	default:
		return nil, fmt.Errorf("unknown argument type")
	}
}

func (e *Engine) evaluateExpression(st *SymbolTable, expr *pb.Expression) (*pb.VariableValue, error) {
	// TODO: Implement expression evaluation (min, max, etc.)
	return nil, fmt.Errorf("expression evaluation not implemented")
}
