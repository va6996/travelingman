package v2

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	pb "github.com/va6996/travelingman/pb/v2"
)

func TestIntentParser_Parse_ValidFlight(t *testing.T) {
	parser := NewIntentParser()

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test Trip",
		Preferences: &pb.Preferences{
			Travelers: 1,
		},
		Segments: map[string]*pb.Segment{
			"outbound": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "NYC",
						Date: time.Now().AddDate(0, 1, 0).Format("2006-01-02"),
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.NoError(t, err)
}

func TestIntentParser_Parse_ValidHotel(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test Hotel",
		Preferences: &pb.Preferences{
			Travelers: 2,
		},
		Segments: map[string]*pb.Segment{
			"hotel": {
				Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb.Segment_Hotel{
					Hotel: &pb.HotelSegment{
						Location: "Paris",
						CheckInSource: &pb.HotelSegment_CheckInDate{
							CheckInDate: futureDate,
						},
						Nights: 3,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.NoError(t, err)
}

func TestIntentParser_Parse_ValidHotelWithReference(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test Trip",
		Preferences: &pb.Preferences{
			Travelers: 1,
		},
		Segments: map[string]*pb.Segment{
			"outbound_flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "PAR",
						Date: futureDate,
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
						Nights: 2,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.NoError(t, err)
}

func TestIntentParser_Parse_NilIntent(t *testing.T) {
	parser := NewIntentParser()

	err := parser.Parse(nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "intent is nil")
}

func TestIntentParser_Parse_InvalidVersion(t *testing.T) {
	parser := NewIntentParser()

	intent := &pb.Intent{
		Version: "1.0",
		Name:    "Test",
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported intent version")
}

func TestIntentParser_Parse_MissingName(t *testing.T) {
	parser := NewIntentParser()

	intent := &pb.Intent{
		Version: "2.0",
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "name is required")
}

func TestIntentParser_Parse_NoSegments(t *testing.T) {
	parser := NewIntentParser()

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least one segment is required")
}

func TestIntentParser_Parse_InvalidSegmentName(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"Invalid Name": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "NYC",
						Date: futureDate,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid segment name")
}

func TestIntentParser_Parse_FlightMissingFrom(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						To:   "NYC",
						Date: futureDate,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "'from' is required")
}

func TestIntentParser_Parse_FlightMissingTo(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						Date: futureDate,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "'to' is required")
}

func TestIntentParser_Parse_FlightSameOriginDestination(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "SFO",
						Date: futureDate,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be the same")
}

func TestIntentParser_Parse_FlightMissingDate(t *testing.T) {
	parser := NewIntentParser()

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "NYC",
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "'date' or 'depart_after'")
}

func TestIntentParser_Parse_HotelMissingLocation(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"hotel": {
				Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb.Segment_Hotel{
					Hotel: &pb.HotelSegment{
						CheckInSource: &pb.HotelSegment_CheckInDate{
							CheckInDate: futureDate,
						},
						Nights: 2,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "'location' is required")
}

func TestIntentParser_Parse_HotelMissingCheckIn(t *testing.T) {
	parser := NewIntentParser()

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"hotel": {
				Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb.Segment_Hotel{
					Hotel: &pb.HotelSegment{
						Location: "Paris",
						Nights:   2,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "'check_in_date' or 'check_in_ref'")
}

func TestIntentParser_Parse_HotelMissingDuration(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"hotel": {
				Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb.Segment_Hotel{
					Hotel: &pb.HotelSegment{
						Location: "Paris",
						CheckInSource: &pb.HotelSegment_CheckInDate{
							CheckInDate: futureDate,
						},
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duration")
}

func TestIntentParser_Parse_InvalidReference(t *testing.T) {
	parser := NewIntentParser()

	_ = time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"hotel": {
				Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb.Segment_Hotel{
					Hotel: &pb.HotelSegment{
						Location: "Paris",
						CheckInSource: &pb.HotelSegment_CheckInRef{
							CheckInRef: &pb.SegmentReference{
								Segment: "nonexistent_flight",
								Field:   "end_time",
							},
						},
						Nights: 2,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not exist")
}

func TestIntentParser_Parse_SelfReference(t *testing.T) {
	parser := NewIntentParser()

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"hotel": {
				Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb.Segment_Hotel{
					Hotel: &pb.HotelSegment{
						Location: "Paris",
						CheckInSource: &pb.HotelSegment_CheckInRef{
							CheckInRef: &pb.SegmentReference{
								Segment: "hotel",
								Field:   "end_time",
							},
						},
						Nights: 2,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot reference itself")
}

func TestIntentParser_Parse_InvalidReferenceField(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "NYC",
						Date: futureDate,
					},
				},
			},
			"hotel": {
				Type: pb.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb.Segment_Hotel{
					Hotel: &pb.HotelSegment{
						Location: "NYC",
						CheckInSource: &pb.HotelSegment_CheckInRef{
							CheckInRef: &pb.SegmentReference{
								Segment: "flight",
								Field:   "invalid_field",
							},
						},
						Nights: 2,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid reference field")
}

func TestIntentParser_Parse_PastDate(t *testing.T) {
	parser := NewIntentParser()

	pastDate := time.Now().AddDate(0, -1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "NYC",
						Date: pastDate,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "in the past")
}

func TestIntentParser_Parse_InvalidDateFormat(t *testing.T) {
	parser := NewIntentParser()

	intent := &pb.Intent{
		Version: "2.0",
		Name:    "Test",
		Segments: map[string]*pb.Segment{
			"flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "NYC",
						Date: "invalid-date",
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "YYYY-MM-DD")
}

func TestIntentParser_Parse_Defaults(t *testing.T) {
	parser := NewIntentParser()

	futureDate := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	intent := &pb.Intent{
		Name: "Test",
		Segments: map[string]*pb.Segment{
			"flight": {
				Type: pb.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb.Segment_Flight{
					Flight: &pb.FlightSegment{
						From: "SFO",
						To:   "NYC",
						Date: futureDate,
					},
				},
			},
		},
	}

	err := parser.Parse(intent)
	assert.NoError(t, err)
	assert.Equal(t, "2.0", intent.Version)
	assert.Equal(t, int32(1), intent.Preferences.Travelers)
	assert.NotNil(t, intent.Preferences.Filters)
}

func TestIsValidSegmentName(t *testing.T) {
	tests := []struct {
		name     string
		expected bool
	}{
		{"valid_name", true},
		{"outbound_flight", true},
		{"hotel123", true},
		{"my_hotel", true},
		{"Invalid", false},
		{"invalid-name", false},
		{"", false},
		{"123start", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := isValidSegmentName(tc.name)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestValidateDate(t *testing.T) {
	err := validateDate("2026-03-15")
	assert.NoError(t, err)

	err = validateDate("invalid")
	assert.Error(t, err)

	err = validateDate("")
	assert.Error(t, err)
}

func TestNormalizeLocation(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"NYC", "NYC"},
		{"new york", "NYC"},
		{"NEW YORK CITY", "NYC"},
		{"San Francisco", "SFO"},
		{"sf", "SFO"},
		{"Los Angeles", "LAX"},
		{"la", "LAX"},
		{"Chicago", "CHI"},
		{"London", "LON"},
		{"Paris", "PAR"},
		{"Tokyo", "TYO"},
		{"Napa", "APC"},
		{"Napa Valley", "APC"},
		{"Unknown City", "UNKNOWN CITY"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			result := NormalizeLocation(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}
