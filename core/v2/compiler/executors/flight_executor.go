package executors

import (
	"context"
	"fmt"

	"github.com/va6996/travelingman/core/v2/compiler"
	pb "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/types/known/structpb"
)

type FlightExecutor struct {
	// Inject real dependencies here (e.g. Amadeus Client)
}

func (e *FlightExecutor) Execute(ctx context.Context, block *pb.Block, inputs map[string]*pb.VariableValue, st *compiler.SymbolTable) (map[string]*pb.VariableValue, string, error) {
	// 1. Extract inputs
	_, ok := inputs["origin"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'origin'")
	}

	// 2. Perform Logic (Mocking Amadeus search)
	// Return 2 dummy flight options

	flight1, _ := structpb.NewStruct(map[string]interface{}{
		"id":           "flight_1",
		"carrier":      "AA",
		"number":       "100",
		"price":        500,
		"arrival_time": "2026-06-01T10:00:00Z",
	})

	flight2, _ := structpb.NewStruct(map[string]interface{}{
		"id":           "flight_2",
		"carrier":      "UA",
		"number":       "200",
		"price":        550,
		"arrival_time": "2026-06-01T12:00:00Z",
	})

	listVal := &structpb.ListValue{
		Values: []*structpb.Value{
			structpb.NewStructValue(flight1),
			structpb.NewStructValue(flight2),
		},
	}

	// 3. Construct Output
	outputVar := &pb.VariableValue{
		Type:  pb.VariableType_VAR_TYPE_LIST,
		Value: &pb.VariableValue_ListVal{ListVal: listVal},
	}

	outputs := map[string]*pb.VariableValue{
		"options": outputVar,
	}

	// 4. Determine Next Block
	nextID := block.Next["next"]

	return outputs, nextID, nil
}
