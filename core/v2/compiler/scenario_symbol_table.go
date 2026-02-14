package compiler

import (
	"fmt"
	"strings"

	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/types/known/structpb"
)

// ScenarioID represents a unique path through the scenario tree
// e.g., "primary", "scenario_A", "scenario_A.1"
type ScenarioID string

const (
	// PrimaryScenario is the main/default scenario
	PrimaryScenario ScenarioID = "primary"
)

// ScenarioSymbolTable extends SymbolTable with multi-scenario support
// It maintains separate variable spaces for each scenario while sharing globals
type ScenarioSymbolTable struct {
	// Global variables shared across all scenarios
	globals *SymbolTable

	// Per-scenario variable stores
	// Key: scenario ID, Value: symbol table for that scenario
	scenarios map[ScenarioID]*SymbolTable

	// Current active scenario
	activeScenario ScenarioID

	// Scenario hierarchy (parent -> children)
	scenarioTree map[ScenarioID][]ScenarioID

	// Track which scenarios are "exploded" (forked from a list input)
	explodedScenarios map[ScenarioID]bool
}

// NewScenarioSymbolTable creates a new scenario-aware symbol table
func NewScenarioSymbolTable() *ScenarioSymbolTable {
	return &ScenarioSymbolTable{
		globals:           NewSymbolTable(nil),
		scenarios:         make(map[ScenarioID]*SymbolTable),
		activeScenario:    PrimaryScenario,
		scenarioTree:      make(map[ScenarioID][]ScenarioID),
		explodedScenarios: make(map[ScenarioID]bool),
	}
}

// FromSymbolTable creates a ScenarioSymbolTable from a regular SymbolTable
// Used when resuming a session that wasn't scenario-aware
func FromSymbolTable(st *SymbolTable) *ScenarioSymbolTable {
	sst := NewScenarioSymbolTable()
	// Copy all existing variables to the primary scenario
	if st != nil && st.variables != nil {
		for k, v := range st.variables {
			sst.SetInScenario(PrimaryScenario, k, v)
		}
	}
	return sst
}

// SetGlobal sets a global variable visible to all scenarios
func (sst *ScenarioSymbolTable) SetGlobal(name string, val *pb_v2.VariableValue) {
	sst.globals.Set(name, val)
}

// GetGlobal retrieves a global variable
func (sst *ScenarioSymbolTable) GetGlobal(name string) (*pb_v2.VariableValue, error) {
	return sst.globals.Get(name)
}

// Set sets a variable in the current active scenario
func (sst *ScenarioSymbolTable) Set(name string, val *pb_v2.VariableValue) {
	sst.SetInScenario(sst.activeScenario, name, val)
}

// SetInScenario sets a variable in a specific scenario
func (sst *ScenarioSymbolTable) SetInScenario(scenarioID ScenarioID, name string, val *pb_v2.VariableValue) {
	if sst.scenarios[scenarioID] == nil {
		sst.scenarios[scenarioID] = NewSymbolTable(sst.globals)
	}
	sst.scenarios[scenarioID].Set(name, val)
}

// Get retrieves a variable from the current scenario, falling back to globals
func (sst *ScenarioSymbolTable) Get(name string) (*pb_v2.VariableValue, error) {
	return sst.GetFromScenario(sst.activeScenario, name)
}

// GetFromScenario retrieves a variable from a specific scenario
func (sst *ScenarioSymbolTable) GetFromScenario(scenarioID ScenarioID, name string) (*pb_v2.VariableValue, error) {
	// Check scenario-specific first
	if st := sst.scenarios[scenarioID]; st != nil {
		if val, err := st.Get(name); err == nil {
			return val, nil
		}
	}

	// Fall back to globals
	return sst.globals.Get(name)
}

// ResolveReference resolves a reference in the current scenario
func (sst *ScenarioSymbolTable) ResolveReference(ref string) (*pb_v2.VariableValue, error) {
	return sst.ResolveReferenceInScenario(sst.activeScenario, ref)
}

// ResolveReferenceInScenario resolves a reference in a specific scenario
func (sst *ScenarioSymbolTable) ResolveReferenceInScenario(scenarioID ScenarioID, ref string) (*pb_v2.VariableValue, error) {
	// Check if ref explicitly specifies a scenario (e.g., "scenario_A.block_1.output")
	if strings.HasPrefix(ref, "scenario_") {
		parts := strings.SplitN(ref, ".", 2)
		if len(parts) == 2 {
			explicitScenario := ScenarioID(parts[0])
			remainingRef := parts[1]
			if st := sst.scenarios[explicitScenario]; st != nil {
				return st.ResolveReference(remainingRef)
			}
		}
	}

	// Try scenario-specific first
	if st := sst.scenarios[scenarioID]; st != nil {
		if val, err := st.ResolveReference(ref); err == nil {
			return val, nil
		}
	}

	// Fall back to globals
	return sst.globals.ResolveReference(ref)
}

// SetActiveScenario changes the current active scenario
func (sst *ScenarioSymbolTable) SetActiveScenario(scenarioID ScenarioID) {
	sst.activeScenario = scenarioID
	if sst.scenarios[scenarioID] == nil {
		sst.scenarios[scenarioID] = NewSymbolTable(sst.globals)
	}
}

// GetActiveScenario returns the current active scenario
func (sst *ScenarioSymbolTable) GetActiveScenario() ScenarioID {
	return sst.activeScenario
}

// CreateScenario creates a new scenario, optionally as a child of another
func (sst *ScenarioSymbolTable) CreateScenario(id ScenarioID, parentID ScenarioID) {
	// Copy parent's variables if exists
	parent := sst.scenarios[parentID]
	if parent == nil {
		parent = sst.globals
	}

	newScenario := NewSymbolTable(sst.globals)
	// Clone parent's variables
	if parent != nil && parent.variables != nil {
		for k, v := range parent.variables {
			newScenario.Set(k, v)
		}
	}

	sst.scenarios[id] = newScenario
	sst.scenarioTree[parentID] = append(sst.scenarioTree[parentID], id)
}

// Explode creates N new scenarios from a list value at the given block
// Returns the list of created scenario IDs
func (sst *ScenarioSymbolTable) Explode(listVal *pb_v2.VariableValue, blockID string, parentScenario ScenarioID) ([]ScenarioID, error) {
	// Get the list items
	items, err := extractListItems(listVal)
	if err != nil {
		return nil, fmt.Errorf("cannot explode non-list value: %w", err)
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("cannot explode empty list")
	}

	var newScenarios []ScenarioID
	for i, item := range items {
		// Create scenario ID like "scenario_A" or "scenario_A.1"
		scenarioID := ScenarioID(fmt.Sprintf("scenario_%s_%d", blockID, i))
		if parentScenario != PrimaryScenario {
			scenarioID = ScenarioID(fmt.Sprintf("%s.%d", parentScenario, i))
		}

		// Create the scenario with parent's state
		sst.CreateScenario(scenarioID, parentScenario)

		// Set the scalar value from the list
		outputKey := fmt.Sprintf("%s.value", blockID)
		sst.SetInScenario(scenarioID, outputKey, item)

		sst.explodedScenarios[scenarioID] = true
		newScenarios = append(newScenarios, scenarioID)
	}

	return newScenarios, nil
}

// Promote makes a scenario's variables the new primary
func (sst *ScenarioSymbolTable) Promote(scenarioID ScenarioID) error {
	st := sst.scenarios[scenarioID]
	if st == nil {
		return fmt.Errorf("scenario %s not found", scenarioID)
	}

	// Create new primary scenario with the promoted variables
	newPrimary := NewSymbolTable(sst.globals)
	for k, v := range st.variables {
		newPrimary.Set(k, v)
	}

	sst.scenarios[PrimaryScenario] = newPrimary
	sst.activeScenario = PrimaryScenario

	return nil
}

// GetAllScenarios returns all scenario IDs
func (sst *ScenarioSymbolTable) GetAllScenarios() []ScenarioID {
	var ids []ScenarioID
	for id := range sst.scenarios {
		ids = append(ids, id)
	}
	return ids
}

// GetScenarioChildren returns the child scenarios of a given scenario
func (sst *ScenarioSymbolTable) GetScenarioChildren(parentID ScenarioID) []ScenarioID {
	return sst.scenarioTree[parentID]
}

// IsExploded returns true if the scenario was created from a list explosion
func (sst *ScenarioSymbolTable) IsExploded(scenarioID ScenarioID) bool {
	return sst.explodedScenarios[scenarioID]
}

// ToSymbolTable converts the active scenario to a regular SymbolTable
// Used for backward compatibility with existing executors
func (sst *ScenarioSymbolTable) ToSymbolTable() *SymbolTable {
	st := NewSymbolTable(nil)

	// Copy globals
	for k, v := range sst.globals.variables {
		st.Set(k, v)
	}

	// Copy active scenario (overwrites globals if same key)
	if activeST := sst.scenarios[sst.activeScenario]; activeST != nil {
		for k, v := range activeST.variables {
			st.Set(k, v)
		}
	}

	return st
}

// GetVariables returns all variables in the active scenario (for serialization)
func (sst *ScenarioSymbolTable) GetVariables() map[string]*pb_v2.VariableValue {
	result := make(map[string]*pb_v2.VariableValue)

	// Merge globals and active scenario
	for k, v := range sst.globals.variables {
		result[k] = v
	}
	if activeST := sst.scenarios[sst.activeScenario]; activeST != nil {
		for k, v := range activeST.variables {
			result[k] = v
		}
	}

	return result
}

// Helper to extract items from a list VariableValue
func extractListItems(listVal *pb_v2.VariableValue) ([]*pb_v2.VariableValue, error) {
	if listVal == nil {
		return nil, fmt.Errorf("nil list value")
	}

	switch v := listVal.Value.(type) {
	case *pb_v2.VariableValue_ListVal:
		if v.ListVal == nil || len(v.ListVal.Values) == 0 {
			return nil, nil
		}
		// Convert structpb.ListValue to VariableValues
		var items []*pb_v2.VariableValue
		for _, item := range v.ListVal.Values {
			items = append(items, structpbValueToVariableValue(item))
		}
		return items, nil

	case *pb_v2.VariableValue_TransportListVal:
		if v.TransportListVal == nil {
			return nil, nil
		}
		var items []*pb_v2.VariableValue
		for _, t := range v.TransportListVal.Values {
			items = append(items, &pb_v2.VariableValue{
				Type:  pb_v2.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb_v2.VariableValue_TransportVal{TransportVal: t},
			})
		}
		return items, nil

	case *pb_v2.VariableValue_AccommodationListVal:
		if v.AccommodationListVal == nil {
			return nil, nil
		}
		var items []*pb_v2.VariableValue
		for _, a := range v.AccommodationListVal.Values {
			items = append(items, &pb_v2.VariableValue{
				Type:  pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
				Value: &pb_v2.VariableValue_AccommodationVal{AccommodationVal: a},
			})
		}
		return items, nil

	case *pb_v2.VariableValue_FlightListVal:
		if v.FlightListVal == nil {
			return nil, nil
		}
		var items []*pb_v2.VariableValue
		for _, f := range v.FlightListVal.Values {
			items = append(items, &pb_v2.VariableValue{
				Type:  pb_v2.VariableType_VAR_TYPE_FLIGHT,
				Value: &pb_v2.VariableValue_FlightVal{FlightVal: f},
			})
		}
		return items, nil

	default:
		return nil, fmt.Errorf("value is not a list type: %T", listVal.Value)
	}
}

// Helper to convert structpb.Value to VariableValue
func structpbValueToVariableValue(v *structpb.Value) *pb_v2.VariableValue {
	if v == nil {
		return nil
	}

	switch val := v.Kind.(type) {
	case *structpb.Value_StringValue:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: val.StringValue},
		}
	case *structpb.Value_NumberValue:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_INT,
			Value: &pb_v2.VariableValue_IntVal{IntVal: int64(val.NumberValue)},
		}
	case *structpb.Value_BoolValue:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_BOOL,
			Value: &pb_v2.VariableValue_BoolVal{BoolVal: val.BoolValue},
		}
	case *structpb.Value_StructValue:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_OBJECT,
			Value: &pb_v2.VariableValue_ObjectVal{ObjectVal: val.StructValue},
		}
	default:
		return nil
	}
}
