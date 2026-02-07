package v2

import (
	"context"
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

IMPORTANT: ALL LITERAL VALUES MUST BE STRINGS - even numbers! For example:
  - "adults": {"literal": "2"} NOT {"literal": 2}
  - "days": {"literal": "3"} NOT {"literal": 3}
  - "min_rating": {"literal": "4"} NOT {"literal": 4}
  - "currency": {"literal": "USD"} - correct as string

AVAILABLE BLOCKS:
1. BLOCK_TYPE_SEARCH_FLIGHT (type: 2)
   - Required Inputs: origin (Location), destination (Location), date (Date string "YYYY-MM-DD")
   - Optional Inputs: 
     * adults (String - MUST be quoted): Number of travelers (default: 1)
     * class (String): Travel class - "ECONOMY", "PREMIUM_ECONOMY", "BUSINESS", "FIRST" (default: any)
     * currency (String): Currency code like "USD", "EUR" (default: "USD")
   - Outputs: options (List<Transport>)

2. BLOCK_TYPE_SEARCH_HOTEL (type: 3)
   - Required Inputs: location (Location), check_in (Date), check_out (Date)
   - Optional Inputs:
     * adults (String - MUST be quoted): Number of guests (default: 1)
     * min_rating (String - MUST be quoted): Minimum star rating, e.g., "4" for 4+ stars
     * room_type (String): Room preference like "SUITE", "STANDARD"
     * amenities (String): Comma-separated list like "WIFI,POOL,GYM"
   - Outputs: options (List<Accommodation>)

3. BLOCK_TYPE_SELECT (type: 5)
   - Inputs: options (Reference to a List)
   - Outputs: selection (Object)
   - Description: Pauses execution to let the user pick one option.

4. BLOCK_TYPE_CALCULATE (type: 6)
   - Inputs: base_date (Date), days (String - MUST be quoted), unit (String: "days")
   - Outputs: result (DateTime)
   - Use for date math (e.g. check_out = check_in + 3 days)

5. BLOCK_TYPE_FILTER (type: 4)
   - Inputs: list (Reference), field (String), operator (String: "<", ">", "=="), threshold (String - MUST be quoted)
   - Outputs: filtered (List)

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

	// Clean markdown code fences if present
	text = extractJSON(text)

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
