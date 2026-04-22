package v2

import (
	"context"
	"testing"

	"github.com/firebase/genkit/go/genkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pb "github.com/va6996/travelingman/pb/v2"
	"github.com/va6996/travelingman/tools"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestIntentGenerator_WithRegistry(t *testing.T) {
	// This test verifies the generator accepts a registry
	gk := genkit.Init(context.Background())
	registry := tools.NewRegistry()

	generator := NewIntentGenerator(gk, nil, registry)
	assert.NotNil(t, generator)
	assert.NotNil(t, generator.registry)
}

func TestIntentGenerator_WithoutRegistry(t *testing.T) {
	// This test verifies the generator works without a registry (backward compat)
	gk := genkit.Init(context.Background())

	generator := NewIntentGenerator(gk, nil, nil)
	assert.NotNil(t, generator)
	assert.Nil(t, generator.registry)
}

func TestIntentGenerator_JSONParsing_ValidFlight(t *testing.T) {
	jsonInput := `{
		"version": "2.0",
		"name": "Test Trip",
		"segments": {
			"outbound_flight": {
				"type": "SEGMENT_TYPE_FLIGHT",
				"flight": {
					"from": "NYC",
					"to": "LAX",
					"date": "2026-03-15"
				}
			}
		}
	}`

	intent := &pb.Intent{}
	err := protojson.Unmarshal([]byte(jsonInput), intent)
	require.NoError(t, err)

	assert.Equal(t, "2.0", intent.Version)
	assert.Equal(t, "Test Trip", intent.Name)
	assert.Len(t, intent.Segments, 1)

	segment, ok := intent.Segments["outbound_flight"]
	require.True(t, ok)
	assert.Equal(t, pb.SegmentType_SEGMENT_TYPE_FLIGHT, segment.Type)

	flight, ok := segment.Details.(*pb.Segment_Flight)
	require.True(t, ok)
	assert.Equal(t, "NYC", flight.Flight.From)
	assert.Equal(t, "LAX", flight.Flight.To)
	assert.Equal(t, "2026-03-15", flight.Flight.Date)
}

func TestIntentGenerator_JSONParsing_ValidHotel(t *testing.T) {
	jsonInput := `{
		"version": "2.0",
		"name": "Hotel Test",
		"segments": {
			"orlando_hotel": {
				"type": "SEGMENT_TYPE_HOTEL",
				"hotel": {
					"location": "Orlando",
					"checkInDate": "2026-03-15",
					"nights": 5
				}
			}
		}
	}`

	intent := &pb.Intent{}
	err := protojson.Unmarshal([]byte(jsonInput), intent)
	require.NoError(t, err)

	segment, ok := intent.Segments["orlando_hotel"]
	require.True(t, ok)
	assert.Equal(t, pb.SegmentType_SEGMENT_TYPE_HOTEL, segment.Type)

	hotel, ok := segment.Details.(*pb.Segment_Hotel)
	require.True(t, ok)
	assert.Equal(t, "Orlando", hotel.Hotel.Location)
	assert.Equal(t, int32(5), hotel.Hotel.Nights)

	checkInDate, ok := hotel.Hotel.CheckInSource.(*pb.HotelSegment_CheckInDate)
	require.True(t, ok)
	assert.Equal(t, "2026-03-15", checkInDate.CheckInDate)
}

func TestIntentGenerator_JSONParsing_HotelWithReference(t *testing.T) {
	jsonInput := `{
		"version": "2.0",
		"name": "Trip with Reference",
		"segments": {
			"outbound_flight": {
				"type": "SEGMENT_TYPE_FLIGHT",
				"flight": {
					"from": "NYC",
					"to": "MCO",
					"date": "2026-03-15"
				}
			},
			"orlando_hotel": {
				"type": "SEGMENT_TYPE_HOTEL",
				"hotel": {
					"location": "Orlando",
					"checkInRef": {
						"segment": "outbound_flight",
						"field": "end_time"
					},
					"nights": 5
				}
			}
		}
	}`

	intent := &pb.Intent{}
	err := protojson.Unmarshal([]byte(jsonInput), intent)
	require.NoError(t, err)

	segment, ok := intent.Segments["orlando_hotel"]
	require.True(t, ok)

	hotel, ok := segment.Details.(*pb.Segment_Hotel)
	require.True(t, ok)

	checkInRef, ok := hotel.Hotel.CheckInSource.(*pb.HotelSegment_CheckInRef)
	require.True(t, ok)
	assert.Equal(t, "outbound_flight", checkInRef.CheckInRef.Segment)
	assert.Equal(t, "end_time", checkInRef.CheckInRef.Field)
}

func TestIntentGenerator_JSONParsing_InvalidFlatStructure(t *testing.T) {
	// This is the WRONG structure that LLM was generating
	jsonInput := `{
		"version": "2.0",
		"name": "Invalid Structure",
		"segments": {
			"outbound_flight": {
				"type": "SEGMENT_TYPE_FLIGHT",
				"from": "NYC",
				"to": "MCO",
				"date": "2026-03-15"
			}
		}
	}`

	intent := &pb.Intent{}
	err := protojson.Unmarshal([]byte(jsonInput), intent)
	// protojson should reject unknown fields by default
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown field")
}

func TestIntentGenerator_JSONParsing_FullExample(t *testing.T) {
	// This matches the expected LLM output format
	jsonInput := `{
		"version": "2.0",
		"name": "Family Vacation to Orlando",
		"description": "Family trip for 4 people to Orlando next month",
		"locale": {
			"currency": "USD",
			"timezone": "America/New_York"
		},
		"preferences": {
			"travelers": 4,
			"filters": {
				"hotel": {
					"min_rating": 3
				}
			}
		},
		"segments": {
			"outbound_flight": {
				"type": "SEGMENT_TYPE_FLIGHT",
				"flight": {
					"from": "NYC",
					"to": "MCO",
					"date": "2026-03-15"
				}
			},
			"orlando_hotel": {
				"type": "SEGMENT_TYPE_HOTEL",
				"hotel": {
					"location": "Orlando",
					"checkInRef": {
						"segment": "outbound_flight",
						"field": "end_time"
					},
					"nights": 5
				}
			},
			"return_flight": {
				"type": "SEGMENT_TYPE_FLIGHT",
				"flight": {
					"from": "MCO",
					"to": "NYC",
					"date": "2026-03-20"
				}
			}
		}
	}`

	intent := &pb.Intent{}
	err := protojson.Unmarshal([]byte(jsonInput), intent)
	require.NoError(t, err)

	assert.Equal(t, "2.0", intent.Version)
	assert.Equal(t, "Family Vacation to Orlando", intent.Name)
	assert.Len(t, intent.Segments, 3)

	// Verify flight segment
	flight, ok := intent.Segments["outbound_flight"]
	require.True(t, ok)
	assert.Equal(t, pb.SegmentType_SEGMENT_TYPE_FLIGHT, flight.Type)

	// Verify hotel segment with reference
	hotel, ok := intent.Segments["orlando_hotel"]
	require.True(t, ok)
	assert.Equal(t, pb.SegmentType_SEGMENT_TYPE_HOTEL, hotel.Type)

	hotelDetails, ok := hotel.Details.(*pb.Segment_Hotel)
	require.True(t, ok)
	checkInRef, ok := hotelDetails.Hotel.CheckInSource.(*pb.HotelSegment_CheckInRef)
	require.True(t, ok)
	assert.Equal(t, "outbound_flight", checkInRef.CheckInRef.Segment)

	// Verify preferences
	assert.Equal(t, int32(4), intent.Preferences.Travelers)
}

func TestIntentGenerator_JSONParsing_InvalidEnumValue(t *testing.T) {
	jsonInput := `{
		"version": "2.0",
		"name": "Test",
		"segments": {
			"flight": {
				"type": "flight",
				"flight": {
					"from": "NYC",
					"to": "LAX",
					"date": "2026-03-15"
				}
			}
		}
	}`

	intent := &pb.Intent{}
	err := protojson.Unmarshal([]byte(jsonInput), intent)
	// Should fail because "flight" is not a valid enum value
	assert.Error(t, err)
}
