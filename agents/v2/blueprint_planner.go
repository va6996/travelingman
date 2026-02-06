package v2

import (
	"context"
	"fmt"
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

AVAILABLE BLOCKS:
1. SEARCH_FLIGHT
   - Inputs: origin (Location), destination (Location), date (Date)
   - Outputs: options (List<Flight>)
2. SEARCH_HOTEL
   - Inputs: location (Location), check_in (Date), check_out (Date)
   - Outputs: options (List<Accommodation>)
3. SELECT
   - Inputs: options (List)
   - Outputs: selection (Object)
   - Description: Pauses execution to let the user pick one option.
4. CALCULATE
   - Inputs: expression
   - Outputs: result
   - Use for date math (e.g. check_out = check_in + 3 days)

RULES:
- Start with a BLOCK_TYPE_START.
- If the user says "Fly to Paris then Hotel", you must:
  1. Create SEARCH_FLIGHT block.
  2. Create SELECT block (to pick a flight).
  3. Create SEARCH_HOTEL block.
  4. CRITICAL: The hotel's "check_in" input must be a REFERENCE to the flight's "arrival_time".
     Ref: "block_select_flight.selection.arrival_time"
- Use variable references for dependencies.

OUTPUT FORMAT:
Return a valid JSON object matching the Blueprint proto message.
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

	resp, err := genkit.Generate(ctx,
		p.genkit,
		ai.WithModel(p.model),
		ai.WithSystem(BLUEPRINT_SYSTEM_PROMPT),
		ai.WithPrompt(query),
	)
	if err != nil {
		return nil, fmt.Errorf("LLM generation failed: %w", err)
	}

	text := resp.Text()
	// Clean markdown if present
	// (Reuse extractJson logic from v1 if needed, for now assuming clean or simple strip)

	// Parse JSON into Proto
	bp := &pb.Blueprint{}
	// Using protojson for proper mapping
	if err := protojson.Unmarshal([]byte(text), bp); err != nil {
		return nil, fmt.Errorf("failed to parse blueprint JSON: %w\nResponse: %s", err, text)
	}

	// Assign an ID if missing
	if bp.Id == "" {
		bp.Id = fmt.Sprintf("bp_%d", time.Now().Unix())
	}

	return bp, nil
}
