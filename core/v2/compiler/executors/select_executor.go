package executors

import (
	"context"
	"fmt"

	"github.com/va6996/travelingman/core/v2/compiler"
	pb "github.com/va6996/travelingman/pb/v2"
)

type SelectExecutor struct{}

func (e *SelectExecutor) Execute(ctx context.Context, block *pb.Block, inputs map[string]*pb.VariableValue, st *compiler.SymbolTable) (map[string]*pb.VariableValue, string, error) {
	// 1. Check if we have already executed this block (Resume scenario)
	// The output variable is typically named "{block_id}.selection"
	// But inside the block execution, we don't know the full key unless we construct it.
	// However, the Engine sets the output AFTER execution.
	// If we are re-running, the Engine has loaded the Symbol Table with previous values.

	// We check if the output key exists.
	outputKey := fmt.Sprintf("%s.selection", block.Id)
	// Debug print
	fmt.Printf("SelectExecutor: Checking for key '%s'\n", outputKey)

	if val, err := st.Get(outputKey); err == nil {
		// Already selected!
		fmt.Println("SelectExecutor: Found existing selection! Resuming...")
		return map[string]*pb.VariableValue{
			"selection": val,
		}, block.Next["next"], nil
	} else {
		fmt.Printf("SelectExecutor: Key not found. Error: %v\n", err)
	}

	// 2. Check for "user_selection" input (Alternative Injection)
	if val, err := st.Get("user_selection"); err == nil {
		return map[string]*pb.VariableValue{
			"selection": val,
		}, block.Next["next"], nil
	}

	// No selection yet.
	return nil, "", nil
}
