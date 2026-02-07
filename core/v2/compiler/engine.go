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

// Execute runs a Blueprint from the beginning
func (e *Engine) Execute(ctx context.Context, blueprint *pb.Blueprint, initialInputs map[string]*pb.VariableValue) (*pb.ExecutionContext, error) {
	execID := fmt.Sprintf("exec_%d", time.Now().UnixNano())
	return e.executeInternal(ctx, blueprint, initialInputs, execID, "", nil)
}

func (e *Engine) Resume(ctx context.Context, blueprint *pb.Blueprint, prevCtx *pb.ExecutionContext, inputs map[string]*pb.VariableValue) (*pb.ExecutionContext, error) {
	// Determine where to start execution
	// If the previous execution was paused, resume from the paused block
	startBlockID := ""
	if prevCtx.GetCurrentBlockId() != "" && prevCtx.GetIsPaused() {
		startBlockID = prevCtx.GetCurrentBlockId()
	}

	// Merge previous variables and block history
	combinedInputs := make(map[string]*pb.VariableValue)
	if prevCtx.Variables != nil {
		for k, v := range prevCtx.Variables {
			combinedInputs[k] = v
		}
	}
	for k, v := range inputs {
		combinedInputs[k] = v
	}

	// We'll pass the previous context to executeInternal to restore block history
	return e.executeInternal(ctx, blueprint, combinedInputs, prevCtx.ExecutionId, startBlockID, prevCtx.BlockHistory)
}

func (e *Engine) executeInternal(ctx context.Context, blueprint *pb.Blueprint, initialInputs map[string]*pb.VariableValue, execID string, startBlockID string, prevBlockHistory map[string]*pb.BlockExecutionRecord) (*pb.ExecutionContext, error) {
	// Initialize Context
	execCtx := &pb.ExecutionContext{
		ExecutionId:  execID,
		BlueprintId:  blueprint.Id,
		Variables:    make(map[string]*pb.VariableValue),
		IsPaused:     false,
		BlockHistory: make(map[string]*pb.BlockExecutionRecord),
	}

	// Restore block history from previous execution
	if prevBlockHistory != nil {
		for k, v := range prevBlockHistory {
			execCtx.BlockHistory[k] = v
		}
	}

	// Load Global Inputs into Symbol Table
	st := NewSymbolTable(nil)
	for k, v := range initialInputs {
		st.Set(k, v)
	}
	for k, v := range blueprint.GlobalInputs {
		st.Set(k, v)
	}

	// Start at the beginning or from a specific block (for Resume)
	currentBlockID := ""
	if startBlockID != "" {
		currentBlockID = startBlockID
	} else {
		currentBlockID = blueprint.StartBlockId
		if currentBlockID == "" && len(blueprint.Blocks) > 0 {
			currentBlockID = blueprint.Blocks[0].Id
		}
	}

	// Build Block Map for quick lookup
	blockMap := make(map[string]*pb.Block)
	for _, b := range blueprint.Blocks {
		blockMap[b.Id] = b
	}

	// Build dependency graph for smart invalidation
	dependencyGraph := BuildDependencyGraph(blueprint.Blocks)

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

		// Memoization: Check if inputs have changed since last execution
		record := execCtx.BlockHistory[block.Id]
		shouldExecute := true
		if record != nil {
			currentHash := HashInputs(inputs)
			if currentHash == record.InputHash {
				// Inputs haven't changed - check if downstream dependencies changed
				// Get blocks that depend on this block's outputs
				dependents := dependencyGraph[block.Id]

				// Check if any dependent block had changes in inputs that came from this block
				changedInputs := make(map[string]string)
				for _, depBlockID := range dependents {
					if depRecord := execCtx.BlockHistory[depBlockID]; depRecord != nil {
						// Check if this block's outputs are in the dependent's inputs
						for inputName, inputVal := range inputs {
							refKey := fmt.Sprintf("%s.%s", block.Id, inputName)
							if prevOutput, exists := record.Outputs[inputName]; exists {
								if !DeepEqual(prevOutput, inputVal) {
									changedInputs[refKey] = HashVariableValue(prevOutput)
								}
							}
						}
					}
				}

				if len(changedInputs) == 0 {
					// Inputs haven't changed and no downstream effects - skip
					log.Infof(ctx, "Skipping block %s - inputs unchanged", block.Name)
					shouldExecute = false

					// Restore cached outputs to symbol table with proper prefix
					for k, v := range record.Outputs {
						st.Set(fmt.Sprintf("%s.%s", block.Id, k), v)
					}
				}
			}
		}

		var outputs map[string]*pb.VariableValue
		var nextBlockID string
		var err error

		if shouldExecute {
			// Execute Block Logic
			executor, ok := e.executors[block.Type]
			if !ok {
				return nil, fmt.Errorf("no executor for block type %v", block.Type)
			}

			outputs, nextBlockID, err = executor.Execute(ctx, block, inputs, st)
			if err != nil {
				return nil, fmt.Errorf("execution failed at block '%s': %w", block.Name, err)
			}

			// Record execution in history for memoization
			inputHash := HashInputs(inputs)
			execCtx.BlockHistory[block.Id] = &pb.BlockExecutionRecord{
				InputHash:  inputHash,
				Outputs:    outputs,
				ExecutedAt: time.Now().Unix(),
			}
		} else {
			// Get next block from dependency or use block's next mapping
			// For SELECT blocks that were paused, we need to handle specially
			if block.Type == pb.BlockType_BLOCK_TYPE_SELECT {
				nextBlockID = ""
			} else {
				// Determine next block from block definition
				for _, nextID := range block.Next {
					nextBlockID = nextID
					break
				}
			}
		}

		// Store Outputs
		for k, v := range outputs {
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
