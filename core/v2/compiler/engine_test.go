package compiler

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/types/known/structpb"
)

// Alias for backward compatibility in tests
var (
	VariableType_VAR_TYPE_LIST         = pb_v2.VariableType_VAR_TYPE_LIST
	VariableType_VAR_TYPE_STRING       = pb_v2.VariableType_VAR_TYPE_STRING
	BlockType_BLOCK_TYPE_SEARCH_FLIGHT = pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT
	BlockType_BLOCK_TYPE_SELECT        = pb_v2.BlockType_BLOCK_TYPE_SELECT
)

// MockExecutor for testing
type MockExecutor struct {
	OutputValue map[string]*pb_v2.VariableValue
	NextBlock   string
	ShouldPause bool
	ShouldError bool
}

func (m *MockExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	if m.ShouldError {
		return nil, "", fmt.Errorf("mock execution error")
	}
	if m.ShouldPause {
		return nil, "", nil
	}
	return m.OutputValue, m.NextBlock, nil
}

func TestEngineExecuteSimpleFlow(t *testing.T) {
	ctx := context.Background()
	engine := NewEngine()

	// Register mock executors
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, &MockExecutor{
		OutputValue: map[string]*pb_v2.VariableValue{
			"options": {
				Type: pb_v2.VariableType_VAR_TYPE_LIST,
				Value: &pb_v2.VariableValue_ListVal{
					ListVal: &structpb.ListValue{},
				},
			},
		},
		NextBlock: "block_select",
	})

	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_SELECT, &MockExecutor{
		ShouldPause: true,
	})

	blueprint := &pb_v2.Blueprint{
		Id:   "test_bp",
		Name: "Test Blueprint",
		Blocks: []*pb_v2.Block{
			{
				Id:   "block_search",
				Type: pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
				Name: "Search Flights",
				Next: map[string]string{"next": "block_select"},
			},
			{
				Id:   "block_select",
				Type: pb_v2.BlockType_BLOCK_TYPE_SELECT,
				Name: "Select Flight",
				Next: map[string]string{"next": ""},
			},
		},
		StartBlockId: "block_search",
	}

	execCtx, err := engine.Execute(ctx, blueprint, nil)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !execCtx.IsPaused {
		t.Error("Expected execution to be paused at SELECT block")
	}

	if execCtx.CurrentBlockId != "block_select" {
		t.Errorf("Expected current block to be 'block_select', got '%s'", execCtx.CurrentBlockId)
	}

	// Verify variables were stored
	if _, ok := execCtx.Variables["block_search.options"]; !ok {
		t.Error("Expected 'block_search.options' to be in variables")
	}
}

func TestEngineResumeFromPause(t *testing.T) {
	ctx := context.Background()
	engine := NewEngine()

	// Register executors
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, &MockExecutor{
		OutputValue: map[string]*pb_v2.VariableValue{
			"options": {Type: pb_v2.VariableType_VAR_TYPE_LIST},
		},
		NextBlock: "block_select",
	})

	// Select executor that checks for existing selection
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_SELECT, &SelectTestExecutor{})

	blueprint := &pb_v2.Blueprint{
		Id: "test_bp",
		Blocks: []*pb_v2.Block{
			{
				Id:   "block_search",
				Type: pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
				Name: "Search Flights",
				Next: map[string]string{"next": "block_select"},
			},
			{
				Id:   "block_select",
				Type: pb_v2.BlockType_BLOCK_TYPE_SELECT,
				Name: "Select Flight",
				Next: map[string]string{"next": ""},
			},
		},
		StartBlockId: "block_search",
	}

	// First run - should pause
	execCtx, err := engine.Execute(ctx, blueprint, nil)
	if err != nil {
		t.Fatalf("First execute failed: %v", err)
	}
	if !execCtx.IsPaused {
		t.Fatal("Expected to pause on first run")
	}

	// Resume with selection injected
	resumeInputs := map[string]*pb_v2.VariableValue{
		"block_select.selection": {
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: "selected_option"},
		},
	}
	for k, v := range execCtx.Variables {
		resumeInputs[k] = v
	}

	execCtx2, err := engine.Execute(ctx, blueprint, resumeInputs)
	if err != nil {
		t.Fatalf("Resume execute failed: %v", err)
	}

	if execCtx2.IsPaused {
		t.Error("Expected execution to complete, not pause again")
	}
}

// SelectTestExecutor mimics the real SelectExecutor behavior
type SelectTestExecutor struct{}

func (e *SelectTestExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	outputKey := block.Id + ".selection"
	if val, err := st.Get(outputKey); err == nil {
		return map[string]*pb_v2.VariableValue{"selection": val}, block.Next["next"], nil
	}
	return nil, "", nil
}

func TestSymbolTableResolveReference(t *testing.T) {
	st := NewSymbolTable(nil)

	st.Set("block_a.output", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "test_value"},
	})

	// Test exact match
	val, err := st.ResolveReference("block_a.output")
	if err != nil {
		t.Fatalf("ResolveReference failed: %v", err)
	}
	if val.GetStringVal() != "test_value" {
		t.Errorf("Expected 'test_value', got '%s'", val.GetStringVal())
	}
}

func TestSymbolTableDeepPathResolution(t *testing.T) {
	st := NewSymbolTable(nil)

	// Create a transport with nested flight data
	transport := &pb.Transport{
		Cost: &pb.Cost{
			Value:    299.99,
			Currency: "USD",
		},
	}

	st.Set("block_flight.selection", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_OBJECT,
		Value: &pb_v2.VariableValue_TransportVal{TransportVal: transport},
	})

	tests := []struct {
		name     string
		ref      string
		expected interface{}
		wantErr  bool
	}{
		{
			name:     "simple exact match",
			ref:      "block_flight.selection",
			expected: transport,
		},
		{
			name:     "deep path to cost",
			ref:      "block_flight.selection.cost",
			expected: transport.Cost,
		},
		{
			name:     "deep path to cost.value",
			ref:      "block_flight.selection.cost.value",
			expected: int64(299), // Note: Floats are converted to int in VariableValue
		},
		{
			name:     "deep path to cost.currency",
			ref:      "block_flight.selection.cost.currency",
			expected: "USD",
		},
		{
			name:     "details pass through to cost",
			ref:      "block_flight.selection.details.cost",
			expected: transport.Cost,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, err := st.ResolveReference(tt.ref)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error for ref '%s', got nil", tt.ref)
				}
				return
			}
			if err != nil {
				t.Fatalf("ResolveReference failed for '%s': %v", tt.ref, err)
			}

			// Verify the value
			switch expected := tt.expected.(type) {
			case string:
				if val.GetStringVal() != expected {
					t.Errorf("Expected '%s', got '%s'", expected, val.GetStringVal())
				}
			case float64:
				gotVal := 0.0
				if val.GetIntVal() != 0 {
					gotVal = float64(val.GetIntVal())
				}
				if gotVal != expected {
					t.Errorf("Expected %f, got %f", expected, gotVal)
				}
			case int64:
				if val.GetIntVal() != expected {
					t.Errorf("Expected %d, got %d", expected, val.GetIntVal())
				}
			case *pb.Cost:
				objVal := val.GetObjectVal()
				if objVal == nil {
					t.Error("Expected object value, got nil")
				}
			}
		})
	}
}

func TestSymbolTableWrapUnwrap(t *testing.T) {
	st := NewSymbolTable(nil)

	tests := []struct {
		name  string
		input interface{}
	}{
		{name: "string", input: "test"},
		{name: "int64", input: int64(42)},
		{name: "int", input: int(42)},
		{name: "float64", input: float64(3)}, // Note: floats are converted to int
		{name: "bool", input: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Wrap
			wrapped, err := st.wrapValue(tt.input)
			if err != nil {
				t.Fatalf("wrapValue failed: %v", err)
			}

			// Unwrap
			unwrapped, err := st.unwrapValue(wrapped)
			if err != nil {
				t.Fatalf("unwrapValue failed: %v", err)
			}

			// Compare
			// Special handling for float/int conversion
			if tt.name == "float64" {
				// float64 is stored as int64 in wrapValue
				expected := int64(tt.input.(float64))
				if unwrapped.(int64) != expected {
					t.Errorf("Expected %v, got %v", expected, unwrapped)
				}
			} else {
				if fmt.Sprintf("%v", unwrapped) != fmt.Sprintf("%v", tt.input) {
					t.Errorf("Expected %v, got %v", tt.input, unwrapped)
				}
			}
		})
	}
}

func TestSymbolTableWrapUnwrap_ComplexTypes(t *testing.T) {
	st := NewSymbolTable(nil)

	// Test Cost
	cost := &pb.Cost{Value: 100.0, Currency: "USD"}
	wrapped, err := st.wrapValue(cost)
	assert.NoError(t, err)
	assert.Equal(t, pb_v2.VariableType_VAR_TYPE_OBJECT, wrapped.Type)

	// Test Generic Proto
	// Using a proto that isn't special cased, e.g. pb.BaggagePolicy
	bp := &pb.BaggagePolicy{Type: pb.BaggageType_BAGGAGE_TYPE_CHECKED}
	wrapped, err = st.wrapValue(bp)
	assert.NoError(t, err)
	assert.Equal(t, pb_v2.VariableType_VAR_TYPE_OBJECT, wrapped.Type)
	// Should verify _type field
	sVal := wrapped.GetObjectVal()
	assert.Contains(t, sVal.Fields, "_type")
}

func TestGetProperty_Struct(t *testing.T) {
	st := NewSymbolTable(nil)

	type TestStruct struct {
		Name string `json:"name_json"`
		Age  int
	}

	obj := TestStruct{Name: "Alice", Age: 30}

	// By Name
	val, err := st.getProperty(obj, "Age")
	assert.NoError(t, err)
	assert.Equal(t, 30, val)

	// By JSON tag
	val, err = st.getProperty(obj, "name_json")
	assert.NoError(t, err)
	assert.Equal(t, "Alice", val)

	// Case insensitive
	val, err = st.getProperty(obj, "age")
	assert.NoError(t, err)
	assert.Equal(t, 30, val)
}

func TestSymbolTable_EdgeCases(t *testing.T) {
	st := NewSymbolTable(nil)

	// Map Support
	m := map[string]interface{}{"key": "value"}
	val, err := st.getProperty(m, "key")
	assert.NoError(t, err)
	assert.Equal(t, "value", val)

	_, err = st.getProperty(m, "missing")
	assert.Error(t, err)

	// Invalid Types in getProperty
	_, err = st.getProperty(123, "prop") // Int doesn't have props
	assert.Error(t, err)

	// Nil value in resolvePath
	nilVar := &pb_v2.VariableValue{Type: pb_v2.VariableType_VAR_TYPE_STRING} // Value is nil (oneof not set)
	_, err = st.resolvePath(nilVar, []string{"prop"})
	assert.Error(t, err)

	// Wrap unknown type
	_, err = st.wrapValue(complex(1, 1))
	assert.Error(t, err)
}

func TestEngine_ExecutionError(t *testing.T) {
	e := NewEngine()
	e.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, &MockExecutor{
		ShouldError: true,
	})

	bp := &pb_v2.Blueprint{
		StartBlockId: "start",
		Blocks:       []*pb_v2.Block{{Id: "start", Type: pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT}},
	}

	_, err := e.Execute(context.Background(), bp, nil)
	assert.Error(t, err)
}

func TestResolveArgument(t *testing.T) {
	e := NewEngine()
	st := NewSymbolTable(nil)
	st.Set("var", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "resolved"},
	})

	// Literal
	argLit := &pb_v2.Argument{Value: &pb_v2.Argument_Literal{Literal: "lit"}}
	val, err := e.resolveArgument(st, argLit)
	assert.NoError(t, err)
	assert.Equal(t, "lit", val.GetStringVal())

	// Reference
	argRef := &pb_v2.Argument{Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "var"}}}
	val, err = e.resolveArgument(st, argRef)
	assert.NoError(t, err)
	assert.Equal(t, "resolved", val.GetStringVal())

	// Missing Ref
	argBad := &pb_v2.Argument{Value: &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: "missing"}}}
	_, err = e.resolveArgument(st, argBad)
	assert.Error(t, err)

	// Expression (Not Implemented)
	argExpr := &pb_v2.Argument{Value: &pb_v2.Argument_Expression{}}
	_, err = e.resolveArgument(st, argExpr)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not implemented")
}

func TestSymbolTableWrapUnwrap_MoreTypes(t *testing.T) {
	st := NewSymbolTable(nil)

	// List
	list := &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_LIST,
		Value: &pb_v2.VariableValue_ListVal{ListVal: &structpb.ListValue{}},
	}
	unwrapped, err := st.unwrapValue(list)
	assert.NoError(t, err)
	assert.IsType(t, &structpb.ListValue{}, unwrapped)

	// Flight List
	flightList := &pb_v2.VariableValue{
		Type: pb_v2.VariableType_VAR_TYPE_LIST,
		Value: &pb_v2.VariableValue_FlightListVal{
			FlightListVal: &pb_v2.FlightList{},
		},
	}
	unwrapped, err = st.unwrapValue(flightList)
	assert.NoError(t, err)
	assert.IsType(t, &pb_v2.FlightList{}, unwrapped)
}

// TestEngine_ExecuteWithScenarios tests the scenario-aware execution
func TestEngine_ExecuteWithScenarios(t *testing.T) {
	ctx := context.Background()
	engine := NewEngine()

	// Register mock executors
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_START, &MockExecutor{
		OutputValue: map[string]*pb_v2.VariableValue{
			"origin": {
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
			},
		},
		NextBlock: "block_search",
	})

	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, &MockExecutor{
		OutputValue: map[string]*pb_v2.VariableValue{
			"options": {
				Type: pb_v2.VariableType_VAR_TYPE_LIST,
				Value: &pb_v2.VariableValue_ListVal{
					ListVal: &structpb.ListValue{},
				},
			},
		},
		NextBlock: "block_return",
	})

	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_RETURN, &MockExecutor{
		OutputValue: map[string]*pb_v2.VariableValue{},
		NextBlock:   "",
	})

	blueprint := &pb_v2.Blueprint{
		Id:   "test_bp",
		Name: "Test Blueprint with Scenarios",
		Blocks: []*pb_v2.Block{
			{
				Id:   "block_start",
				Type: pb_v2.BlockType_BLOCK_TYPE_START,
				Name: "Start",
				Next: map[string]string{"next": "block_search"},
			},
			{
				Id:   "block_search",
				Type: pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
				Name: "Search Flights",
				Next: map[string]string{"next": "block_return"},
			},
			{
				Id:   "block_return",
				Type: pb_v2.BlockType_BLOCK_TYPE_RETURN,
				Name: "Return",
				Next: map[string]string{},
			},
		},
		StartBlockId: "block_start",
	}

	execCtx, err := engine.ExecuteWithScenarios(ctx, blueprint, nil)
	assert.NoError(t, err)
	assert.NotNil(t, execCtx)
	assert.False(t, execCtx.IsPaused)

	// Should have primary scenario
	assert.Contains(t, execCtx.ActiveScenarios, string(PrimaryScenario))

	// Variables should be populated
	assert.NotEmpty(t, execCtx.Variables)
}

// TestScenarioSymbolTable_Integration tests the ScenarioSymbolTable with the Engine
func TestScenarioSymbolTable_Integration(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Set global inputs
	sst.SetGlobal("origin", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
	})
	sst.SetGlobal("destination", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "LAX"},
	})

	// Execute in primary scenario
	sst.SetActiveScenario(PrimaryScenario)
	sst.Set("block_search.options", &pb_v2.VariableValue{
		Type: pb_v2.VariableType_VAR_TYPE_LIST,
	})

	// Convert to regular symbol table for executor compatibility
	st := sst.ToSymbolTable()

	// Should have all variables
	val, err := st.Get("origin")
	assert.NoError(t, err)
	assert.Equal(t, "NYC", val.GetStringVal())

	val, err = st.Get("destination")
	assert.NoError(t, err)
	assert.Equal(t, "LAX", val.GetStringVal())

	val, err = st.Get("block_search.options")
	assert.NoError(t, err)
	assert.NotNil(t, val)
}
