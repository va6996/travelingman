package compiler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestNewScenarioSymbolTable(t *testing.T) {
	sst := NewScenarioSymbolTable()
	require.NotNil(t, sst)
	assert.NotNil(t, sst.globals)
	assert.NotNil(t, sst.scenarios)
	assert.NotNil(t, sst.scenarioTree)
	assert.NotNil(t, sst.explodedScenarios)
	assert.Equal(t, PrimaryScenario, sst.activeScenario)
}

func TestScenarioSymbolTable_GlobalVariables(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Set a global variable
	origin := &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
	}
	sst.SetGlobal("origin", origin)

	// Should be retrievable from globals
	val, err := sst.GetGlobal("origin")
	require.NoError(t, err)
	assert.Equal(t, "NYC", val.GetStringVal())

	// Should be accessible from active scenario
	val, err = sst.Get("origin")
	require.NoError(t, err)
	assert.Equal(t, "NYC", val.GetStringVal())
}

func TestScenarioSymbolTable_ScenarioIsolation(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Set global
	sst.SetGlobal("origin", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
	})

	// Create scenario A and set variable
	sst.CreateScenario("scenario_A", PrimaryScenario)
	sst.SetInScenario("scenario_A", "flight", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "Flight AA123"},
	})

	// Create scenario B and set different flight
	sst.CreateScenario("scenario_B", PrimaryScenario)
	sst.SetInScenario("scenario_B", "flight", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "Flight BA456"},
	})

	// Scenario A should have its own flight
	val, err := sst.GetFromScenario("scenario_A", "flight")
	require.NoError(t, err)
	assert.Equal(t, "Flight AA123", val.GetStringVal())

	// Scenario B should have different flight
	val, err = sst.GetFromScenario("scenario_B", "flight")
	require.NoError(t, err)
	assert.Equal(t, "Flight BA456", val.GetStringVal())

	// Both should share the global origin
	val, err = sst.GetFromScenario("scenario_A", "origin")
	require.NoError(t, err)
	assert.Equal(t, "NYC", val.GetStringVal())

	val, err = sst.GetFromScenario("scenario_B", "origin")
	require.NoError(t, err)
	assert.Equal(t, "NYC", val.GetStringVal())
}

func TestScenarioSymbolTable_Explode(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Create a list value
	listVal, err := structpb.NewList([]interface{}{"option1", "option2", "option3"})
	require.NoError(t, err)

	listVar := &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_LIST,
		Value: &pb_v2.VariableValue_ListVal{ListVal: listVal},
	}

	// Explode at block_1
	scenarios, err := sst.Explode(listVar, "block_1", PrimaryScenario)
	require.NoError(t, err)
	assert.Len(t, scenarios, 3)

	// Verify each scenario has a different value
	for i, scenarioID := range scenarios {
		val, err := sst.GetFromScenario(scenarioID, "block_1.value")
		require.NoError(t, err)
		assert.Equal(t, "option"+string(rune('1'+i)), val.GetStringVal())
		assert.True(t, sst.IsExploded(scenarioID))
	}
}

func TestScenarioSymbolTable_ExplodeEmptyList(t *testing.T) {
	sst := NewScenarioSymbolTable()

	emptyList, _ := structpb.NewList([]interface{}{})
	listVar := &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_LIST,
		Value: &pb_v2.VariableValue_ListVal{ListVal: emptyList},
	}

	_, err := sst.Explode(listVar, "block_1", PrimaryScenario)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot explode empty list")
}

func TestScenarioSymbolTable_ExplodeTransportList(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Create transport list (using V1 types which are in pb package)
	transportList := &pb_v2.TransportList{
		Values: []*pb.Transport{
			{Id: 1, ReferenceNumber: "TRANSPORT_001"},
			{Id: 2, ReferenceNumber: "TRANSPORT_002"},
		},
	}

	transportVar := &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_TRANSPORT,
		Value: &pb_v2.VariableValue_TransportListVal{TransportListVal: transportList},
	}

	scenarios, err := sst.Explode(transportVar, "select_transport", PrimaryScenario)
	require.NoError(t, err)
	assert.Len(t, scenarios, 2)

	// Check each scenario got a transport
	val, err := sst.GetFromScenario(scenarios[0], "select_transport.value")
	require.NoError(t, err)
	assert.Equal(t, int64(1), val.GetTransportVal().GetId())

	val, err = sst.GetFromScenario(scenarios[1], "select_transport.value")
	require.NoError(t, err)
	assert.Equal(t, int64(2), val.GetTransportVal().GetId())
}

func TestScenarioSymbolTable_Promote(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Set global
	sst.SetGlobal("origin", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
	})

	// Create and populate scenario A
	sst.CreateScenario("scenario_A", PrimaryScenario)
	sst.SetInScenario("scenario_A", "flight", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "Flight AA123"},
	})

	// Promote scenario A to primary
	err := sst.Promote("scenario_A")
	require.NoError(t, err)

	// Now primary should have the flight
	val, err := sst.GetFromScenario(PrimaryScenario, "flight")
	require.NoError(t, err)
	assert.Equal(t, "Flight AA123", val.GetStringVal())

	// And origin should still be there
	val, err = sst.GetFromScenario(PrimaryScenario, "origin")
	require.NoError(t, err)
	assert.Equal(t, "NYC", val.GetStringVal())
}

func TestScenarioSymbolTable_PromoteNonExistent(t *testing.T) {
	sst := NewScenarioSymbolTable()
	err := sst.Promote("non_existent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestScenarioSymbolTable_SetActiveScenario(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Set global and primary scenario value
	sst.SetGlobal("origin", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
	})
	sst.Set("flight", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "Flight Primary"},
	})

	// Create scenario A and switch to it
	sst.CreateScenario("scenario_A", PrimaryScenario)
	sst.SetActiveScenario("scenario_A")
	sst.Set("flight", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "Flight A"},
	})

	// Get from active scenario should return Flight A
	val, err := sst.Get("flight")
	require.NoError(t, err)
	assert.Equal(t, "Flight A", val.GetStringVal())

	// Switch back to primary
	sst.SetActiveScenario(PrimaryScenario)
	val, err = sst.Get("flight")
	require.NoError(t, err)
	assert.Equal(t, "Flight Primary", val.GetStringVal())
}

func TestScenarioSymbolTable_ResolveReferenceWithScenario(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Create scenarios
	sst.CreateScenario("scenario_A", PrimaryScenario)
	sst.SetInScenario("scenario_A", "flight.id", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "AA123"},
	})

	// Resolve with explicit scenario prefix
	val, err := sst.ResolveReferenceInScenario(PrimaryScenario, "scenario_A.flight.id")
	require.NoError(t, err)
	assert.Equal(t, "AA123", val.GetStringVal())
}

func TestScenarioSymbolTable_ScenarioHierarchy(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Set global
	sst.SetGlobal("traveler_count", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_INT,
		Value: &pb_v2.VariableValue_IntVal{IntVal: 2},
	})

	// Create parent scenario A
	sst.CreateScenario("scenario_A", PrimaryScenario)
	sst.SetInScenario("scenario_A", "flight", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "Flight A"},
	})

	// Create child scenario A.0
	sst.CreateScenario("scenario_A.0", "scenario_A")
	sst.SetInScenario("scenario_A.0", "hotel", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "Hotel 1"},
	})

	// Child should have access to parent's variables
	val, err := sst.GetFromScenario("scenario_A.0", "flight")
	require.NoError(t, err)
	assert.Equal(t, "Flight A", val.GetStringVal())

	// And global variables
	val, err = sst.GetFromScenario("scenario_A.0", "traveler_count")
	require.NoError(t, err)
	assert.Equal(t, int64(2), val.GetIntVal())

	// Check hierarchy
	children := sst.GetScenarioChildren(PrimaryScenario)
	assert.Contains(t, children, ScenarioID("scenario_A"))

	children = sst.GetScenarioChildren("scenario_A")
	assert.Contains(t, children, ScenarioID("scenario_A.0"))
}

func TestScenarioSymbolTable_FromSymbolTable(t *testing.T) {
	// Create a regular symbol table
	st := NewSymbolTable(nil)
	st.Set("origin", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
	})
	st.Set("destination", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "LAX"},
	})

	// Convert to scenario symbol table
	sst := FromSymbolTable(st)

	// Variables should be in primary scenario
	val, err := sst.GetFromScenario(PrimaryScenario, "origin")
	require.NoError(t, err)
	assert.Equal(t, "NYC", val.GetStringVal())

	val, err = sst.GetFromScenario(PrimaryScenario, "destination")
	require.NoError(t, err)
	assert.Equal(t, "LAX", val.GetStringVal())
}

func TestScenarioSymbolTable_ToSymbolTable(t *testing.T) {
	sst := NewScenarioSymbolTable()

	// Set global and active scenario variables
	sst.SetGlobal("origin", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
	})
	sst.Set("flight", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "AA123"},
	})

	// Convert to regular symbol table
	st := sst.ToSymbolTable()

	// Should have both global and active scenario variables
	val, err := st.Get("origin")
	require.NoError(t, err)
	assert.Equal(t, "NYC", val.GetStringVal())

	val, err = st.Get("flight")
	require.NoError(t, err)
	assert.Equal(t, "AA123", val.GetStringVal())
}

func TestScenarioSymbolTable_GetAllScenarios(t *testing.T) {
	sst := NewScenarioSymbolTable()

	sst.CreateScenario("scenario_A", PrimaryScenario)
	sst.CreateScenario("scenario_B", PrimaryScenario)
	sst.CreateScenario("scenario_C", "scenario_A")

	scenarios := sst.GetAllScenarios()
	assert.Len(t, scenarios, 3)
	assert.Contains(t, scenarios, ScenarioID("scenario_A"))
	assert.Contains(t, scenarios, ScenarioID("scenario_B"))
	assert.Contains(t, scenarios, ScenarioID("scenario_C"))
}

func TestScenarioSymbolTable_GetVariables(t *testing.T) {
	sst := NewScenarioSymbolTable()

	sst.SetGlobal("origin", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
	})
	sst.Set("flight", &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_STRING,
		Value: &pb_v2.VariableValue_StringVal{StringVal: "AA123"},
	})

	vars := sst.GetVariables()
	assert.Len(t, vars, 2)
	assert.Equal(t, "NYC", vars["origin"].GetStringVal())
	assert.Equal(t, "AA123", vars["flight"].GetStringVal())
}
