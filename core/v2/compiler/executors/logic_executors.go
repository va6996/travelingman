package executors

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/va6996/travelingman/core/v2/compiler"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// StartExecutor handles the BLOCK_TYPE_START block
// Outputs are defined in the block's Outputs map. For START blocks, the outputs
// typically come from global inputs. The executor resolves any references and
// passes through the output values.
type StartExecutor struct{}

func (e *StartExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	// Start block outputs are defined in the block's Outputs map
	// These outputs are typically passed from global inputs
	outputs := make(map[string]*pb_v2.VariableValue)

	// For each defined output, try to resolve it from:
	// 1. The output's default value (if defined as a literal in the blueprint)
	// 2. Global inputs (already in symbol table via block.GlobalInputs)
	// 3. Inputs passed to the executor

	// If no outputs defined, pass through all inputs
	if len(block.Outputs) == 0 {
		for k, v := range inputs {
			outputs[k] = v
		}
	} else {
		for outputName := range block.Outputs {
			// Try to resolve the output from inputs first
			if val, exists := inputs[outputName]; exists {
				// Check if the value is malformed (type set but no value)
				if val.Value == nil {
					// Try to resolve from symbol table (global inputs)
					if resolvedVal, err := st.ResolveReference(outputName); err == nil && resolvedVal != nil {
						outputs[outputName] = resolvedVal
						continue
					}
				} else {
					outputs[outputName] = val
					continue
				}
			}

			// Try to resolve from symbol table (global inputs)
			// Try both with and without block prefix
			if val, err := st.ResolveReference(outputName); err == nil && val != nil {
				outputs[outputName] = val
				continue
			}
			if val, err := st.ResolveReference("global." + outputName); err == nil && val != nil {
				outputs[outputName] = val
				continue
			}
		}
	}

	return outputs, block.Next["next"], nil
}

// ReturnExecutor handles the BLOCK_TYPE_RETURN block
// Marks the end of execution and gathers final outputs
type ReturnExecutor struct{}

func (e *ReturnExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	// Collect all referenced inputs as final outputs
	outputs := make(map[string]*pb_v2.VariableValue)
	for k, v := range inputs {
		outputs[k] = v
	}
	// Return empty string for next block to signal end of execution
	return outputs, "", nil
}

// CalculateExecutor handles the BLOCK_TYPE_CALCULATE block
// Supports:
// - Date math: add days to a base date
// - Cost summation: sum multiple cost values
type CalculateExecutor struct{}

func (e *CalculateExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	outputs := make(map[string]*pb_v2.VariableValue)

	// Check for operation type
	operation := ""
	if opVal, ok := inputs["operation"]; ok {
		operation = opVal.GetStringVal()
	}

	switch operation {
	case "sum":
		// Cost summation mode
		total, currency, err := e.calculateCostSum(inputs)
		if err != nil {
			return nil, "", fmt.Errorf("cost calculation failed: %w", err)
		}
		outputs["total_cost"] = &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_INT,
			Value: &pb_v2.VariableValue_IntVal{IntVal: int64(total)},
		}
		outputs["currency"] = &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: currency},
		}
		outputs["result"] = outputs["total_cost"]

	default:
		// Date math mode (default)
		result, err := e.calculateDateMath(inputs)
		if err != nil {
			// If date math fails, just pass through inputs
			for k, v := range inputs {
				outputs[k] = v
			}
		} else {
			outputs["result"] = result
		}
	}

	return outputs, block.Next["next"], nil
}

// calculateDateMath performs date arithmetic
func (e *CalculateExecutor) calculateDateMath(inputs map[string]*pb_v2.VariableValue) (*pb_v2.VariableValue, error) {
	// Get base_date
	baseDate, ok := inputs["base_date"]
	if !ok {
		return nil, fmt.Errorf("missing base_date input")
	}

	// Parse base date
	var t time.Time
	switch {
	case baseDate.GetDateVal() != "":
		parsed, err := time.Parse("2006-01-02", baseDate.GetDateVal())
		if err != nil {
			return nil, fmt.Errorf("invalid date format: %s", baseDate.GetDateVal())
		}
		t = parsed
	case baseDate.GetDatetimeVal() != nil:
		t = baseDate.GetDatetimeVal().AsTime()
	case baseDate.GetStringVal() != "":
		// Try parsing as date string
		dateStr := baseDate.GetStringVal()
		parsed, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			t = parsed
		} else {
			// Try RFC3339
			parsed, err = time.Parse(time.RFC3339, dateStr)
			if err == nil {
				t = parsed
			} else {
				// Try full timestamp format
				parsed, err = time.Parse("2006-01-02T15:04:05Z", dateStr)
				if err != nil {
					return nil, fmt.Errorf("invalid date string: %s", dateStr)
				}
				t = parsed
			}
		}
	case baseDate.GetIntVal() != 0:
		// Parse int as Unix timestamp
		t = time.Unix(baseDate.GetIntVal(), 0)
	default:
		return nil, fmt.Errorf("base_date must be a date value, got type: %v", baseDate.Type)
	}

	// Get days to add
	daysVal, ok := inputs["days"]
	if !ok {
		return nil, fmt.Errorf("missing days input")
	}

	var days int
	switch {
	case daysVal.GetIntVal() != 0:
		days = int(daysVal.GetIntVal())
	case daysVal.GetStringVal() != "":
		d, err := strconv.Atoi(daysVal.GetStringVal())
		if err != nil {
			return nil, fmt.Errorf("invalid days value: %s", daysVal.GetStringVal())
		}
		days = d
	default:
		return nil, fmt.Errorf("days must be a number")
	}

	// Add days
	result := t.AddDate(0, 0, days)

	return &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_DATETIME,
		Value: &pb_v2.VariableValue_DatetimeVal{DatetimeVal: timestamppb.New(result)},
	}, nil
}

// calculateCostSum sums up cost values from inputs
func (e *CalculateExecutor) calculateCostSum(inputs map[string]*pb_v2.VariableValue) (float64, string, error) {
	var total float64
	currency := "USD"

	for key, val := range inputs {
		if key == "operation" || key == "values" {
			continue
		}

		// Handle different value types
		switch {
		case val.GetIntVal() != 0:
			total += float64(val.GetIntVal())

		case val.GetStringVal() != "":
			// Try parsing as number
			if f, err := strconv.ParseFloat(val.GetStringVal(), 64); err == nil {
				total += f
			}

		case val.GetTransportVal() != nil:
			if val.GetTransportVal().Cost != nil {
				total += val.GetTransportVal().Cost.Value
				if val.GetTransportVal().Cost.Currency != "" {
					currency = val.GetTransportVal().Cost.Currency
				}
			}

		case val.GetAccommodationVal() != nil:
			if val.GetAccommodationVal().Cost != nil {
				total += val.GetAccommodationVal().Cost.Value
				if val.GetAccommodationVal().Cost.Currency != "" {
					currency = val.GetAccommodationVal().Cost.Currency
				}
			}

		case val.GetObjectVal() != nil:
			// Try to extract cost from object
			obj := val.GetObjectVal()
			if costField, exists := obj.Fields["value"]; exists {
				total += costField.GetNumberValue()
			}
			if currField, exists := obj.Fields["currency"]; exists && currField.GetStringValue() != "" {
				currency = currField.GetStringValue()
			}
		}
	}

	return total, currency, nil
}

// FilterExecutor handles the BLOCK_TYPE_FILTER block
// Filters a list based on criteria
type FilterExecutor struct{}

func (e *FilterExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	// Get the list to filter
	listInput, ok := inputs["list"]
	if !ok {
		return nil, "", fmt.Errorf("filter block requires 'list' input")
	}

	// Get filter parameters
	field := ""
	if f, ok := inputs["field"]; ok {
		field = f.GetStringVal()
	}

	operator := ""
	if op, ok := inputs["operator"]; ok {
		operator = op.GetStringVal()
	}

	threshold := ""
	if th, ok := inputs["threshold"]; ok {
		threshold = th.GetStringVal()
	}

	// If no filter criteria, pass through
	if field == "" || operator == "" || threshold == "" {
		return map[string]*pb_v2.VariableValue{
			"filtered": listInput,
		}, block.Next["next"], nil
	}

	// Apply filtering based on list type
	filtered, err := e.applyFilter(listInput, field, operator, threshold)
	if err != nil {
		// On error, pass through unfiltered
		fmt.Printf("FilterExecutor: filtering failed: %v\n", err)
		return map[string]*pb_v2.VariableValue{
			"filtered": listInput,
		}, block.Next["next"], nil
	}

	return map[string]*pb_v2.VariableValue{
		"filtered": filtered,
	}, block.Next["next"], nil
}

// applyFilter applies filter criteria to a list
func (e *FilterExecutor) applyFilter(list *pb_v2.VariableValue, field, operator, threshold string) (*pb_v2.VariableValue, error) {
	// Parse threshold as number for numeric comparisons
	thresholdNum, _ := strconv.ParseFloat(threshold, 64)

	// Handle TransportList
	if tl := list.GetTransportListVal(); tl != nil {
		var filtered []*pb.Transport
		for _, t := range tl.Values {
			if e.matchesCriteria(t, field, operator, threshold, thresholdNum) {
				filtered = append(filtered, t)
			}
		}
		return &pb_v2.VariableValue{
			Type: pb_v2.VariableType_VAR_TYPE_LIST,
			Value: &pb_v2.VariableValue_TransportListVal{
				TransportListVal: &pb_v2.TransportList{Values: filtered},
			},
		}, nil
	}

	// Handle AccommodationList
	if al := list.GetAccommodationListVal(); al != nil {
		var filtered []*pb.Accommodation
		for _, a := range al.Values {
			if e.matchesAccommodationCriteria(a, field, operator, threshold, thresholdNum) {
				filtered = append(filtered, a)
			}
		}
		return &pb_v2.VariableValue{
			Type: pb_v2.VariableType_VAR_TYPE_LIST,
			Value: &pb_v2.VariableValue_AccommodationListVal{
				AccommodationListVal: &pb_v2.AccommodationList{Values: filtered},
			},
		}, nil
	}

	// Default: pass through
	return list, nil
}

// matchesCriteria checks if a transport matches the filter criteria
func (e *FilterExecutor) matchesCriteria(t *pb.Transport, field, operator, threshold string, thresholdNum float64) bool {
	// Get value based on field
	var value float64
	fieldLower := strings.ToLower(field)

	switch {
	case strings.Contains(fieldLower, "cost") || strings.Contains(fieldLower, "price"):
		if t.Cost != nil {
			value = t.Cost.Value
		}
	default:
		// Unknown field - include by default
		return true
	}

	// Apply operator
	switch operator {
	case "<":
		return value < thresholdNum
	case "<=":
		return value <= thresholdNum
	case ">":
		return value > thresholdNum
	case ">=":
		return value >= thresholdNum
	case "==", "=":
		return value == thresholdNum
	default:
		return true
	}
}

// matchesAccommodationCriteria checks if an accommodation matches the filter criteria
func (e *FilterExecutor) matchesAccommodationCriteria(a *pb.Accommodation, field, operator, threshold string, thresholdNum float64) bool {
	// Get value based on field
	var value float64
	fieldLower := strings.ToLower(field)

	switch {
	case strings.Contains(fieldLower, "cost") || strings.Contains(fieldLower, "price"):
		if a.Cost != nil {
			value = a.Cost.Value
		}
	case strings.Contains(fieldLower, "rating"):
		if a.Preferences != nil {
			value = float64(a.Preferences.Rating)
		}
	default:
		// Unknown field - include by default
		return true
	}

	// Apply operator
	switch operator {
	case "<":
		return value < thresholdNum
	case "<=":
		return value <= thresholdNum
	case ">":
		return value > thresholdNum
	case ">=":
		return value >= thresholdNum
	case "==", "=":
		return value == thresholdNum
	default:
		return true
	}
}
