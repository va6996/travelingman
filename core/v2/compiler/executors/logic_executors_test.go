package executors

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/va6996/travelingman/core/v2/compiler"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
)

func TestCalculateExecutor_DateMath(t *testing.T) {
	executor := &CalculateExecutor{}
	ctx := context.Background()
	st := compiler.NewSymbolTable(nil)

	block := &pb_v2.Block{
		Id:   "block_calc",
		Type: pb_v2.BlockType_BLOCK_TYPE_CALCULATE,
		Next: map[string]string{"next": "block_next"},
	}

	inputs := map[string]*pb_v2.VariableValue{
		"base_date": {
			Type:  pb_v2.VariableType_VAR_TYPE_DATE,
			Value: &pb_v2.VariableValue_DateVal{DateVal: "2026-03-15"},
		},
		"days": {
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: "5"},
		},
		"unit": {
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: "days"},
		},
	}

	outputs, nextBlock, err := executor.Execute(ctx, block, inputs, st)
	require.NoError(t, err)
	assert.Equal(t, "block_next", nextBlock)
	assert.NotNil(t, outputs["result"])

	// Result should be 2026-03-20
	result := outputs["result"]
	assert.Equal(t, pb_v2.VariableType_VAR_TYPE_DATETIME, result.Type)
	assert.Equal(t, "2026-03-20", result.GetDatetimeVal().AsTime().Format("2006-01-02"))
}

func TestCalculateExecutor_CostSum(t *testing.T) {
	executor := &CalculateExecutor{}
	ctx := context.Background()
	st := compiler.NewSymbolTable(nil)

	block := &pb_v2.Block{
		Id:   "block_cost",
		Type: pb_v2.BlockType_BLOCK_TYPE_CALCULATE,
		Next: map[string]string{"next": ""},
	}

	// Create transport with cost
	transport := &pb.Transport{
		Cost: &pb.Cost{Value: 350.00, Currency: "USD"},
	}

	// Create accommodation with cost
	accommodation := &pb.Accommodation{
		Cost: &pb.Cost{Value: 150.00, Currency: "USD"},
	}

	inputs := map[string]*pb_v2.VariableValue{
		"operation": {
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: "sum"},
		},
		"flight_cost": {
			Type:  pb_v2.VariableType_VAR_TYPE_TRANSPORT,
			Value: &pb_v2.VariableValue_TransportVal{TransportVal: transport},
		},
		"hotel_cost": {
			Type:  pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
			Value: &pb_v2.VariableValue_AccommodationVal{AccommodationVal: accommodation},
		},
	}

	outputs, _, err := executor.Execute(ctx, block, inputs, st)
	require.NoError(t, err)

	// Total should be 500
	assert.NotNil(t, outputs["total_cost"])
	assert.Equal(t, int64(500), outputs["total_cost"].GetIntVal())

	// Currency should be USD
	assert.NotNil(t, outputs["currency"])
	assert.Equal(t, "USD", outputs["currency"].GetStringVal())
}

func TestFilterExecutor_TransportByCost(t *testing.T) {
	executor := &FilterExecutor{}
	ctx := context.Background()
	st := compiler.NewSymbolTable(nil)

	block := &pb_v2.Block{
		Id:   "block_filter",
		Type: pb_v2.BlockType_BLOCK_TYPE_FILTER,
		Next: map[string]string{"next": "block_next"},
	}

	// Create list of transports with varying costs
	transports := &pb_v2.TransportList{
		Values: []*pb.Transport{
			{Id: 1, Cost: &pb.Cost{Value: 100.00}},
			{Id: 2, Cost: &pb.Cost{Value: 250.00}},
			{Id: 3, Cost: &pb.Cost{Value: 500.00}},
			{Id: 4, Cost: &pb.Cost{Value: 150.00}},
		},
	}

	inputs := map[string]*pb_v2.VariableValue{
		"list": {
			Type:  pb_v2.VariableType_VAR_TYPE_LIST,
			Value: &pb_v2.VariableValue_TransportListVal{TransportListVal: transports},
		},
		"field": {
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: "cost"},
		},
		"operator": {
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: "<"},
		},
		"threshold": {
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: "200"},
		},
	}

	outputs, nextBlock, err := executor.Execute(ctx, block, inputs, st)
	require.NoError(t, err)
	assert.Equal(t, "block_next", nextBlock)

	// Should filter to 2 transports (100 and 150)
	filtered := outputs["filtered"]
	require.NotNil(t, filtered)

	filteredList := filtered.GetTransportListVal()
	require.NotNil(t, filteredList)
	assert.Len(t, filteredList.Values, 2)

	// Check they are the right ones
	assert.Equal(t, int64(1), filteredList.Values[0].Id)
	assert.Equal(t, int64(4), filteredList.Values[1].Id)
}

func TestStartExecutor_PassThrough(t *testing.T) {
	executor := &StartExecutor{}
	ctx := context.Background()
	st := compiler.NewSymbolTable(nil)

	block := &pb_v2.Block{
		Id:   "block_start",
		Type: pb_v2.BlockType_BLOCK_TYPE_START,
		Next: map[string]string{"next": "block_search"},
	}

	inputs := map[string]*pb_v2.VariableValue{
		"origin": {
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: "NYC"},
		},
		"destination": {
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: "LAX"},
		},
	}

	outputs, nextBlock, err := executor.Execute(ctx, block, inputs, st)
	require.NoError(t, err)
	assert.Equal(t, "block_search", nextBlock)
	assert.Equal(t, "NYC", outputs["origin"].GetStringVal())
	assert.Equal(t, "LAX", outputs["destination"].GetStringVal())
}

func TestReturnExecutor_EndExecution(t *testing.T) {
	executor := &ReturnExecutor{}
	ctx := context.Background()
	st := compiler.NewSymbolTable(nil)

	block := &pb_v2.Block{
		Id:   "block_return",
		Type: pb_v2.BlockType_BLOCK_TYPE_RETURN,
		Next: map[string]string{},
	}

	inputs := map[string]*pb_v2.VariableValue{
		"total_cost": {
			Type:  pb_v2.VariableType_VAR_TYPE_INT,
			Value: &pb_v2.VariableValue_IntVal{IntVal: 500},
		},
	}

	outputs, nextBlock, err := executor.Execute(ctx, block, inputs, st)
	require.NoError(t, err)
	assert.Equal(t, "", nextBlock) // Empty string signals end
	assert.Equal(t, int64(500), outputs["total_cost"].GetIntVal())
}
