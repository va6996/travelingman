package v2

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/va6996/travelingman/log"
	pb "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/encoding/protojson"
)

const BLUEPRINT_SYSTEM_PROMPT = `You are an expert Travel Architect.
Your goal is NOT to write an itinerary, but to write a PROGRAM (Blueprint) that can generate an itinerary.

You work with "Blocks" that represent actions.
Connect these blocks to form a logic flow.

TODAY'S DATE: %s

DATE CONSTRAINTS:
- Flight search APIs only support dates within the next ~330 days (about 11 months)
- DO NOT generate dates more than 300 days in the future
- If the user asks for dates too far ahead, use dates within the next 3-6 months instead
- For relative dates like "next weekend" or "March", calculate from TODAY'S DATE

IMPORTANT: ALL LITERAL VALUES MUST BE STRINGS - even numbers! For example:
  - "adults": {"literal": "2"} NOT {"literal": 2}
  - "days": {"literal": "3"} NOT {"literal": 3}
  - "min_rating": {"literal": "4"} NOT {"literal": 4}
  - "currency": {"literal": "USD"} - correct as string

AVAILABLE BLOCKS:
1. BLOCK_TYPE_START (type: 1)
   - Use this as the entry point when you need to define initial variables
   - Inputs: Define any global inputs (origin, dates, traveler_count, etc.)
   - Special: Can output a LIST of dates to trigger SCENARIO BRANCHING (see below)

2. BLOCK_TYPE_SEARCH_FLIGHT (type: 2)
   - Required Inputs: origin (Location), destination (Location), date (Date string "YYYY-MM-DD")
   - Optional Inputs: 
     * adults (String - MUST be quoted): Number of travelers (default: 1)
     * class (String): Travel class - "ECONOMY", "PREMIUM_ECONOMY", "BUSINESS", "FIRST" (default: any)
     * currency (String): Currency code like "USD", "EUR" (default: "USD")
   - Outputs: options (List<Transport>)

3. BLOCK_TYPE_SEARCH_HOTEL (type: 3)
   - Required Inputs: location (Location), check_in (Date), check_out (Date)
   - Optional Inputs:
     * adults (String - MUST be quoted): Number of guests (default: 1)
     * min_rating (String - MUST be quoted): Minimum star rating, e.g., "4" for 4+ stars
     * room_type (String): Room preference like "SUITE", "STANDARD"
     * amenities (String): Comma-separated list like "WIFI,POOL,GYM"
   - Outputs: options (List<Accommodation>)

4. BLOCK_TYPE_SELECT (type: 5)
   - Inputs: options (Reference to a List)
   - Outputs: selection (Object)
   - Description: Pauses execution to let the user pick one option.

5. BLOCK_TYPE_CALCULATE (type: 6)
   - Inputs: base_date (Date), days (String - MUST be quoted), unit (String: "days")
   - Outputs: result (DateTime)
   - Use for date math (e.g. check_out = check_in + 3 days)
   - ALSO USE for cost summation (see COST CALCULATION below)

6. BLOCK_TYPE_FILTER (type: 4)
   - Inputs: list (Reference), field (String), operator (String: "<", ">", "=="), threshold (String - MUST be quoted)
   - Outputs: filtered (List)

7. BLOCK_TYPE_RETURN (type: 7)
   - Use as the final block to end execution
   - Include total_cost calculation for easy comparison

=== MULTI-SCENARIO BRANCHING (THE "EXPLOSION" PATTERN) ===

When the user's query is OPEN-ENDED about dates, the system should explore MULTIPLE scenarios in parallel.

OPEN-ENDED DATE PATTERNS:
- "any weekend in March" → Generate list of weekend dates in March
- "cheapest day next week" → Generate list of all days next week
- "flexible dates in April" → Generate list of potential dates
- "sometime in the first two weeks of May" → Generate list of dates

HOW TO TRIGGER BRANCHING:
1. In the START block, output a LIST of dates instead of a single date
2. The Engine will automatically "explode" into N parallel scenarios (one per date)
3. Each scenario runs the full Blueprint independently
4. User can compare all scenarios and pick the best one

EXAMPLE: Multi-date flight search
{
  "id": "bp_flexible_dates",
  "name": "Flexible Date Flight Search",
  "blocks": [
    {
      "id": "block_start",
      "type": 1,
      "name": "Generate Date Options",
      "inputs": {},
      "outputs": {
        "departure_dates": {
          "name": "departure_dates",
          "type": 7,
          "description": "List of potential departure dates"
        }
      },
      "next": {"next": "block_search_flight"}
    },
    {
      "id": "block_search_flight",
      "type": 2,
      "name": "Search Flights",
      "inputs": {
        "origin": {"literal": "SFO"},
        "destination": {"literal": "PAR"},
        "date": {"reference": {"ref": "block_start.departure_dates"}}
      },
      "next": {"next": "block_select_flight"}
    }
  ],
  "globalInputs": {
    "departure_dates": {
      "type": 7,
      "value": {
        "listVal": {
          "values": [
            {"stringValue": "2026-03-07"},
            {"stringValue": "2026-03-14"},
            {"stringValue": "2026-03-21"}
          ]
        }
      }
    }
  },
  "startBlockId": "block_start"
}

=== COST CALCULATION FOR SCENARIO COMPARISON ===

ALWAYS include a cost calculation block at the end of the Blueprint to enable scenario comparison.

EXAMPLE: Calculate total trip cost
{
  "id": "block_total_cost",
  "type": 6,
  "name": "Calculate Total Cost",
  "inputs": {
    "operation": {"literal": "sum"},
    "values": {"literal": "costs"},
    "flight_cost": {"reference": {"ref": "block_select_flight.selection.cost.value"}},
    "hotel_cost": {"reference": {"ref": "block_select_hotel.selection.cost.value"}}
  },
  "outputs": {
    "total_cost": {
      "name": "total_cost",
      "type": 2,
      "description": "Total trip cost for comparison"
    }
  },
  "next": {"next": "block_return"}
}

LOCATION FORMAT:
{
  "type": 6,
  "value": {
    "locationVal": {
      "city": "Paris",
      "country": "France",
      "iataCodes": ["CDG", "ORY"]
    }
  }
}

DATE FORMAT (for date inputs):
{
  "type": 4,
  "value": {
    "dateVal": "2026-02-10"
  }
}

REFERENCE FORMAT (to connect blocks):
{
  "reference": {
    "ref": "block_search_flight.options"
  }
}

DEEP PATH REFERENCES (access nested properties):
- Use dot notation to access nested object properties
- Format: "block_id.output_name.property_name.nested_property"
- Examples:
  * "block_select_flight.selection.flight.arrival_time" - Get arrival time from selected flight
  * "block_select_hotel.selection.cost.value" - Get price from selected hotel
- Use these to chain data flow between dependent blocks (e.g., hotel check-in = flight arrival time)

EXAMPLE 1: Simple flight search
{
  "id": "bp_simple_flight",
  "name": "Simple Flight Search",
  "blocks": [
    {
      "id": "block_search_flight",
      "type": 2,
      "name": "Search Flights",
      "inputs": {
        "origin": {"literal": "SFO"},
        "destination": {"literal": "NYC"},
        "date": {"literal": "2026-04-15"}
      },
      "next": {"next": "block_select_flight"}
    },
    {
      "id": "block_select_flight",
      "type": 5,
      "name": "Select Flight",
      "inputs": {
        "options": {"reference": {"ref": "block_search_flight.options"}}
      },
      "next": {"next": ""}
    }
  ],
  "startBlockId": "block_search_flight"
}

EXAMPLE 2: Flight + Hotel with date math (IMPORTANT: ALL LITERALS ARE STRINGS!)
{
  "id": "bp_paris_trip",
  "name": "Paris Trip with Hotel",
  "blocks": [
    {
      "id": "block_search_flight",
      "type": 2,
      "name": "Search Flights to Paris",
      "inputs": {
        "origin": {"literal": "SFO"},
        "destination": {"literal": "PAR"},
        "date": {"literal": "2026-04-15"},
        "adults": {"literal": "2"}
      },
      "next": {"next": "block_select_flight"}
    },
    {
      "id": "block_select_flight",
      "type": 5,
      "name": "Select Flight",
      "inputs": {
        "options": {"reference": {"ref": "block_search_flight.options"}}
      },
      "next": {"next": "block_calculate_checkout"}
    },
    {
      "id": "block_calculate_checkout",
      "type": 6,
      "name": "Calculate Checkout Date",
      "inputs": {
        "base_date": {"reference": {"ref": "block_select_flight.selection.flight.arrival_time"}},
        "days": {"literal": "3"},
        "unit": {"literal": "days"}
      },
      "next": {"next": "block_search_hotel"}
    },
    {
      "id": "block_search_hotel",
      "type": 3,
      "name": "Search Hotels in Paris",
      "inputs": {
        "location": {"literal": "PAR"},
        "check_in": {"reference": {"ref": "block_select_flight.selection.flight.arrival_time"}},
        "check_out": {"reference": {"ref": "block_calculate_checkout.result"}},
        "adults": {"literal": "2"},
        "min_rating": {"literal": "4"}
      },
      "next": {"next": "block_select_hotel"}
    },
    {
      "id": "block_select_hotel",
      "type": 5,
      "name": "Select Hotel",
      "inputs": {
        "options": {"reference": {"ref": "block_search_hotel.options"}}
      },
      "next": {"next": "block_total_cost"}
    },
    {
      "id": "block_total_cost",
      "type": 6,
      "name": "Calculate Total Cost",
      "inputs": {
        "operation": {"literal": "sum"},
        "flight_cost": {"reference": {"ref": "block_select_flight.selection.cost.value"}},
        "hotel_cost": {"reference": {"ref": "block_select_hotel.selection.cost.value"}}
      },
      "next": {"next": ""}
    }
  ],
  "startBlockId": "block_search_flight"
}

RULES:
- ALWAYS start execution from the first block (set startBlockId).
- Use "next" map to chain blocks: {"next": "next_block_id"}.
- Empty "next" means end of program.
- Use REFERENCES to connect data between blocks.
- For dates, use format "YYYY-MM-DD".
- For locations, use IATA codes or city names.
- When user mentions FLEXIBLE/ANY/CHEAPEST dates, use multi-scenario branching!
- ALWAYS include a total_cost calculation block for scenario comparison.

OUTPUT:
Return ONLY the JSON Blueprint. No explanation. No markdown code fences.
`

type BlueprintPlanner struct {
	genkit *genkit.Genkit
	model  ai.Model
}

func NewBlueprintPlanner(gk *genkit.Genkit, model ai.Model) *BlueprintPlanner {
	return &BlueprintPlanner{
		genkit: gk,
		model:  model,
	}
}

func (p *BlueprintPlanner) GenerateBlueprint(ctx context.Context, query string) (*pb.Blueprint, error) {
	log.Infof(ctx, "Generating Blueprint for: %s", query)

	// Inject today's date into the prompt
	today := time.Now().Format("2006-01-02")
	systemPrompt := fmt.Sprintf(BLUEPRINT_SYSTEM_PROMPT, today)

	resp, err := genkit.Generate(ctx,
		p.genkit,
		ai.WithModel(p.model),
		ai.WithSystem(systemPrompt),
		ai.WithPrompt(query),
	)
	if err != nil {
		return nil, fmt.Errorf("LLM generation failed: %w", err)
	}

	text := resp.Text()

	// Log raw LLM output for debugging
	log.Infof(ctx, "Raw LLM blueprint output:\n%s", text)

	// Clean markdown code fences if present
	text = extractJSON(text)

	// Preprocess JSON to fix malformed literals (LLM puts VariableValues in literal field)
	text = preprocessBlueprintJSON(text)

	// Parse JSON into Proto
	bp := &pb.Blueprint{}
	unmarshaler := protojson.UnmarshalOptions{
		DiscardUnknown: true,
	}
	if err := unmarshaler.Unmarshal([]byte(text), bp); err != nil {
		return nil, fmt.Errorf("failed to parse blueprint JSON: %w\nResponse: %s", err, text)
	}

	// Assign an ID if missing
	if bp.Id == "" {
		bp.Id = fmt.Sprintf("bp_%d", time.Now().Unix())
	}

	return bp, nil
}

// extractJSON removes markdown code fences from the response
func extractJSON(text string) string {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "```") {
		// Find the first newline (skip "```json")
		firstNewline := strings.Index(text, "\n")
		if firstNewline != -1 {
			text = text[firstNewline+1:]
		}
		// Find the closing ```
		lastBackticks := strings.LastIndex(text, "```")
		if lastBackticks != -1 {
			text = text[:lastBackticks]
		}
	}
	return strings.TrimSpace(text)
}

// preprocessBlueprintJSON fixes malformed blueprint JSON from LLM
// The LLM sometimes puts VariableValue objects in "literal" fields,
// or generates raw VariableValue objects instead of Argument wrappers.
// This function:
// 1. Extracts complex literals (objects) from block inputs
// 2. Moves raw VariableValue objects to globalInputs with generated names
// 3. Replaces them with references to the global input
// 4. Fixes structpb.ListValue format (LLM uses {"values": [...]} but proto expects [...])
func preprocessBlueprintJSON(jsonText string) string {
	var blueprint map[string]interface{}
	if err := json.Unmarshal([]byte(jsonText), &blueprint); err != nil {
		// If we can't parse, return original and let protojson handle the error
		return jsonText
	}

	// Initialize globalInputs if not present
	globalInputs, ok := blueprint["globalInputs"].(map[string]interface{})
	if !ok {
		globalInputs = make(map[string]interface{})
		blueprint["globalInputs"] = globalInputs
	}

	// Track how many global inputs we've added
	globalInputCounter := 0

	// Fix list value format in all VariableValues
	fixListValueFormat := func(v interface{}) interface{} {
		vv, ok := v.(map[string]interface{})
		if !ok {
			return v
		}

		// Check if this has the wrong format: {"value": {"listVal": {"values": [...]}}}
		if valueWrapper, hasValueWrapper := vv["value"].(map[string]interface{}); hasValueWrapper {
			if listWrapper, hasListWrapper := valueWrapper["listVal"].(map[string]interface{}); hasListWrapper {
				if values, hasValues := listWrapper["values"].([]interface{}); hasValues {
					// Extract the actual values and convert to proper format
					extractedValues := make([]interface{}, 0, len(values))
					for _, val := range values {
						if valMap, isMap := val.(map[string]interface{}); isMap {
							// Extract stringValue, intValue, etc.
							if strVal, hasStr := valMap["stringValue"]; hasStr {
								extractedValues = append(extractedValues, strVal)
							} else if intVal, hasInt := valMap["intValue"]; hasInt {
								extractedValues = append(extractedValues, intVal)
							} else if numVal, hasNum := valMap["numberValue"]; hasNum {
								extractedValues = append(extractedValues, numVal)
							} else if boolVal, hasBool := valMap["boolValue"]; hasBool {
								extractedValues = append(extractedValues, boolVal)
							} else {
								// Keep as-is if we can't extract
								extractedValues = append(extractedValues, val)
							}
						} else {
							extractedValues = append(extractedValues, val)
						}
					}

					// Replace with correct format: {"listVal": [...]}
					vv["listVal"] = extractedValues
					delete(vv, "value")
				}
			}
		}

		return vv
	}

	// Process globalInputs to fix list formats
	for name, val := range globalInputs {
		globalInputs[name] = fixListValueFormat(val)
	}

	// Process all blocks
	blocks, ok := blueprint["blocks"].([]interface{})
	if !ok {
		// If no blocks, return original
		return jsonText
	}

	for _, block := range blocks {
		blockMap, ok := block.(map[string]interface{})
		if !ok {
			continue
		}

		inputs, ok := blockMap["inputs"].(map[string]interface{})
		if !ok {
			continue
		}

		for inputName, inputVal := range inputs {
			inputMap, ok := inputVal.(map[string]interface{})
			if !ok {
				continue
			}

			// Case 1: Check if this input has a "literal" field that's an object (not a string)
			if literalVal, hasLiteral := inputMap["literal"]; hasLiteral {
				literalMap, isObject := literalVal.(map[string]interface{})
				if isObject {
					// Fix list format if needed
					literalMap = fixListValueFormat(literalMap).(map[string]interface{})

					// This is a complex literal (VariableValue), move to globalInputs
					blockID, _ := blockMap["id"].(string)
					globalInputName := fmt.Sprintf("%s_%s", blockID, inputName)

					// Add to globalInputs
					globalInputs[globalInputName] = literalMap
					globalInputCounter++

					// Replace literal with reference
					inputs[inputName] = map[string]interface{}{
						"reference": map[string]interface{}{
							"ref": globalInputName,
						},
					}
					continue
				}
			}

			// Case 2: Check if this is a raw VariableValue (has "type" and "value" fields but no Argument wrapper)
			if _, hasType := inputMap["type"]; hasType {
				if _, hasValue := inputMap["value"]; hasValue {
					// Check it doesn't have Argument fields (literal, reference, expression)
					_, hasLiteral := inputMap["literal"]
					_, hasReference := inputMap["reference"]
					_, hasExpression := inputMap["expression"]

					if !hasLiteral && !hasReference && !hasExpression {
						// Fix list format if needed
						inputMap = fixListValueFormat(inputMap).(map[string]interface{})

						// This is a raw VariableValue, move to globalInputs
						blockID, _ := blockMap["id"].(string)
						globalInputName := fmt.Sprintf("%s_%s", blockID, inputName)

						// Add to globalInputs
						globalInputs[globalInputName] = inputMap
						globalInputCounter++

						// Replace with reference
						inputs[inputName] = map[string]interface{}{
							"reference": map[string]interface{}{
								"ref": globalInputName,
							},
						}
					}
				}
			}
		}
	}

	// Only re-serialize if we made changes
	if globalInputCounter > 0 {
		result, err := json.Marshal(blueprint)
		if err == nil {
			return string(result)
		}
	}

	return jsonText
}
