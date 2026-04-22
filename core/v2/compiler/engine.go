package compiler

import (
	"context"
	"fmt"
	"time"

	"github.com/va6996/travelingman/log"
	pb "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/encoding/protojson"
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

	// Build dependency graphs for smart invalidation
	fieldDependencyGraph := BuildFieldDependencyGraph(blueprint.Blocks)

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
				// Inputs haven't changed - skip execution
				log.Infof(ctx, "Skipping block %s - inputs unchanged", block.Name)
				shouldExecute = false

				// Restore cached outputs to symbol table with proper prefix
				for k, v := range record.Outputs {
					st.Set(fmt.Sprintf("%s.%s", block.Id, k), v)
				}
			} else {
				// Inputs changed - check if only non-relevant fields changed (field-level memoization)
				// Get the fields that dependents actually use from this block
				if deps, hasDeps := fieldDependencyGraph[block.Id]; hasDeps {
					// Find what specific fields changed between old and new outputs
					oldOutputChanges := make(map[string]bool)
					for outputName, oldVal := range record.Outputs {
						if newVal, exists := inputs[outputName]; exists {
							changes := DeepCompare(oldVal, newVal)
							for _, c := range changes {
								fieldPath := outputName
								if c.Path != "" && c.Path != "value" {
									fieldPath = outputName + "." + c.Path
								}
								oldOutputChanges[fieldPath] = true
							}
						}
					}

					// Check if any dependent block actually cares about the changed fields
					anyDependentCares := false
					for _, depFields := range deps {
						if FieldsOverlap(oldOutputChanges, depFields) {
							anyDependentCares = true
							break
						}
					}

					if !anyDependentCares && len(oldOutputChanges) > 0 {
						log.Infof(ctx, "Skipping block %s - changed fields not used by dependents", block.Name)
						shouldExecute = false

						// Restore cached outputs
						for k, v := range record.Outputs {
							st.Set(fmt.Sprintf("%s.%s", block.Id, k), v)
						}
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

			// Track which fields changed compared to previous execution
			changedFields := make(map[string]string)
			if record != nil && record.Outputs != nil {
				for outputName, newVal := range outputs {
					if oldVal, exists := record.Outputs[outputName]; exists {
						changes := DeepCompare(oldVal, newVal)
						for _, c := range changes {
							fieldPath := outputName
							if c.Path != "" && c.Path != "value" {
								fieldPath = outputName + "." + c.Path
							}
							changedFields[fieldPath] = c.OldValue
						}
					}
				}
			}

			// Record execution in history for memoization
			inputHash := HashInputs(inputs)
			execCtx.BlockHistory[block.Id] = &pb.BlockExecutionRecord{
				InputHash:     inputHash,
				Outputs:       outputs,
				ExecutedAt:    time.Now().Unix(),
				ChangedFields: changedFields,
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
		// Check if the LLM generated a VariableValue directly instead of an Argument wrapper
		// This happens when protojson can't match the JSON to the Argument oneof
		return e.tryParseVariableValue(arg)
	}
}

// tryParseVariableValue attempts to extract a VariableValue from an Argument
// that was incorrectly parsed (LLM generated VariableValue fields instead of Argument wrapper)
func (e *Engine) tryParseVariableValue(arg *pb.Argument) (*pb.VariableValue, error) {
	// The LLM generates: {"type": 6, "value": {"locationVal": {...}}}
	// When protojson parses this as Argument, the fields go to unknown fields
	// because they don't match Argument's oneof (literal/reference/expression)

	// Marshal the argument back to JSON, preserving unknown fields
	marshaler := protojson.MarshalOptions{
		EmitUnpopulated: true,
	}
	jsonBytes, err := marshaler.Marshal(arg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal argument: %w", err)
	}

	log.Debugf(nil, "tryParseVariableValue: marshaled arg to JSON: %s", string(jsonBytes))

	// Try to unmarshal as VariableValue
	vv := &pb.VariableValue{}
	if err := protojson.Unmarshal(jsonBytes, vv); err != nil {
		return nil, fmt.Errorf("unknown argument type: %T (json: %s)", arg.Value, string(jsonBytes))
	}

	// Check if we got a valid VariableValue (has a type)
	if vv.Type != pb.VariableType_VAR_TYPE_UNSPECIFIED {
		return vv, nil
	}

	return nil, fmt.Errorf("unknown argument type: %T (json: %s)", arg.Value, string(jsonBytes))
}

func (e *Engine) evaluateExpression(st *SymbolTable, expr *pb.Expression) (*pb.VariableValue, error) {
	// TODO: Implement expression evaluation (min, max, etc.)
	return nil, fmt.Errorf("expression evaluation not implemented")
}

// ExecuteWithScenarios runs a Blueprint with multi-scenario support
// This is the main entry point for scenario-aware execution
func (e *Engine) ExecuteWithScenarios(ctx context.Context, blueprint *pb.Blueprint, initialInputs map[string]*pb.VariableValue) (*pb.ExecutionContext, error) {
	execID := fmt.Sprintf("exec_%d", time.Now().UnixNano())

	// Create scenario-aware symbol table
	sst := NewScenarioSymbolTable()

	// Load global inputs
	for k, v := range initialInputs {
		sst.SetGlobal(k, v)
	}
	for k, v := range blueprint.GlobalInputs {
		sst.SetGlobal(k, v)
	}

	// Initialize execution context with scenario tracking
	execCtx := &pb.ExecutionContext{
		ExecutionId:          execID,
		BlueprintId:          blueprint.Id,
		Variables:            make(map[string]*pb.VariableValue),
		IsPaused:             false,
		BlockHistory:         make(map[string]*pb.BlockExecutionRecord),
		ActiveScenarios:      []string{string(PrimaryScenario)},
		CurrentScenario:      string(PrimaryScenario),
		ScenarioSourceBlocks: make(map[string]string),
	}

	// Execute in primary scenario
	err := e.executeScenario(ctx, blueprint, sst, PrimaryScenario, execCtx)
	if err != nil {
		return nil, err
	}

	// Persist final state from primary scenario
	execCtx.Variables = sst.GetVariables()
	execCtx.ActiveScenarios = make([]string, 0, len(sst.GetAllScenarios()))
	for _, id := range sst.GetAllScenarios() {
		execCtx.ActiveScenarios = append(execCtx.ActiveScenarios, string(id))
	}

	return execCtx, nil
}

// ResumeWithScenarios resumes execution with scenario support
func (e *Engine) ResumeWithScenarios(ctx context.Context, blueprint *pb.Blueprint, prevCtx *pb.ExecutionContext, inputs map[string]*pb.VariableValue, scenarioID ScenarioID) (*pb.ExecutionContext, error) {
	// Convert existing variables to scenario symbol table
	sst := FromSymbolTable(&SymbolTable{variables: prevCtx.Variables})

	// Set the active scenario
	sst.SetActiveScenario(scenarioID)

	// Merge new inputs
	for k, v := range inputs {
		sst.Set(k, v)
	}

	// Create new execution context preserving scenario info
	execCtx := &pb.ExecutionContext{
		ExecutionId:          prevCtx.ExecutionId,
		BlueprintId:          blueprint.Id,
		Variables:            make(map[string]*pb.VariableValue),
		IsPaused:             false,
		BlockHistory:         prevCtx.BlockHistory,
		ActiveScenarios:      prevCtx.ActiveScenarios,
		CurrentScenario:      string(scenarioID),
		ScenarioSourceBlocks: prevCtx.ScenarioSourceBlocks,
	}

	// Determine where to resume from
	startBlockID := ""
	if prevCtx.GetCurrentBlockId() != "" && prevCtx.GetIsPaused() {
		startBlockID = prevCtx.GetCurrentBlockId()
	}

	// Execute from the specified scenario
	err := e.executeScenarioFromBlock(ctx, blueprint, sst, scenarioID, startBlockID, execCtx)
	if err != nil {
		return nil, err
	}

	// Persist final state
	execCtx.Variables = sst.GetVariables()

	return execCtx, nil
}

// executeScenario executes a single scenario within the blueprint
func (e *Engine) executeScenario(ctx context.Context, blueprint *pb.Blueprint, sst *ScenarioSymbolTable, scenarioID ScenarioID, execCtx *pb.ExecutionContext) error {
	// Start at the beginning
	currentBlockID := blueprint.StartBlockId
	if currentBlockID == "" && len(blueprint.Blocks) > 0 {
		currentBlockID = blueprint.Blocks[0].Id
	}

	return e.executeScenarioFromBlock(ctx, blueprint, sst, scenarioID, currentBlockID, execCtx)
}

// executeScenarioFromBlock executes a scenario starting from a specific block
func (e *Engine) executeScenarioFromBlock(ctx context.Context, blueprint *pb.Blueprint, sst *ScenarioSymbolTable, scenarioID ScenarioID, startBlockID string, execCtx *pb.ExecutionContext) error {
	// Build Block Map for quick lookup
	blockMap := make(map[string]*pb.Block)
	for _, b := range blueprint.Blocks {
		blockMap[b.Id] = b
	}

	// Build dependency graphs for smart invalidation
	fieldDependencyGraph := BuildFieldDependencyGraph(blueprint.Blocks)

	currentBlockID := startBlockID

	// Execution Loop for this scenario
	for currentBlockID != "" {
		block, exists := blockMap[currentBlockID]
		if !exists {
			return fmt.Errorf("block %s not found", currentBlockID)
		}

		log.Infof(ctx, "Executing Block: %s (%s) in scenario %s", block.Name, block.Type, scenarioID)

		// Resolve Inputs from the current scenario's symbol table
		inputs := make(map[string]*pb.VariableValue)
		for name, arg := range block.Inputs {
			val, err := e.resolveArgumentScenario(sst, scenarioID, arg)
			if err != nil {
				return fmt.Errorf("failed to resolve input '%s' for block '%s': %w", name, block.Name, err)
			}
			inputs[name] = val
		}

		// Check for explosion trigger: list input where scalar expected
		explosionTriggered, listVal, _ := e.checkExplosionTrigger(block, inputs)

		// Skip explosion for SELECT blocks - they should pause for user input
		if block.Type == pb.BlockType_BLOCK_TYPE_SELECT {
			explosionTriggered = false
		}

		if explosionTriggered {
			log.Infof(ctx, "Triggering explosion at block %s", block.Id)

			// Explode into multiple scenarios
			newScenarios, err := sst.Explode(listVal, block.Id, scenarioID)
			if err != nil {
				return fmt.Errorf("failed to explode block %s: %w", block.Id, err)
			}

			// Record scenario source
			for _, newScenario := range newScenarios {
				execCtx.ScenarioSourceBlocks[string(newScenario)] = block.Id
			}

			// Execute each new scenario from the next block
			nextBlockID := ""
			for _, nextID := range block.Next {
				nextBlockID = nextID
				break
			}

			for _, newScenario := range newScenarios {
				execCtx.CurrentScenario = string(newScenario)
				if err := e.executeScenarioFromBlock(ctx, blueprint, sst, newScenario, nextBlockID, execCtx); err != nil {
					return err
				}
			}

			// Stop execution of current scenario - it has been replaced by exploded scenarios
			return nil
		}

		// Memoization check
		shouldExecute := true
		record := execCtx.BlockHistory[block.Id]
		if record != nil {
			currentHash := HashInputs(inputs)
			if currentHash == record.InputHash {
				log.Infof(ctx, "Skipping block %s - inputs unchanged", block.Name)
				shouldExecute = false

				// Restore cached outputs
				for k, v := range record.Outputs {
					sst.SetInScenario(scenarioID, fmt.Sprintf("%s.%s", block.Id, k), v)
				}
			} else {
				// Field-level memoization check
				if deps, hasDeps := fieldDependencyGraph[block.Id]; hasDeps {
					oldOutputChanges := make(map[string]bool)
					for outputName, oldVal := range record.Outputs {
						if newVal, exists := inputs[outputName]; exists {
							changes := DeepCompare(oldVal, newVal)
							for _, c := range changes {
								fieldPath := outputName
								if c.Path != "" && c.Path != "value" {
									fieldPath = outputName + "." + c.Path
								}
								oldOutputChanges[fieldPath] = true
							}
						}
					}

					anyDependentCares := false
					for _, depFields := range deps {
						if FieldsOverlap(oldOutputChanges, depFields) {
							anyDependentCares = true
							break
						}
					}

					if !anyDependentCares && len(oldOutputChanges) > 0 {
						log.Infof(ctx, "Skipping block %s - changed fields not used by dependents", block.Name)
						shouldExecute = false

						for k, v := range record.Outputs {
							sst.SetInScenario(scenarioID, fmt.Sprintf("%s.%s", block.Id, k), v)
						}
					}
				}
			}
		}

		var outputs map[string]*pb.VariableValue
		var nextBlockID string
		var err error

		if shouldExecute {
			// Get symbol table for this scenario (for backward compatibility with executors)
			st := sst.ToSymbolTable()

			executor, ok := e.executors[block.Type]
			if !ok {
				return fmt.Errorf("no executor for block type %v", block.Type)
			}

			outputs, nextBlockID, err = executor.Execute(ctx, block, inputs, st)
			if err != nil {
				return fmt.Errorf("execution failed at block '%s': %w", block.Name, err)
			}

			// Track field changes
			changedFields := make(map[string]string)
			if record != nil && record.Outputs != nil {
				for outputName, newVal := range outputs {
					if oldVal, exists := record.Outputs[outputName]; exists {
						changes := DeepCompare(oldVal, newVal)
						for _, c := range changes {
							fieldPath := outputName
							if c.Path != "" && c.Path != "value" {
								fieldPath = outputName + "." + c.Path
							}
							changedFields[fieldPath] = c.OldValue
						}
					}
				}
			}

			// Record execution
			inputHash := HashInputs(inputs)
			execCtx.BlockHistory[block.Id] = &pb.BlockExecutionRecord{
				InputHash:     inputHash,
				Outputs:       outputs,
				ExecutedAt:    time.Now().Unix(),
				ChangedFields: changedFields,
			}
		} else {
			// Use block's next mapping
			if block.Type == pb.BlockType_BLOCK_TYPE_SELECT {
				nextBlockID = ""
			} else {
				for _, nextID := range block.Next {
					nextBlockID = nextID
					break
				}
			}
		}

		// Store outputs in scenario
		for k, v := range outputs {
			sst.SetInScenario(scenarioID, fmt.Sprintf("%s.%s", block.Id, k), v)
		}

		// Move to next
		currentBlockID = nextBlockID

		// Handle pause on SELECT blocks
		if block.Type == pb.BlockType_BLOCK_TYPE_SELECT {
			if len(outputs) == 0 {
				execCtx.IsPaused = true
				execCtx.PauseReason = "waiting_for_user_selection"
				execCtx.CurrentBlockId = block.Id
				return nil
			}
		}
	}

	return nil
}

// checkExplosionTrigger checks if a block should trigger scenario explosion
// Returns true if a list input is provided where a scalar is expected
func (e *Engine) checkExplosionTrigger(block *pb.Block, inputs map[string]*pb.VariableValue) (bool, *pb.VariableValue, string) {
	log.Debugf(nil, "checkExplosionTrigger: checking block %s, inputs: %+v", block.Id, inputs)

	// Check each input - if a scalar is expected but a list is provided, explode
	for inputName, inputVal := range inputs {
		log.Debugf(nil, "checkExplosionTrigger: inputName=%s, inputVal=%+v, isList=%v", inputName, inputVal, isListValue(inputVal))

		// Check if this input is a non-nil list
		if inputVal != nil && isListValue(inputVal) {
			// Check if the list actually has values
			if hasListValues(inputVal) {
				log.Debugf(nil, "checkExplosionTrigger: triggering explosion for input %s", inputName)
				return true, inputVal, inputName
			} else {
				log.Debugf(nil, "checkExplosionTrigger: input %s is VAR_TYPE_LIST but has nil/empty values", inputName)
			}
		}
	}

	return false, nil, ""
}

// hasListValues checks if a VariableValue of type LIST has actual values
func hasListValues(v *pb.VariableValue) bool {
	if v == nil || v.Value == nil {
		return false
	}
	switch val := v.Value.(type) {
	case *pb.VariableValue_ListVal:
		return val.ListVal != nil && len(val.ListVal.Values) > 0
	case *pb.VariableValue_TransportListVal:
		return val.TransportListVal != nil && len(val.TransportListVal.Values) > 0
	case *pb.VariableValue_AccommodationListVal:
		return val.AccommodationListVal != nil && len(val.AccommodationListVal.Values) > 0
	case *pb.VariableValue_FlightListVal:
		return val.FlightListVal != nil && len(val.FlightListVal.Values) > 0
	default:
		return false
	}
}

// isListValue checks if a VariableValue is a list type
func isListValue(v *pb.VariableValue) bool {
	if v == nil {
		return false
	}

	switch v.Type {
	case pb.VariableType_VAR_TYPE_LIST:
		return true
	default:
		return false
	}
}

// resolveArgumentScenario resolves an argument within a specific scenario
func (e *Engine) resolveArgumentScenario(sst *ScenarioSymbolTable, scenarioID ScenarioID, arg *pb.Argument) (*pb.VariableValue, error) {
	if arg == nil {
		return nil, nil
	}

	switch v := arg.Value.(type) {
	case *pb.Argument_Literal:
		return &pb.VariableValue{
			Type:  pb.VariableType_VAR_TYPE_STRING,
			Value: &pb.VariableValue_StringVal{StringVal: v.Literal},
		}, nil

	case *pb.Argument_Reference:
		return sst.ResolveReferenceInScenario(scenarioID, v.Reference.Ref)

	case *pb.Argument_Expression:
		// For expressions, we'd need to evaluate within the scenario context
		return nil, fmt.Errorf("expressions not yet supported in scenario mode")

	default:
		// Check if the LLM generated a VariableValue directly instead of an Argument wrapper
		return e.tryParseVariableValue(arg)
	}
}

// PromoteScenario promotes a scenario to become the new primary
func (e *Engine) PromoteScenario(execCtx *pb.ExecutionContext, sst *ScenarioSymbolTable, scenarioID ScenarioID) error {
	if err := sst.Promote(scenarioID); err != nil {
		return err
	}

	// Update execution context
	execCtx.CurrentScenario = string(PrimaryScenario)

	// Remove promoted scenario from active list, keep others as alternatives
	newActiveScenarios := []string{string(PrimaryScenario)}
	for _, id := range execCtx.ActiveScenarios {
		if id != string(scenarioID) && id != string(PrimaryScenario) {
			newActiveScenarios = append(newActiveScenarios, id)
		}
	}
	execCtx.ActiveScenarios = newActiveScenarios

	return nil
}
