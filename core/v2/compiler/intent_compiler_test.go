package compiler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	pb "github.com/va6996/travelingman/pb/v2"
)

func TestIntentCompiler_Compile_FlightOnly(t *testing.T) {
	compiler := NewIntentCompiler()

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test Flight",
		Preferences: &pb.Preferences{
			Travelers: 1,
		},
		Segments: map[string]*pb.Segment{
			"outbound_flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "NYC",
						Date: "2026-03-15",
					},
				},
			},
		},
	}

	blueprint, err := compiler.Compile(intent)
	assert.NoError(t, err)
	assert.NotNil(t, blueprint)
	assert.Equal(t, "Test Flight", blueprint.Name)
	assert.Equal(t, "block_start", blueprint.StartBlockId)

	assert.Len(t, blueprint.Blocks, 4)

	assert.Equal(t, pb.BlockType_BLOCK_TYPE_START, blueprint.Blocks[0].Type)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, blueprint.Blocks[1].Type)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SELECT, blueprint.Blocks[2].Type)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_RETURN, blueprint.Blocks[3].Type)

	assert.Equal(t, "search_outbound_flight", blueprint.Blocks[1].Id)
	assert.Equal(t, "select_outbound_flight", blueprint.Blocks[2].Id)
}

func TestIntentCompiler_Compile_FlightAndHotel(t *testing.T) {
	compiler := NewIntentCompiler()

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test Trip",
		Preferences: &pb.Preferences{
			Travelers: 2,
			Budget:    100000,
		},
		Segments: map[string]*pb.Segment{
			"outbound_flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "PAR",
						Date: "2026-03-15",
					},
				},
			},
			"hotel_paris": {
				Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb.Segment_Hotel{
					Hotel: &pb.HotelSegment{
						Location: "Paris",
						CheckInSource: &pb.HotelSegment_CheckInRef{
							CheckInRef: &pb.SegmentReference{
								Segment: "outbound_flight",
								Field:   "end_time",
							},
						},
						Nights: 3,
					},
				},
			},
		},
	}

	blueprint, err := compiler.Compile(intent)
	assert.NoError(t, err)
	assert.NotNil(t, blueprint)

	assert.Len(t, blueprint.Blocks, 7)

	assert.Equal(t, pb.BlockType_BLOCK_TYPE_START, blueprint.Blocks[0].Type)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, blueprint.Blocks[1].Type)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SELECT, blueprint.Blocks[2].Type)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_CALCULATE, blueprint.Blocks[3].Type)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SEARCH_HOTEL, blueprint.Blocks[4].Type)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SELECT, blueprint.Blocks[5].Type)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_RETURN, blueprint.Blocks[6].Type)

	assert.Equal(t, "search_outbound_flight", blueprint.Blocks[1].Id)
	assert.Equal(t, "calc_hotel_paris_checkout", blueprint.Blocks[3].Id)
	assert.Equal(t, "search_hotel_paris", blueprint.Blocks[4].Id)
}

func TestIntentCompiler_OrderSegmentsByDependency(t *testing.T) {
	compiler := NewIntentCompiler()

	segments := map[string]*pb.Segment{
		"hotel_paris": {
			Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
			Details: &pb.Segment_Hotel{
				Hotel: &pb.HotelSegment{
					Location: "Paris",
					CheckInSource: &pb.HotelSegment_CheckInRef{
						CheckInRef: &pb.SegmentReference{
							Segment: "outbound_flight",
							Field:   "end_time",
						},
					},
					Nights: 3,
				},
			},
		},
		"outbound_flight": {
			Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
			Details: &pb.Segment_Flight{
				Flight: &pb.FlightSegment{
					From: "SFO",
					To:   "PAR",
					Date: "2026-03-15",
				},
			},
		},
		"return_flight": {
			Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
			Details: &pb.Segment_Flight{
				Flight: &pb.FlightSegment{
					From: "PAR",
					To:   "SFO",
					Date: "2026-03-20",
				},
			},
		},
	}

	ordered, err := compiler.orderSegmentsByDependency(segments)
	assert.NoError(t, err)
	assert.Len(t, ordered, 3)

	outboundIdx := -1
	hotelIdx := -1
	for i, name := range ordered {
		if name == "outbound_flight" {
			outboundIdx = i
		}
		if name == "hotel_paris" {
			hotelIdx = i
		}
	}

	assert.NotEqual(t, -1, outboundIdx, "outbound_flight should be in result")
	assert.NotEqual(t, -1, hotelIdx, "hotel_paris should be in result")
	assert.Less(t, outboundIdx, hotelIdx, "outbound_flight should come before hotel_paris")
}

func TestIntentCompiler_OrderSegmentsByDependency_Circular(t *testing.T) {
	compiler := NewIntentCompiler()

	segments := map[string]*pb.Segment{
		"segment_a": {
			Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
			Details: &pb.Segment_Hotel{
				Hotel: &pb.HotelSegment{
					CheckInSource: &pb.HotelSegment_CheckInRef{
						CheckInRef: &pb.SegmentReference{
							Segment: "segment_b",
						},
					},
				},
			},
		},
		"segment_b": {
			Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
			Details: &pb.Segment_Hotel{
				Hotel: &pb.HotelSegment{
					CheckInSource: &pb.HotelSegment_CheckInRef{
						CheckInRef: &pb.SegmentReference{
							Segment: "segment_a",
						},
					},
				},
			},
		},
	}

	_, err := compiler.orderSegmentsByDependency(segments)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "circular dependency")
}

func TestIntentCompiler_CompileFlightSegment(t *testing.T) {
	compiler := NewIntentCompiler()

	intent := &pb.Intent{
		Preferences: &pb.Preferences{
			Travelers: 2,
		},
	}

	blocks, err := compiler.compileFlightSegment("outbound", &pb.FlightSegment{
		From: "SFO",
		To:   "NYC",
		Date: "2026-03-15",
	}, intent)
	assert.NoError(t, err)
	assert.Len(t, blocks, 2)

	assert.Equal(t, "search_outbound", blocks[0].Id)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT, blocks[0].Type)
	assert.Equal(t, "SFO", blocks[0].Inputs["origin"].GetLiteral())
	assert.Equal(t, "NYC", blocks[0].Inputs["destination"].GetLiteral())
	assert.Equal(t, "2026-03-15", blocks[0].Inputs["date"].GetLiteral())
	assert.Equal(t, "2", blocks[0].Inputs["adults"].GetLiteral())

	assert.Equal(t, "select_outbound", blocks[1].Id)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SELECT, blocks[1].Type)
}

func TestIntentCompiler_CompileHotelSegment(t *testing.T) {
	compiler := NewIntentCompiler()

	intent := &pb.Intent{
		Preferences: &pb.Preferences{
			Travelers: 2,
			Filters: &pb.Filters{
				Hotel: &pb.HotelFilters{
					MinRating: 4,
				},
			},
		},
	}

	blocks, err := compiler.compileHotelSegment("paris_hotel", &pb.HotelSegment{
		Location:  "Paris",
		Nights:    3,
		Travelers: 2,
		CheckInSource: &pb.HotelSegment_CheckInDate{
			CheckInDate: "2026-03-15",
		},
	}, intent)
	assert.NoError(t, err)
	assert.Len(t, blocks, 3)

	assert.Equal(t, "calc_paris_hotel_checkout", blocks[0].Id)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_CALCULATE, blocks[0].Type)

	assert.Equal(t, "search_paris_hotel", blocks[1].Id)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SEARCH_HOTEL, blocks[1].Type)
	assert.Equal(t, "Paris", blocks[1].Inputs["location"].GetLiteral())
	assert.Equal(t, "4", blocks[1].Inputs["min_rating"].GetLiteral())

	assert.Equal(t, "select_paris_hotel", blocks[2].Id)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SELECT, blocks[2].Type)
}

func TestIntentCompiler_CompileHotelSegment_WithCheckInReference(t *testing.T) {
	compiler := NewIntentCompiler()

	intent := &pb.Intent{
		Preferences: &pb.Preferences{
			Travelers: 4,
		},
	}

	// Hotel with check-in reference to flight arrival
	blocks, err := compiler.compileHotelSegment("orlando_hotel", &pb.HotelSegment{
		Location: "Orlando",
		Nights:   5,
		CheckInSource: &pb.HotelSegment_CheckInRef{
			CheckInRef: &pb.SegmentReference{
				Segment: "outbound_flight",
				Field:   "end_time",
			},
		},
	}, intent)
	assert.NoError(t, err)
	assert.Len(t, blocks, 3)

	// CALCULATE block should reference flight arrival time, not hotel search
	calcBlock := blocks[0]
	assert.Equal(t, "calc_orlando_hotel_checkout", calcBlock.Id)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_CALCULATE, calcBlock.Type)

	// The base_date should reference the flight's arrival time, not search_orlando_hotel.check_in
	baseDateRef := calcBlock.Inputs["base_date"].GetReference()
	assert.NotNil(t, baseDateRef)
	assert.Equal(t, "select_outbound_flight.selection.flight.arrival_time", baseDateRef.Ref)

	// SEARCH_HOTEL block
	searchBlock := blocks[1]
	assert.Equal(t, "search_orlando_hotel", searchBlock.Id)
	assert.Equal(t, pb.BlockType_BLOCK_TYPE_SEARCH_HOTEL, searchBlock.Type)

	// check_in should also reference flight arrival
	checkInRef := searchBlock.Inputs["check_in"].GetReference()
	assert.NotNil(t, checkInRef)
	assert.Equal(t, "select_outbound_flight.selection.flight.arrival_time", checkInRef.Ref)

	// check_out should reference the calculate block result
	checkOutRef := searchBlock.Inputs["check_out"].GetReference()
	assert.NotNil(t, checkOutRef)
	assert.Equal(t, "calc_orlando_hotel_checkout.result", checkOutRef.Ref)
}
