package compiler

import (
	"fmt"
	"strconv"
	"time"

	pb_v2 "github.com/va6996/travelingman/pb/v2"
)

type IntentCompiler struct{}

func NewIntentCompiler() *IntentCompiler {
	return &IntentCompiler{}
}

func (c *IntentCompiler) Compile(intent *pb_v2.Intent) (*pb_v2.Blueprint, error) {
	blueprint := &pb_v2.Blueprint{
		Id:   generateBlueprintId(),
		Name: intent.Name,
	}

	blocks := []*pb_v2.Block{}
	globalInputs := make(map[string]*pb_v2.VariableValue)

	startBlock := c.createStartBlock(intent)
	blocks = append(blocks, startBlock)
	lastBlockId := startBlock.Id

	orderedSegments, err := c.orderSegmentsByDependency(intent.Segments)
	if err != nil {
		return nil, fmt.Errorf("failed to order segments: %w", err)
	}

	for _, segName := range orderedSegments {
		segment := intent.Segments[segName]
		segmentBlocks, err := c.compileSegment(segName, segment, intent, lastBlockId)
		if err != nil {
			return nil, fmt.Errorf("failed to compile segment '%s': %w", segName, err)
		}

		if len(blocks) > 0 {
			blocks[len(blocks)-1].Next["next"] = segmentBlocks[0].Id
		}

		blocks = append(blocks, segmentBlocks...)
		lastBlockId = segmentBlocks[len(segmentBlocks)-1].Id
	}

	if intent.Outputs != nil && len(intent.Outputs) > 0 {
		outputBlock := c.compileOutputs(intent.Outputs, lastBlockId)
		blocks = append(blocks, outputBlock)
		lastBlockId = outputBlock.Id
	}

	returnBlock := c.createReturnBlock(lastBlockId)
	blocks = append(blocks, returnBlock)

	blueprint.Blocks = blocks
	blueprint.GlobalInputs = globalInputs
	blueprint.StartBlockId = startBlock.Id

	return blueprint, nil
}

func (c *IntentCompiler) orderSegmentsByDependency(segments map[string]*pb_v2.Segment) ([]string, error) {
	graph := make(map[string][]string)
	inDegree := make(map[string]int)

	for name := range segments {
		graph[name] = []string{}
		inDegree[name] = 0
	}

	for name, segment := range segments {
		deps := c.getSegmentDependencies(segment)
		for _, dep := range deps {
			if _, exists := segments[dep]; exists {
				graph[dep] = append(graph[dep], name)
				inDegree[name]++
			}
		}
	}

	var queue []string
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	var result []string
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		for _, neighbor := range graph[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if len(result) != len(segments) {
		return nil, fmt.Errorf("circular dependency detected in segments")
	}

	return result, nil
}

func (c *IntentCompiler) getSegmentDependencies(segment *pb_v2.Segment) []string {
	var deps []string

	switch segment.Type {
	case pb_v2.SegmentType_SEGMENT_TYPE_FLIGHT:
		if flight := segment.GetFlight(); flight != nil && flight.DepartAfter != nil {
			deps = append(deps, flight.DepartAfter.Segment)
		}
	case pb_v2.SegmentType_SEGMENT_TYPE_HOTEL:
		if hotel := segment.GetHotel(); hotel != nil {
			if ref := hotel.GetCheckInRef(); ref != nil {
				deps = append(deps, ref.Segment)
			}
			if ref := hotel.GetCheckOutRef(); ref != nil {
				deps = append(deps, ref.Segment)
			}
		}
	}

	return deps
}

// createStartBlock creates the START block with global preferences
func (c *IntentCompiler) createStartBlock(intent *pb_v2.Intent) *pb_v2.Block {
	outputs := make(map[string]*pb_v2.VariableDefinition)

	// Add global preferences as outputs
	if intent.Preferences != nil {
		outputs["budget"] = &pb_v2.VariableDefinition{
			Name: "budget",
			Type: pb_v2.VariableType_VAR_TYPE_INT,
		}
		outputs["travelers"] = &pb_v2.VariableDefinition{
			Name: "travelers",
			Type: pb_v2.VariableType_VAR_TYPE_INT,
		}
	}

	return &pb_v2.Block{
		Id:      "block_start",
		Type:    pb_v2.BlockType_BLOCK_TYPE_START,
		Name:    "Initialize Trip",
		Outputs: outputs,
		Next:    map[string]string{"next": ""}, // Will be filled later
	}
}

// compileSegment compiles a single segment into blocks
func (c *IntentCompiler) compileSegment(name string, segment *pb_v2.Segment, intent *pb_v2.Intent, prevBlockId string) ([]*pb_v2.Block, error) {
	blocks := []*pb_v2.Block{}

	switch segment.Type {
	case pb_v2.SegmentType_SEGMENT_TYPE_FLIGHT:
		flightBlocks, err := c.compileFlightSegment(name, segment.GetFlight(), intent)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, flightBlocks...)

	case pb_v2.SegmentType_SEGMENT_TYPE_HOTEL:
		hotelBlocks, err := c.compileHotelSegment(name, segment.GetHotel(), intent)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, hotelBlocks...)

	default:
		return nil, fmt.Errorf("unsupported segment type: %v", segment.Type)
	}

	return blocks, nil
}

func (c *IntentCompiler) compileFlightSegment(name string, flight *pb_v2.FlightSegment, intent *pb_v2.Intent) ([]*pb_v2.Block, error) {
	if flight == nil {
		return nil, fmt.Errorf("flight segment is nil")
	}

	searchBlockId := fmt.Sprintf("search_%s", name)

	// Determine origin code - use resolved location if available
	originCode := flight.From
	if flight.FromLocation != nil && flight.FromLocation.GetResolved() != nil {
		if len(flight.FromLocation.GetResolved().IataCodes) > 0 {
			originCode = flight.FromLocation.GetResolved().IataCodes[0]
		}
	}

	// Determine destination code - use resolved location if available
	destCode := flight.To
	if flight.ToLocation != nil && flight.ToLocation.GetResolved() != nil {
		if len(flight.ToLocation.GetResolved().IataCodes) > 0 {
			destCode = flight.ToLocation.GetResolved().IataCodes[0]
		}
	}

	searchBlock := &pb_v2.Block{
		Id:   searchBlockId,
		Type: pb_v2.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
		Name: fmt.Sprintf("Search Flight: %s to %s", flight.From, flight.To),
		Inputs: map[string]*pb_v2.Argument{
			"origin": {
				Value: &pb_v2.Argument_Literal{
					Literal: originCode, // Use resolved IATA code
				},
			},
			"destination": {
				Value: &pb_v2.Argument_Literal{
					Literal: destCode, // Use resolved IATA code
				},
			},
			"date": {
				Value: &pb_v2.Argument_Literal{
					Literal: flight.Date, // Already resolved
				},
			},
		},
		Outputs: map[string]*pb_v2.VariableDefinition{
			"options": {
				Name: "options",
				Type: pb_v2.VariableType_VAR_TYPE_LIST,
			},
		},
		Next: map[string]string{"next": ""},
	}

	// Handle depart_after reference
	if flight.DepartAfter != nil {
		searchBlock.Inputs["date"] = &pb_v2.Argument{
			Value: &pb_v2.Argument_Reference{
				Reference: &pb_v2.Reference{
					Ref: fmt.Sprintf("select_%s.selection.flight.arrival_time", flight.DepartAfter.Segment),
				},
			},
		}
	}

	// Add travelers
	travelers := flight.Travelers
	if travelers == 0 && intent.Preferences != nil {
		travelers = intent.Preferences.Travelers
	}
	if travelers > 0 {
		searchBlock.Inputs["adults"] = &pb_v2.Argument{
			Value: &pb_v2.Argument_Literal{
				Literal: strconv.Itoa(int(travelers)),
			},
		}
	}

	// Add class preference if specified
	if intent.Preferences != nil && intent.Preferences.Filters != nil {
		if intent.Preferences.Filters.Flight != nil {
			if intent.Preferences.Filters.Flight.TravelClass != "" {
				searchBlock.Inputs["class"] = &pb_v2.Argument{
					Value: &pb_v2.Argument_Literal{
						Literal: intent.Preferences.Filters.Flight.TravelClass,
					},
				}
			}
		}
	}

	selectBlockId := fmt.Sprintf("select_%s", name)
	selectBlock := &pb_v2.Block{
		Id:   selectBlockId,
		Type: pb_v2.BlockType_BLOCK_TYPE_SELECT,
		Name: fmt.Sprintf("Select Flight: %s to %s", flight.From, flight.To),
		Inputs: map[string]*pb_v2.Argument{
			"options": {
				Value: &pb_v2.Argument_Reference{
					Reference: &pb_v2.Reference{
						Ref: fmt.Sprintf("%s.options", searchBlockId),
					},
				},
			},
		},
		Outputs: map[string]*pb_v2.VariableDefinition{
			"selection": {
				Name: "selection",
				Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
			},
		},
		Next: map[string]string{"next": ""},
	}

	searchBlock.Next["next"] = selectBlockId

	return []*pb_v2.Block{searchBlock, selectBlock}, nil
}

// compileHotelSegment compiles a hotel segment into SEARCH_HOTEL + SELECT blocks
func (c *IntentCompiler) compileHotelSegment(name string, hotel *pb_v2.HotelSegment, intent *pb_v2.Intent) ([]*pb_v2.Block, error) {
	if hotel == nil {
		return nil, fmt.Errorf("hotel segment is nil")
	}

	blocks := []*pb_v2.Block{}

	// Build location
	locationCode := hotel.Location
	if hotel.LocationInput != nil {
		if loc := hotel.LocationInput.GetResolved(); loc != nil {
			// Use city code if available, otherwise first IATA
			if loc.CityCode != "" {
				locationCode = loc.CityCode
			} else if len(loc.IataCodes) > 0 {
				locationCode = loc.IataCodes[0]
			}
		}
	}

	// Handle check-in date
	checkInArg := &pb_v2.Argument{}
	if hotel.GetCheckInDate() != "" {
		checkInArg.Value = &pb_v2.Argument_Literal{
			Literal: hotel.GetCheckInDate(),
		}
	} else if hotel.GetCheckInRef() != nil {
		ref := hotel.GetCheckInRef()
		checkInArg.Value = &pb_v2.Argument_Reference{
			Reference: &pb_v2.Reference{
				Ref: fmt.Sprintf("select_%s.selection.flight.arrival_time", ref.Segment),
			},
		}
	}

	// Calculate check-out
	checkOutArg := &pb_v2.Argument{}
	if hotel.GetCheckOutDate() != "" {
		checkOutArg.Value = &pb_v2.Argument_Literal{
			Literal: hotel.GetCheckOutDate(),
		}
	} else if hotel.GetCheckOutRef() != nil {
		ref := hotel.GetCheckOutRef()
		checkOutArg.Value = &pb_v2.Argument_Reference{
			Reference: &pb_v2.Reference{
				Ref: fmt.Sprintf("select_%s.selection.flight.departure_time", ref.Segment),
			},
		}
	} else if hotel.Nights > 0 {
		calcBlock := c.createCheckOutCalculation(name, hotel, intent)
		blocks = append(blocks, calcBlock)
		checkOutArg.Value = &pb_v2.Argument_Reference{
			Reference: &pb_v2.Reference{
				Ref: fmt.Sprintf("calc_%s_checkout.result", name),
			},
		}
	}

	// Create SEARCH_HOTEL block
	searchBlockId := fmt.Sprintf("search_%s", name)
	searchBlock := &pb_v2.Block{
		Id:   searchBlockId,
		Type: pb_v2.BlockType_BLOCK_TYPE_SEARCH_HOTEL,
		Name: fmt.Sprintf("Search Hotel in %s", hotel.Location),
		Inputs: map[string]*pb_v2.Argument{
			"location": {
				Value: &pb_v2.Argument_Literal{
					Literal: locationCode, // Use resolved location code
				},
			},
			"check_in":  checkInArg,
			"check_out": checkOutArg,
		},
		Outputs: map[string]*pb_v2.VariableDefinition{
			"options": {
				Name: "options",
				Type: pb_v2.VariableType_VAR_TYPE_LIST,
			},
		},
		Next: map[string]string{"next": ""},
	}

	// Add travelers
	travelers := hotel.Travelers
	if travelers == 0 && intent.Preferences != nil {
		travelers = intent.Preferences.Travelers
	}
	if travelers > 0 {
		searchBlock.Inputs["adults"] = &pb_v2.Argument{
			Value: &pb_v2.Argument_Literal{
				Literal: strconv.Itoa(int(travelers)),
			},
		}
	}

	// Add rating filter
	if intent.Preferences != nil && intent.Preferences.Filters != nil {
		if intent.Preferences.Filters.Hotel != nil && intent.Preferences.Filters.Hotel.MinRating > 0 {
			searchBlock.Inputs["min_rating"] = &pb_v2.Argument{
				Value: &pb_v2.Argument_Literal{
					Literal: strconv.Itoa(int(intent.Preferences.Filters.Hotel.MinRating)),
				},
			}
		}
	}

	// Create SELECT block
	selectBlockId := fmt.Sprintf("select_%s", name)
	selectBlock := &pb_v2.Block{
		Id:   selectBlockId,
		Type: pb_v2.BlockType_BLOCK_TYPE_SELECT,
		Name: fmt.Sprintf("Select Hotel in %s", hotel.Location),
		Inputs: map[string]*pb_v2.Argument{
			"options": {
				Value: &pb_v2.Argument_Reference{
					Reference: &pb_v2.Reference{
						Ref: fmt.Sprintf("%s.options", searchBlockId),
					},
				},
			},
		},
		Outputs: map[string]*pb_v2.VariableDefinition{
			"selection": {
				Name: "selection",
				Type: pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
			},
		},
		Next: map[string]string{"next": ""},
	}

	// Connect blocks
	if len(blocks) > 0 {
		blocks[len(blocks)-1].Next["next"] = searchBlockId
	}
	searchBlock.Next["next"] = selectBlockId

	blocks = append(blocks, searchBlock, selectBlock)
	return blocks, nil
}

// createCheckOutCalculation creates a CALCULATE block for hotel check-out
func (c *IntentCompiler) createCheckOutCalculation(hotelName string, hotel *pb_v2.HotelSegment, intent *pb_v2.Intent) *pb_v2.Block {
	// Determine the base date for calculation
	var baseDateArg *pb_v2.Argument
	if hotel.GetCheckInDate() != "" {
		// Use literal check-in date
		baseDateArg = &pb_v2.Argument{
			Value: &pb_v2.Argument_Literal{
				Literal: hotel.GetCheckInDate(),
			},
		}
	} else if hotel.GetCheckInRef() != nil {
		// Use reference to flight arrival time
		ref := hotel.GetCheckInRef()
		baseDateArg = &pb_v2.Argument{
			Value: &pb_v2.Argument_Reference{
				Reference: &pb_v2.Reference{
					Ref: fmt.Sprintf("select_%s.selection.flight.arrival_time", ref.Segment),
				},
			},
		}
	}

	return &pb_v2.Block{
		Id:   fmt.Sprintf("calc_%s_checkout", hotelName),
		Type: pb_v2.BlockType_BLOCK_TYPE_CALCULATE,
		Name: fmt.Sprintf("Calculate %s Check-out", hotelName),
		Inputs: map[string]*pb_v2.Argument{
			"operation": {
				Value: &pb_v2.Argument_Literal{
					Literal: "date_add",
				},
			},
			"base_date": baseDateArg,
			"days": {
				Value: &pb_v2.Argument_Literal{
					Literal: strconv.Itoa(int(hotel.Nights)),
				},
			},
		},
		Outputs: map[string]*pb_v2.VariableDefinition{
			"result": {
				Name: "result",
				Type: pb_v2.VariableType_VAR_TYPE_DATETIME,
			},
		},
		Next: map[string]string{"next": ""},
	}
}

// compileOutputs compiles output expressions into CALCULATE blocks
func (c *IntentCompiler) compileOutputs(outputs map[string]*pb_v2.OutputExpression, prevBlockId string) *pb_v2.Block {
	inputs := map[string]*pb_v2.Argument{
		"operation": {
			Value: &pb_v2.Argument_Literal{
				Literal: "sum",
			},
		},
	}

	// Add each output value as input
	for name, expr := range outputs {
		if expr.GetSum() != nil {
			// For sum expressions, add each value
			for i, ref := range expr.GetSum().Values {
				inputName := fmt.Sprintf("value_%d_%s", i, name)
				inputs[inputName] = &pb_v2.Argument{
					Value: &pb_v2.Argument_Reference{
						Reference: &pb_v2.Reference{
							Ref: fmt.Sprintf("select_%s.selection.cost.value", ref.Segment),
						},
					},
				}
			}
		}
	}

	return &pb_v2.Block{
		Id:     "calc_total_cost",
		Type:   pb_v2.BlockType_BLOCK_TYPE_CALCULATE,
		Name:   "Calculate Total Cost",
		Inputs: inputs,
		Outputs: map[string]*pb_v2.VariableDefinition{
			"result": {
				Name: "result",
				Type: pb_v2.VariableType_VAR_TYPE_INT,
			},
		},
		Next: map[string]string{"next": ""},
	}
}

// createReturnBlock creates the final RETURN block
func (c *IntentCompiler) createReturnBlock(prevBlockId string) *pb_v2.Block {
	return &pb_v2.Block{
		Id:   "block_return",
		Type: pb_v2.BlockType_BLOCK_TYPE_RETURN,
		Name: "Return Itinerary",
		Inputs: map[string]*pb_v2.Argument{
			"total_cost": {
				Value: &pb_v2.Argument_Reference{
					Reference: &pb_v2.Reference{
						Ref: "calc_total_cost.result",
					},
				},
			},
		},
		Outputs: map[string]*pb_v2.VariableDefinition{
			"total_cost": {
				Name: "total_cost",
				Type: pb_v2.VariableType_VAR_TYPE_INT,
			},
		},
		Next: map[string]string{},
	}
}

// generateBlueprintId generates a unique blueprint ID
func generateBlueprintId() string {
	return fmt.Sprintf("bp_%d", time.Now().Unix())
}
