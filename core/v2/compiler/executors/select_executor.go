package executors

import (
	"context"
	"fmt"

	"github.com/va6996/travelingman/core/v2/compiler"
	"github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
)

type SelectExecutor struct{}

func (e *SelectExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	outputKey := fmt.Sprintf("%s.selection", block.Id)
	fmt.Printf("SelectExecutor: Checking for key '%s'\n", outputKey)

	// Check for selection in inputs (passed directly from Resume API)
	if inputSel, ok := inputs["selection"]; ok {
		fmt.Printf("SelectExecutor: Found selection in inputs: type=%v\n", inputSel.Type)

		// If it's an INT index, resolve it to the actual object from options
		if inputSel.Type == pb_v2.VariableType_VAR_TYPE_INT {
			return e.resolveSelectionFromIndex(block, inputs, st, inputSel.GetIntVal())
		}

		// Already an object, pass through
		return map[string]*pb_v2.VariableValue{
			"selection": inputSel,
		}, block.Next["next"], nil
	}

	// Check for prefixed selection in inputs (block_id.selection)
	if inputSel, ok := inputs[outputKey]; ok {
		fmt.Printf("SelectExecutor: Found selection in inputs with key %s: type=%v\n", outputKey, inputSel.Type)

		// If it's an INT index, resolve it to the actual object from options
		if inputSel.Type == pb_v2.VariableType_VAR_TYPE_INT {
			return e.resolveSelectionFromIndex(block, inputs, st, inputSel.GetIntVal())
		}

		// Already an object, pass through
		return map[string]*pb_v2.VariableValue{
			"selection": inputSel,
		}, block.Next["next"], nil
	}

	// Check for existing selection in symbol table (from previous execution)
	if val, err := st.Get(outputKey); err == nil {
		fmt.Println("SelectExecutor: Found existing selection in symbol table!")

		// If it's an INT, resolve it now
		if val.Type == pb_v2.VariableType_VAR_TYPE_INT {
			fmt.Println("SelectExecutor: Existing selection is INT, resolving to Transport...")
			return e.resolveSelectionFromIndex(block, inputs, st, val.GetIntVal())
		}

		// Already resolved, pass through
		return map[string]*pb_v2.VariableValue{
			"selection": val,
		}, block.Next["next"], nil
	}

	fmt.Printf("SelectExecutor: Key not found. No selection yet.\n")
	return nil, "", nil
}

// resolveSelectionFromIndex converts an INT selection index to the actual object from options
func (e *SelectExecutor) resolveSelectionFromIndex(block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable, index int64) (map[string]*pb_v2.VariableValue, string, error) {
	// Find the "options" input
	optionsArg, ok := inputs["options"]
	if !ok {
		// Try to get options from symbol table
		if optionsArg, err := st.Get("block_search_flight.options"); err == nil {
			optionsArg = optionsArg
		} else {
			return nil, "", fmt.Errorf("no options input found in inputs or symbol table")
		}
	}

	// Get the options list
	var optionsList []*pb.Transport

	// Check if options is already resolved
	if optionsArg.GetTransportListVal() != nil {
		optionsList = optionsArg.GetTransportListVal().Values
	} else if optionsArg.GetListVal() != nil {
		// Handle generic list
		fmt.Println("SelectExecutor: Warning - Generic list, trying to extract transports")
	}

	if optionsList == nil || len(optionsList) == 0 {
		return nil, "", fmt.Errorf("no options available to select from")
	}

	if index < 0 || index >= int64(len(optionsList)) {
		return nil, "", fmt.Errorf("selection index %d out of bounds (0-%d)", index, len(optionsList)-1)
	}

	selected := optionsList[index]

	fmt.Printf("SelectExecutor: Resolved index %d to transport\n", index)

	return map[string]*pb_v2.VariableValue{
		"selection": &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_TRANSPORT,
			Value: &pb_v2.VariableValue_TransportVal{TransportVal: selected},
		},
	}, block.Next["next"], nil
}
