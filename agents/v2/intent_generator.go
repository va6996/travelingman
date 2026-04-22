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
	"github.com/va6996/travelingman/tools"
	"google.golang.org/protobuf/encoding/protojson"
)

// IntentGenerator generates declarative intents from natural language queries
type IntentGenerator struct {
	gk       *genkit.Genkit
	model    ai.Model
	registry *tools.Registry // Tool registry for location/date resolution
}

// NewIntentGenerator creates a new intent generator
func NewIntentGenerator(gk *genkit.Genkit, model ai.Model, registry *tools.Registry) *IntentGenerator {
	return &IntentGenerator{
		gk:       gk,
		model:    model,
		registry: registry,
	}
}

// GenerateResult holds either an intent or a clarification request
type GenerateResult struct {
	Intent              *pb.Intent
	ClarificationNeeded *pb.ClarificationNeeded
}

// Generate creates a declarative intent from a natural language query
func (g *IntentGenerator) Generate(ctx context.Context, query string, locale *pb.Locale) (*pb.Intent, error) {
	result, err := g.GenerateWithClarification(ctx, query, locale, nil)
	if err != nil {
		return nil, err
	}
	if result.ClarificationNeeded != nil {
		return nil, fmt.Errorf("clarification needed: %s", result.ClarificationNeeded.Message)
	}
	return result.Intent, nil
}

// GenerateWithClarification creates an intent or requests clarification for missing info
func (g *IntentGenerator) GenerateWithClarification(
	ctx context.Context,
	query string,
	locale *pb.Locale,
	previousContext *pb.ClarificationNeeded,
) (*GenerateResult, error) {
	log.Infof(ctx, "Generating intent for query: %s", query)

	// Build system prompt
	systemPrompt := buildIntentSystemPrompt(locale)

	// Build prompt with context if this is a follow-up
	fullPrompt := query
	if previousContext != nil {
		fullPrompt = buildFollowUpPrompt(query, previousContext)
	}

	// Generate intent using LLM WITH TOOLS
	var resp *ai.ModelResponse
	var err error

	if g.registry != nil {
		// Use tool-augmented generation
		resp, err = genkit.Generate(ctx, g.gk,
			ai.WithModel(g.model),
			ai.WithSystem(systemPrompt),
			ai.WithPrompt(fullPrompt),
			ai.WithTools(g.registry.GetToolRefs()...), // Add all tools
		)
	} else {
		// Fallback to simple generation
		resp, err = genkit.Generate(ctx, g.gk,
			ai.WithModel(g.model),
			ai.WithSystem(systemPrompt),
			ai.WithPrompt(fullPrompt),
		)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to generate intent: %w", err)
	}

	text := resp.Text()
	log.Debugf(ctx, "Raw LLM intent output:\n%s", text)

	// Check if response is conversational (not JSON)
	if isConversationalResponse(text) {
		log.Infof(ctx, "LLM returned conversational response, extracting clarification needs")
		clarification := extractClarificationFromText(text)
		log.Infof(ctx, "Extracted %d questions from response", len(clarification.Questions))
		return &GenerateResult{
			ClarificationNeeded: clarification,
		}, nil
	}

	// Clean and parse JSON
	text = extractJSON(text)

	// Parse into intent
	intent := &pb.Intent{}
	if err := protojson.Unmarshal([]byte(text), intent); err != nil {
		// If JSON parsing fails, it might be a clarification request
		log.Warnf(ctx, "Failed to parse intent JSON, treating as clarification: %v", err)
		clarification := extractClarificationFromText(text)
		return &GenerateResult{
			ClarificationNeeded: clarification,
		}, nil
	}

	// Set defaults
	if intent.Version == "" {
		intent.Version = "2.0"
	}
	if intent.Name == "" {
		intent.Name = generateTripName(query)
	}

	// Apply locale if not specified
	if intent.Locale == nil && locale != nil {
		intent.Locale = locale
	}

	// Set defaults for preferences
	if intent.Preferences == nil {
		intent.Preferences = &pb.Preferences{}
	}
	if intent.Preferences.Travelers == 0 {
		intent.Preferences.Travelers = 1
	}

	log.Infof(ctx, "Successfully generated intent with %d segments", len(intent.Segments))
	return &GenerateResult{Intent: intent}, nil
}

// isConversationalResponse checks if the response is conversational text instead of JSON
func isConversationalResponse(text string) bool {
	text = strings.TrimSpace(text)

	// If it contains JSON within markdown code blocks, it's not conversational
	// Extract JSON first and check if it's valid
	jsonText := extractJSON(text)
	if strings.HasPrefix(jsonText, "{") || strings.HasPrefix(jsonText, "[") {
		return false
	}

	// If it starts with common conversational phrases, it's not JSON
	conversationalPrefixes := []string{
		"I'd be happy",
		"I can help",
		"I'd love to",
		"Sure",
		"Great",
		"Hello",
		"Hi",
		"To help you",
		"I need",
		"Could you",
		"Please",
	}

	lowerText := strings.ToLower(text)
	for _, prefix := range conversationalPrefixes {
		if strings.HasPrefix(lowerText, strings.ToLower(prefix)) {
			return true
		}
	}

	// If it doesn't start with { or [, it's likely not JSON
	if !strings.HasPrefix(text, "{") && !strings.HasPrefix(text, "[") {
		return true
	}

	return false
}

// extractClarificationFromText returns a simple message asking user to add more details
func extractClarificationFromText(text string) *pb.ClarificationNeeded {
	return &pb.ClarificationNeeded{
		Message: "Please add more details to your query (origin, destination, dates) and try again.",
		Questions: []*pb.ClarificationQuestion{
			{
				FieldName:    "enhanced_query",
				QuestionText: "Enter a more detailed query with origin, destination, and dates",
				FieldType:    "text",
				Required:     true,
			},
		},
		PartialData: make(map[string]string),
	}
}

// buildFollowUpPrompt creates a prompt that includes previous context
func buildFollowUpPrompt(query string, previousContext *pb.ClarificationNeeded) string {
	var b strings.Builder
	b.WriteString("Previous context:\n")
	b.WriteString(previousContext.Message)
	b.WriteString("\n\nPreviously provided information:\n")
	for k, v := range previousContext.PartialData {
		b.WriteString(fmt.Sprintf("- %s: %s\n", k, v))
	}
	b.WriteString("\nUser's follow-up response:\n")
	b.WriteString(query)
	b.WriteString("\n\nPlease generate a complete travel intent JSON based on all the information provided.")
	return b.String()
}

// buildIntentSystemPrompt creates the system prompt for intent generation
func buildIntentSystemPrompt(locale *pb.Locale) string {
	currency := "USD"
	timezone := "America/New_York"
	countryCode := "US" // Track country code for Nager API

	if locale != nil {
		if locale.Currency != "" {
			currency = locale.Currency
		}
		if locale.Timezone != "" {
			timezone = locale.Timezone
		}
		if locale.Country != "" {
			countryCode = locale.Country
		}
	}

	return fmt.Sprintf(`You are a travel planning assistant. Your job is to convert natural language queries into structured travel intents.

TODAY'S DATE: %s
USER LOCALE:
- Country: %s
- Currency: %s
- Timezone: %s

DATE CONSTRAINTS:
- Flight search APIs only support dates within the next ~330 days (about 11 months)
- You MUST use tools to resolve relative dates to concrete YYYY-MM-DD format

LOCATION RESOLUTION (REQUIRED - USE TOOLS):
You MUST use the 'amadeus_location_tool' to resolve ALL location queries:
- Call amadeus_location_tool with the full city/location name
- The tool returns Location objects with iata_codes
- Use the FIRST iata_code from the results in your intent
- If user says "HOME", treat it as their locale country and use a major airport
- Examples that REQUIRE tool calls:
  * "Orlando" → use amadeus_location_tool("Orlando") → returns MCO, SFB, etc. → use "MCO"
  * "San Francisco" → use amadeus_location_tool("San Francisco") → returns "SFO"
  * "Paris" → use amadeus_location_tool("Paris") → returns "CDG", "ORY" → use "CDG"

DATE RESOLUTION (REQUIRED - USE TOOLS FOR RELATIVE DATES):
You MUST use tools to resolve relative dates:
- For "next weekend": calculate from TODAY'S DATE
- For "next long weekend": use 'nager_long_weekends' tool with country_code="%s"
- For "next holiday": use 'nager_public_holidays' tool with country_code="%s"
- Always return concrete YYYY-MM-DD dates

AVAILABLE TOOLS:
1. amadeus_location_tool(keyword: string) → Returns list of Location objects with iata_codes
2. nager_long_weekends(country_code: string, year: int) → Returns list of long weekends
3. nager_public_holidays(country_code: string, year: int) → Returns list of public holidays

OUTPUT FORMAT:
Respond with a JSON object matching this structure:

{
  "version": "2.0",
  "name": "Trip Name",
  "description": "Brief description",
  "locale": {
    "country": "%s",
    "currency": "%s",
    "timezone": "%s"
  },
  "preferences": {
    "budget": 800,
    "travelers": 2,
    "filters": {
      "flight": {
        "max_layovers": 1,
        "departure_time": "morning"
      },
      "hotel": {
        "min_rating": 3
      }
    }
  },
  "segments": {
    "segment_name": {
      "type": "SEGMENT_TYPE_FLIGHT",
      "flight": {
        "from": "MCO",
        "to": "SFO",
        "from_query": "Orlando",
        "to_query": "San Francisco",
        "date": "2026-03-15"
      }
    }
  }
}

SEGMENT TYPES:
1. "SEGMENT_TYPE_FLIGHT" - Flight search
   Required fields inside "flight" object: from, to, date
   Also include: from_query, to_query (original user queries)

2. "SEGMENT_TYPE_HOTEL" - Hotel search
   Required fields inside "hotel" object: location, check_in_date OR check_in_ref, nights
   Also include: location_query (original user query)
   For check_in_ref, use format: {"segment": "segment_name", "field": "end_time"}
   Example: "check_in_ref": {"segment": "outbound_flight", "field": "end_time"}

IMPORTANT RULES:
- ALWAYS use amadeus_location_tool for every location
- Include the original query in *_query fields for debugging
- Use concrete dates, never relative dates like "next weekend"
- Use semantic segment names (e.g., "outbound_flight", "london_hotel")

MISSING INFORMATION - BE MINIMAL:
If you don't have enough information to create a complete intent, ask for ONLY the absolute minimum required:
1. If missing origin → Ask ONLY "Where are you flying from?"
2. If missing destination → Ask ONLY "Where would you like to go?"
3. If missing dates → Ask ONLY "When do you want to travel?"

DO NOT ask for optional info like budget, travelers, preferences in the first round.
Get the core trip details (origin, destination, dates) first, then proceed.
MAX 2 questions per clarification request.

Example good response: "I'd be happy to help! Where are you flying from?"
Example bad response: Asking 5+ questions about origin, dates, budget, travelers, hotel preferences all at once.
`,
		time.Now().Format("2006-01-02"),
		countryCode,
		currency,
		timezone,
		countryCode,
		countryCode,
		countryCode,
		currency,
		timezone,
	)
}

// generateTripName creates a default trip name from query
func generateTripName(query string) string {
	// Clean up query
	name := strings.TrimSpace(query)

	// Limit length
	if len(name) > 50 {
		name = name[:50] + "..."
	}

	// Capitalize first letter
	if len(name) > 0 {
		name = strings.ToUpper(name[:1]) + name[1:]
	}

	return name
}

// DetectLocale attempts to detect locale from context
func DetectLocale(ctx context.Context) *pb.Locale {
	// TODO: Implement actual locale detection
	// - Check user profile
	// - Check IP geolocation
	// - Check Accept-Language header
	// - Use defaults as fallback

	return &pb.Locale{
		Country:  "US",
		Currency: "USD",
		Timezone: "America/New_York",
		Language: "en-US",
	}
}
