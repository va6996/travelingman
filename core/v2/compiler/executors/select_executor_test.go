package executors

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/va6996/travelingman/core/v2/compiler"
	pb_v1 "github.com/va6996/travelingman/pb"
	pb "github.com/va6996/travelingman/pb/v2"
)

func TestSelectExecutor_ResolveINT(t *testing.T) {
	e := &SelectExecutor{}
	st := compiler.NewSymbolTable(nil)

	// Setup options in Symbol Table
	opts := []*pb_v1.Transport{
		{Cost: &pb_v1.Cost{Value: 100}},
		{Cost: &pb_v1.Cost{Value: 200}},
	}
	st.Set("block_search.options", &pb.VariableValue{
		Type: pb.VariableType_VAR_TYPE_LIST,
		Value: &pb.VariableValue_TransportListVal{
			TransportListVal: &pb.TransportList{Values: opts},
		},
	})

	// Block definition
	block := &pb.Block{
		Id: "block_select",
		Inputs: map[string]*pb.Argument{
			"options": {
				Value: &pb.Argument_Reference{
					Reference: &pb.Reference{Ref: "block_search.options"},
				},
			},
		},
		Next: map[string]string{"next": "next_block"},
	}

	// Inputs with INT selection
	inputs := map[string]*pb.VariableValue{
		// The input "selection" comes from Resume inputs map
		"selection": {
			Type:  pb.VariableType_VAR_TYPE_INT,
			Value: &pb.VariableValue_IntVal{IntVal: 1}, // Index 1
		},
	}
	// We also need "options" input to be populated as per Engine logic
	optsVal, _ := st.Get("block_search.options")
	inputs["options"] = optsVal

	res, next, err := e.Execute(context.Background(), block, inputs, st)
	assert.NoError(t, err)
	assert.Equal(t, "next_block", next)
	assert.NotNil(t, res["selection"])
	assert.Equal(t, pb.VariableType_VAR_TYPE_TRANSPORT, res["selection"].Type)

	trans := res["selection"].GetTransportVal()
	assert.Equal(t, 200.0, trans.Cost.Value)
}

func TestSelectExecutor_Errors(t *testing.T) {
	e := &SelectExecutor{}
	st := compiler.NewSymbolTable(nil)
	block := &pb.Block{Id: "block"}

	// No options (but selection provided, forcing resolution)
	inputs := map[string]*pb.VariableValue{
		"selection": {
			Type:  pb.VariableType_VAR_TYPE_INT,
			Value: &pb.VariableValue_IntVal{IntVal: 0},
		},
	}
	_, _, err := e.Execute(context.Background(), block, inputs, st)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no options input found")

	// Invalid Index
	inputs = map[string]*pb.VariableValue{
		"options": {
			Type: pb.VariableType_VAR_TYPE_LIST,
			Value: &pb.VariableValue_TransportListVal{
				TransportListVal: &pb.TransportList{Values: []*pb_v1.Transport{{}}},
			},
		},
		"selection": {
			Type:  pb.VariableType_VAR_TYPE_INT,
			Value: &pb.VariableValue_IntVal{IntVal: 5}, // Index 5 (out of bounds)
		},
	}

	_, _, err = e.Execute(context.Background(), block, inputs, st)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "out of bounds")
}

func TestSelectExecutor_LegacyResume(t *testing.T) {
	e := &SelectExecutor{}
	st := compiler.NewSymbolTable(nil)

	// Set selection in symbol table (simulate previous run)
	sel := &pb.VariableValue{
		Type:  pb.VariableType_VAR_TYPE_TRANSPORT,
		Value: &pb.VariableValue_TransportVal{TransportVal: &pb_v1.Transport{}},
	}
	st.Set("block.selection", sel)

	block := &pb.Block{Id: "block", Next: map[string]string{"next": "next"}}
	// inputs can be nil or empty
	res, next, err := e.Execute(context.Background(), block, nil, st)

	assert.NoError(t, err)
	assert.Equal(t, "next", next)
	assert.Equal(t, sel, res["selection"])
}
