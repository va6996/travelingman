package v2

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/va6996/travelingman/core/v2/compiler"
	"github.com/va6996/travelingman/core/v2/compiler/executors"
	"github.com/va6996/travelingman/log"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"github.com/va6996/travelingman/plugins/amadeus"
	"github.com/va6996/travelingman/plugins/nager"
	"github.com/va6996/travelingman/tools"
)

type IntentAgent struct {
	generator       *IntentGenerator
	parser          *IntentParser
	resolver        *IntentResolver
	compiler        *compiler.IntentCompiler
	engine          *compiler.Engine
	layoverDetector *compiler.LayoverDetector
}

func NewIntentAgent(
	gk *genkit.Genkit,
	model ai.Model,
	amadeusClient *amadeus.Client,
	nagerClient *nager.Client,
	toolRegistry *tools.Registry,
) *IntentAgent {
	return newIntentAgentWithGenerator(gk, model, amadeusClient, nagerClient, toolRegistry)
}

func newIntentAgentWithGenerator(
	gk *genkit.Genkit,
	model ai.Model,
	amadeusClient *amadeus.Client,
	nagerClient *nager.Client,
	toolRegistry *tools.Registry,
) *IntentAgent {
	engine := compiler.NewEngine()
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_START, &executors.StartExecutor{})
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, &executors.AmadeusFlightExecutor{Client: amadeusClient})
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_SEARCH_HOTEL, &executors.AmadeusHotelExecutor{Client: amadeusClient})
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_SELECT, &executors.SelectExecutor{})
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_CALCULATE, &executors.CalculateExecutor{})
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_FILTER, &executors.FilterExecutor{})
	engine.RegisterExecutor(pb_v2.BlockType_BLOCK_TYPE_RETURN, &executors.ReturnExecutor{})

	var locationTool *amadeus.LocationTool
	if amadeusClient != nil {
		locationTool = &amadeus.LocationTool{Client: amadeusClient}
	}

	return &IntentAgent{
		generator:       NewIntentGenerator(gk, model, toolRegistry),
		parser:          NewIntentParser(),
		resolver:        NewIntentResolver(locationTool, nagerClient),
		compiler:        compiler.NewIntentCompiler(),
		engine:          engine,
		layoverDetector: compiler.NewLayoverDetector(),
	}
}

func (a *IntentAgent) GenerateIntent(ctx context.Context, query string) (*pb_v2.Intent, error) {
	result, err := a.GenerateWithClarification(ctx, query)
	if err != nil {
		return nil, err
	}
	if result.ClarificationNeeded != nil {
		return nil, fmt.Errorf("clarification needed: %s", result.ClarificationNeeded.Message)
	}
	return result.Intent, nil
}

func (a *IntentAgent) GenerateWithClarification(ctx context.Context, query string) (*GenerateResult, error) {
	log.Infof(ctx, "IntentAgent: Generating intent for: %s", query)

	locale := DetectLocale(ctx)

	result, err := a.generator.GenerateWithClarification(ctx, query, locale, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to generate intent: %w", err)
	}

	if result.ClarificationNeeded != nil {
		return result, nil
	}

	intent := result.Intent

	if err := a.resolver.ResolveIntent(ctx, intent); err != nil {
		log.Warnf(ctx, "Intent resolution had issues: %v", err)
	}

	if err := a.parser.Parse(intent); err != nil {
		return nil, fmt.Errorf("failed to parse intent: %w", err)
	}

	return &GenerateResult{Intent: intent}, nil
}

func (a *IntentAgent) ResolveIntentExplicitly(ctx context.Context, intent *pb_v2.Intent) error {
	return a.resolver.ResolveIntent(ctx, intent)
}

func (a *IntentAgent) ClearLocationCache() {
	if a.resolver != nil {
		a.resolver.ClearCache()
	}
}

func (a *IntentAgent) PreviewPlan(ctx context.Context, intent *pb_v2.Intent) (*pb_v2.Blueprint, error) {
	log.Infof(ctx, "IntentAgent: Previewing plan for intent: %s", intent.Name)

	blueprint, err := a.compiler.Compile(intent)
	if err != nil {
		return nil, fmt.Errorf("failed to compile intent: %w", err)
	}

	return blueprint, nil
}

func (a *IntentAgent) ExecuteIntent(ctx context.Context, intent *pb_v2.Intent) (*pb_v2.ExecutionContext, *pb_v2.Blueprint, error) {
	log.Infof(ctx, "IntentAgent: Executing intent: %s", intent.Name)

	blueprint, err := a.compiler.Compile(intent)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to compile intent: %w", err)
	}

	execCtx, err := a.engine.ExecuteWithScenarios(ctx, blueprint, nil)
	if err != nil {
		return nil, blueprint, fmt.Errorf("execution failed: %w", err)
	}

	return execCtx, blueprint, nil
}

func (a *IntentAgent) PlanNewTrip(ctx context.Context, query string) (*pb_v2.ExecutionContext, *pb_v2.Blueprint, error) {
	log.Infof(ctx, "IntentAgent: Planning new trip for: %s", query)

	trimmed := strings.TrimSpace(query)
	if strings.HasPrefix(trimmed, "{") && strings.Contains(query, "\"blocks\"") && strings.Contains(query, "\"startBlockId\"") {
		log.Infof(ctx, "IntentAgent: Detected manual blueprint JSON, skipping LLM")
		return a.ExecuteBlueprintJSON(ctx, query)
	}

	intent, err := a.GenerateIntent(ctx, query)
	if err != nil {
		return nil, nil, err
	}

	return a.ExecuteIntent(ctx, intent)
}

func (a *IntentAgent) ExecuteBlueprintJSON(ctx context.Context, blueprintJson string) (*pb_v2.ExecutionContext, *pb_v2.Blueprint, error) {
	log.Infof(ctx, "IntentAgent: Executing blueprint JSON directly")

	var genBlueprint struct {
		Id          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Blocks      []struct {
			Id     string `json:"id"`
			Type   int    `json:"type"`
			Name   string `json:"name"`
			Inputs map[string]struct {
				Literal   *string `json:"literal,omitempty"`
				Reference *string `json:"reference,omitempty"`
				DateRange *struct {
					Type      string `json:"type"`
					RangeType string `json:"rangeType"`
					StartDate string `json:"startDate"`
					EndDate   string `json:"endDate"`
					Reference string `json:"reference"`
				} `json:"dateRange,omitempty"`
			} `json:"inputs"`
			Outputs map[string]struct {
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"outputs"`
			NextBlockId string `json:"nextBlockId"`
		} `json:"blocks"`
		StartBlockId string `json:"startBlockId"`
	}

	if err := json.Unmarshal([]byte(blueprintJson), &genBlueprint); err != nil {
		return nil, nil, fmt.Errorf("failed to parse blueprint JSON: %w", err)
	}

	blueprint := &pb_v2.Blueprint{
		Id:           genBlueprint.Id,
		Name:         genBlueprint.Name,
		Description:  genBlueprint.Description,
		StartBlockId: genBlueprint.StartBlockId,
	}

	for _, b := range genBlueprint.Blocks {
		block := &pb_v2.Block{
			Id:      b.Id,
			Type:    pb_v2.BlockType(b.Type),
			Name:    b.Name,
			Inputs:  make(map[string]*pb_v2.Argument),
			Outputs: make(map[string]*pb_v2.VariableDefinition),
			Next:    make(map[string]string),
		}

		for inputName, input := range b.Inputs {
			arg := &pb_v2.Argument{}
			if input.Literal != nil {
				arg.Value = &pb_v2.Argument_Literal{Literal: *input.Literal}
			} else if input.Reference != nil {
				arg.Value = &pb_v2.Argument_Reference{Reference: &pb_v2.Reference{Ref: *input.Reference}}
			} else if input.DateRange != nil {
				dateRangeStr := fmt.Sprintf("date_range:%s:%s:%s", input.DateRange.RangeType, input.DateRange.StartDate, input.DateRange.EndDate)
				if input.DateRange.Type == "reference" {
					dateRangeStr = fmt.Sprintf("reference:%s", input.DateRange.Reference)
				}
				arg.Value = &pb_v2.Argument_Literal{Literal: dateRangeStr}
			}
			block.Inputs[inputName] = arg
		}

		for outName, out := range b.Outputs {
			block.Outputs[outName] = &pb_v2.VariableDefinition{
				Name: out.Name,
				Type: pb_v2.VariableType_VAR_TYPE_UNSPECIFIED,
			}
		}

		if b.NextBlockId != "" {
			block.Next["next"] = b.NextBlockId
		}

		blueprint.Blocks = append(blueprint.Blocks, block)
	}

	execCtx, err := a.engine.ExecuteWithScenarios(ctx, blueprint, nil)
	if err != nil {
		return nil, blueprint, fmt.Errorf("execution failed: %w", err)
	}

	return execCtx, blueprint, nil
}

func (a *IntentAgent) ResumeTrip(ctx context.Context, blueprint *pb_v2.Blueprint, previousContext *pb_v2.ExecutionContext, input map[string]*pb_v2.VariableValue) (*pb_v2.ExecutionContext, error) {
	log.Infof(ctx, "IntentAgent: Resuming trip %s", blueprint.Id)

	inputs := make(map[string]*pb_v2.VariableValue)
	for k, v := range previousContext.Variables {
		inputs[k] = v
	}
	for k, v := range input {
		inputs[k] = v
	}

	return a.engine.Resume(ctx, blueprint, previousContext, inputs)
}

func (a *IntentAgent) UpdateIntent(ctx context.Context, intent *pb_v2.Intent, update *pb_v2.IntentUpdate) (*pb_v2.Intent, error) {
	log.Infof(ctx, "IntentAgent: Updating intent: %s", intent.Name)

	switch u := update.Update.(type) {
	case *pb_v2.IntentUpdate_NewPreferences:
		intent.Preferences = u.NewPreferences

	case *pb_v2.IntentUpdate_SegmentUpdate:
		if u.SegmentUpdate != nil {
			intent.Segments[u.SegmentUpdate.SegmentName] = u.SegmentUpdate.NewSegment
		}

	case *pb_v2.IntentUpdate_NewSegment:
		segName := fmt.Sprintf("segment_%d", len(intent.Segments)+1)
		intent.Segments[segName] = u.NewSegment

	case *pb_v2.IntentUpdate_RemoveSegment:
		delete(intent.Segments, u.RemoveSegment)

	case *pb_v2.IntentUpdate_NaturalLanguage:
		return a.applyNaturalLanguageUpdate(ctx, intent, u.NaturalLanguage)
	}

	if err := a.parser.Parse(intent); err != nil {
		return nil, fmt.Errorf("updated intent is invalid: %w", err)
	}

	return intent, nil
}

func (a *IntentAgent) applyNaturalLanguageUpdate(ctx context.Context, intent *pb_v2.Intent, nlUpdate string) (*pb_v2.Intent, error) {
	log.Infof(ctx, "IntentAgent: Applying natural language update: %s", nlUpdate)

	updatePrompt := fmt.Sprintf(`Given the current intent:
%s

Apply this user update: "%s"

Return the updated intent JSON with only the fields that need to change.
Do not include unchanged fields.`, intent.String(), nlUpdate)

	locale := DetectLocale(ctx)
	updatedIntent, err := a.generator.Generate(ctx, updatePrompt, locale)
	if err != nil {
		return nil, fmt.Errorf("failed to parse natural language update: %w", err)
	}

	if updatedIntent.Preferences != nil {
		if updatedIntent.Preferences.Budget > 0 {
			intent.Preferences.Budget = updatedIntent.Preferences.Budget
		}
		if updatedIntent.Preferences.Travelers > 0 {
			intent.Preferences.Travelers = updatedIntent.Preferences.Travelers
		}
		if updatedIntent.Preferences.Filters != nil {
			if intent.Preferences.Filters == nil {
				intent.Preferences.Filters = &pb_v2.Filters{}
			}
			if updatedIntent.Preferences.Filters.Flight != nil {
				if intent.Preferences.Filters.Flight == nil {
					intent.Preferences.Filters.Flight = &pb_v2.FlightFilters{}
				}
				if updatedIntent.Preferences.Filters.Flight.DepartureTime != "" {
					intent.Preferences.Filters.Flight.DepartureTime = updatedIntent.Preferences.Filters.Flight.DepartureTime
				}
			}
			if updatedIntent.Preferences.Filters.Hotel != nil {
				if intent.Preferences.Filters.Hotel == nil {
					intent.Preferences.Filters.Hotel = &pb_v2.HotelFilters{}
				}
				if updatedIntent.Preferences.Filters.Hotel.MinRating > 0 {
					intent.Preferences.Filters.Hotel.MinRating = updatedIntent.Preferences.Filters.Hotel.MinRating
				}
			}
		}
	}

	for name, seg := range updatedIntent.Segments {
		intent.Segments[name] = seg
	}

	return intent, nil
}

func (a *IntentAgent) CheckLayovers(ctx context.Context, transport *pb.Transport) ([]*compiler.DetectedLayover, bool) {
	layovers := a.layoverDetector.DetectLayovers(transport)
	shouldPause := a.layoverDetector.ShouldPauseForLayover(layovers)
	return layovers, shouldPause
}
