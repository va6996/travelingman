package compiler

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestNewLayoverDetector(t *testing.T) {
	detector := NewLayoverDetector()
	assert.NotNil(t, detector)
}

func TestLayoverDetector_DetectLayovers(t *testing.T) {
	detector := NewLayoverDetector()

	baseTime := time.Date(2026, 3, 15, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		selection *pb.Transport
		wantCount int
		wantNil   bool
	}{
		{
			name:      "nil selection returns nil",
			selection: nil,
			wantNil:   true,
		},
		{
			name: "selection without flight returns nil",
			selection: &pb.Transport{
				Details: &pb.Transport_Train{
					Train: &pb.Train{},
				},
			},
			wantNil: true,
		},
		{
			name: "flight with single segment returns nil",
			selection: &pb.Transport{
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{
							{
								DepartureTime:        timestamppb.New(baseTime),
								ArrivalTime:          timestamppb.New(baseTime.Add(2 * time.Hour)),
								DepartureAirportCode: "SFO",
								ArrivalAirportCode:   "JFK",
							},
						},
					},
				},
			},
			wantNil: true,
		},
		{
			name: "flight with short layover not detected",
			selection: &pb.Transport{
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{
							{
								DepartureTime:        timestamppb.New(baseTime),
								ArrivalTime:          timestamppb.New(baseTime.Add(5 * time.Hour)),
								DepartureAirportCode: "SFO",
								ArrivalAirportCode:   "ORD",
							},
							{
								DepartureTime:        timestamppb.New(baseTime.Add(6 * time.Hour)),
								ArrivalTime:          timestamppb.New(baseTime.Add(9 * time.Hour)),
								DepartureAirportCode: "ORD",
								ArrivalAirportCode:   "JFK",
							},
						},
					},
				},
			},
			wantNil: true,
		},
		{
			name: "flight with just under 12h layover not detected",
			selection: &pb.Transport{
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{
							{
								DepartureTime:        timestamppb.New(baseTime),
								ArrivalTime:          timestamppb.New(baseTime.Add(2 * time.Hour)),
								DepartureAirportCode: "SFO",
								ArrivalAirportCode:   "ORD",
							},
							{
								DepartureTime:        timestamppb.New(baseTime.Add(13*time.Hour + 59*time.Minute)),
								ArrivalTime:          timestamppb.New(baseTime.Add(16 * time.Hour)),
								DepartureAirportCode: "ORD",
								ArrivalAirportCode:   "JFK",
							},
						},
					},
				},
			},
			wantNil: true,
		},
		{
			name: "flight with overnight layover detected",
			selection: &pb.Transport{
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{
							{
								DepartureTime:        timestamppb.New(baseTime),
								ArrivalTime:          timestamppb.New(baseTime.Add(5 * time.Hour)),
								DepartureAirportCode: "SFO",
								ArrivalAirportCode:   "ORD",
							},
							{
								DepartureTime:        timestamppb.New(baseTime.Add(24 * time.Hour)),
								ArrivalTime:          timestamppb.New(baseTime.Add(27 * time.Hour)),
								DepartureAirportCode: "ORD",
								ArrivalAirportCode:   "JFK",
							},
						},
					},
				},
			},
			wantCount: 1,
		},
		{
			name: "flight with long layover (>12h) detected",
			selection: &pb.Transport{
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{
							{
								DepartureTime:        timestamppb.New(baseTime),
								ArrivalTime:          timestamppb.New(baseTime.Add(2 * time.Hour)),
								DepartureAirportCode: "SFO",
								ArrivalAirportCode:   "ORD",
							},
							{
								DepartureTime:        timestamppb.New(baseTime.Add(16 * time.Hour)),
								ArrivalTime:          timestamppb.New(baseTime.Add(19 * time.Hour)),
								DepartureAirportCode: "ORD",
								ArrivalAirportCode:   "JFK",
							},
						},
					},
				},
			},
			wantCount: 1,
		},
		{
			name: "flight with multiple layovers detected",
			selection: &pb.Transport{
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{
							{
								DepartureTime:        timestamppb.New(baseTime),
								ArrivalTime:          timestamppb.New(baseTime.Add(2 * time.Hour)),
								DepartureAirportCode: "SFO",
								ArrivalAirportCode:   "ORD",
							},
							{
								DepartureTime:        timestamppb.New(baseTime.Add(15 * time.Hour)),
								ArrivalTime:          timestamppb.New(baseTime.Add(18 * time.Hour)),
								DepartureAirportCode: "ORD",
								ArrivalAirportCode:   "LHR",
							},
							{
								DepartureTime:        timestamppb.New(baseTime.Add(48 * time.Hour)),
								ArrivalTime:          timestamppb.New(baseTime.Add(51 * time.Hour)),
								DepartureAirportCode: "LHR",
								ArrivalAirportCode:   "DEL",
							},
						},
					},
				},
			},
			wantCount: 2,
		},
		{
			name: "flight with exactly 12h layover same day not detected",
			selection: &pb.Transport{
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{
							{
								DepartureTime:        timestamppb.New(baseTime),
								ArrivalTime:          timestamppb.New(baseTime.Add(2 * time.Hour)),
								DepartureAirportCode: "SFO",
								ArrivalAirportCode:   "ORD",
							},
							{
								DepartureTime:        timestamppb.New(baseTime.Add(14 * time.Hour)),
								ArrivalTime:          timestamppb.New(baseTime.Add(17 * time.Hour)),
								DepartureAirportCode: "ORD",
								ArrivalAirportCode:   "JFK",
							},
						},
					},
				},
			},
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layovers := detector.DetectLayovers(tt.selection)
			if tt.wantNil {
				assert.Nil(t, layovers)
			} else {
				assert.Len(t, layovers, tt.wantCount)
			}
		})
	}
}

func TestLayoverDetector_DetectLayovers_OvernightDetection(t *testing.T) {
	detector := NewLayoverDetector()

	day1 := time.Date(2026, 3, 15, 22, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 3, 16, 6, 0, 0, 0, time.UTC)

	selection := &pb.Transport{
		Details: &pb.Transport_Flight{
			Flight: &pb.Flight{
				Segments: []*pb.FlightSegment{
					{
						DepartureTime:        timestamppb.New(day1.Add(-5 * time.Hour)),
						ArrivalTime:          timestamppb.New(day1),
						ArrivalAirportCode:   "ORD",
						DepartureAirportCode: "SFO",
					},
					{
						DepartureTime:        timestamppb.New(day2),
						ArrivalTime:          timestamppb.New(day2.Add(3 * time.Hour)),
						DepartureAirportCode: "ORD",
						ArrivalAirportCode:   "JFK",
					},
				},
			},
		},
	}

	layovers := detector.DetectLayovers(selection)
	assert.Len(t, layovers, 1)
	assert.True(t, layovers[0].IsOvernight)
	assert.Equal(t, "ORD", layovers[0].Airport)
}

func TestLayoverDetector_DetectLayovers_MonthChange(t *testing.T) {
	detector := NewLayoverDetector()

	endOfMonth := time.Date(2026, 3, 31, 22, 0, 0, 0, time.UTC)
	startOfNextMonth := time.Date(2026, 4, 1, 6, 0, 0, 0, time.UTC)

	selection := &pb.Transport{
		Details: &pb.Transport_Flight{
			Flight: &pb.Flight{
				Segments: []*pb.FlightSegment{
					{
						DepartureTime:        timestamppb.New(endOfMonth.Add(-5 * time.Hour)),
						ArrivalTime:          timestamppb.New(endOfMonth),
						ArrivalAirportCode:   "ORD",
						DepartureAirportCode: "SFO",
					},
					{
						DepartureTime:        timestamppb.New(startOfNextMonth),
						ArrivalTime:          timestamppb.New(startOfNextMonth.Add(3 * time.Hour)),
						DepartureAirportCode: "ORD",
						ArrivalAirportCode:   "JFK",
					},
				},
			},
		},
	}

	layovers := detector.DetectLayovers(selection)
	assert.Len(t, layovers, 1)
	assert.True(t, layovers[0].IsOvernight)
}

func TestLayoverDetector_DetectLayovers_FieldValues(t *testing.T) {
	detector := NewLayoverDetector()

	arrival := time.Date(2026, 3, 15, 10, 0, 0, 0, time.UTC)
	departure := time.Date(2026, 3, 16, 10, 0, 0, 0, time.UTC)

	selection := &pb.Transport{
		Details: &pb.Transport_Flight{
			Flight: &pb.Flight{
				Segments: []*pb.FlightSegment{
					{
						DepartureTime:        timestamppb.New(arrival.Add(-5 * time.Hour)),
						ArrivalTime:          timestamppb.New(arrival),
						ArrivalAirportCode:   "DFW",
						DepartureAirportCode: "SFO",
					},
					{
						DepartureTime:        timestamppb.New(departure),
						ArrivalTime:          timestamppb.New(departure.Add(5 * time.Hour)),
						DepartureAirportCode: "DFW",
						ArrivalAirportCode:   "JFK",
					},
				},
			},
		},
	}

	layovers := detector.DetectLayovers(selection)
	assert.Len(t, layovers, 1)

	layover := layovers[0]
	assert.Equal(t, "DFW", layover.Airport)
	assert.Equal(t, arrival, layover.ArrivalTime)
	assert.Equal(t, departure, layover.DepartureTime)
	assert.Equal(t, 24*time.Hour, layover.Duration)
	assert.True(t, layover.IsOvernight)
	assert.True(t, layover.SuggestsHotel)
}

func TestLayoverDetector_ShouldPauseForLayover(t *testing.T) {
	detector := NewLayoverDetector()

	tests := []struct {
		name     string
		layovers []*DetectedLayover
		want     bool
	}{
		{
			name:     "nil layovers returns false",
			layovers: nil,
			want:     false,
		},
		{
			name:     "empty layovers returns false",
			layovers: []*DetectedLayover{},
			want:     false,
		},
		{
			name: "layover without hotel suggestion returns false",
			layovers: []*DetectedLayover{
				{SuggestsHotel: false},
			},
			want: false,
		},
		{
			name: "layover with hotel suggestion returns true",
			layovers: []*DetectedLayover{
				{SuggestsHotel: true},
			},
			want: true,
		},
		{
			name: "multiple layovers with one suggesting hotel returns true",
			layovers: []*DetectedLayover{
				{SuggestsHotel: false},
				{SuggestsHotel: true},
				{SuggestsHotel: false},
			},
			want: true,
		},
		{
			name: "multiple layovers all without hotel returns false",
			layovers: []*DetectedLayover{
				{SuggestsHotel: false},
				{SuggestsHotel: false},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := detector.ShouldPauseForLayover(tt.layovers)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestLayoverDetector_CreateHotelIntentForLayover(t *testing.T) {
	detector := NewLayoverDetector()

	arrival := time.Date(2026, 3, 15, 22, 30, 0, 0, time.UTC)

	layover := &DetectedLayover{
		Airport:       "ORD",
		ArrivalTime:   arrival,
		DepartureTime: arrival.Add(12 * time.Hour),
		Duration:      12 * time.Hour,
		IsOvernight:   true,
		SuggestsHotel: true,
	}

	segment := detector.CreateHotelIntentForLayover(layover, 2)

	assert.NotNil(t, segment)
	assert.Equal(t, pb_v2.SegmentType_SEGMENT_TYPE_HOTEL, segment.Type)

	hotel := segment.GetHotel()
	assert.NotNil(t, hotel)
	assert.Equal(t, "ORD", hotel.Location)
	assert.Equal(t, "2026-03-15", hotel.GetCheckInDate())
	assert.Equal(t, int32(1), hotel.Nights)
	assert.Equal(t, int32(2), hotel.Travelers)
}

func TestLayoverDetector_CreateHotelIntentForLayover_VariousTravelers(t *testing.T) {
	detector := NewLayoverDetector()

	tests := []struct {
		name      string
		travelers int32
	}{
		{name: "single traveler", travelers: 1},
		{name: "couple", travelers: 2},
		{name: "family of four", travelers: 4},
		{name: "large group", travelers: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layover := &DetectedLayover{
				Airport:       "LAX",
				ArrivalTime:   time.Date(2026, 5, 20, 18, 0, 0, 0, time.UTC),
				DepartureTime: time.Date(2026, 5, 21, 8, 0, 0, 0, time.UTC),
			}

			segment := detector.CreateHotelIntentForLayover(layover, tt.travelers)
			hotel := segment.GetHotel()
			assert.Equal(t, tt.travelers, hotel.Travelers)
		})
	}
}

func TestLayoverDetector_CreateHotelIntentForLayover_CheckInDate(t *testing.T) {
	detector := NewLayoverDetector()

	tests := []struct {
		name         string
		arrivalTime  time.Time
		expectedDate string
	}{
		{
			name:         "midnight arrival",
			arrivalTime:  time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
			expectedDate: "2026-03-15",
		},
		{
			name:         "noon arrival",
			arrivalTime:  time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC),
			expectedDate: "2026-03-15",
		},
		{
			name:         "late night arrival",
			arrivalTime:  time.Date(2026, 3, 15, 23, 59, 0, 0, time.UTC),
			expectedDate: "2026-03-15",
		},
		{
			name:         "year boundary",
			arrivalTime:  time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC),
			expectedDate: "2026-12-31",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layover := &DetectedLayover{
				Airport:     "JFK",
				ArrivalTime: tt.arrivalTime,
			}

			segment := detector.CreateHotelIntentForLayover(layover, 1)
			hotel := segment.GetHotel()
			assert.Equal(t, tt.expectedDate, hotel.GetCheckInDate())
		})
	}
}

func TestLayoverDetector_FormatLayoverMessage(t *testing.T) {
	detector := NewLayoverDetector()

	tests := []struct {
		name     string
		layover  *DetectedLayover
		contains string
	}{
		{
			name: "overnight layover message",
			layover: &DetectedLayover{
				Airport:     "ORD",
				IsOvernight: true,
				Duration:    14 * time.Hour,
			},
			contains: "overnight",
		},
		{
			name: "long non-overnight layover message",
			layover: &DetectedLayover{
				Airport:     "DFW",
				IsOvernight: false,
				Duration:    13 * time.Hour,
			},
			contains: "long",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := detector.FormatLayoverMessage(tt.layover)
			assert.Contains(t, msg, tt.contains)
			assert.Contains(t, msg, tt.layover.Airport)
			assert.Contains(t, msg, "Add hotel?")
		})
	}
}

func TestLayoverDetector_FormatLayoverMessage_Format(t *testing.T) {
	detector := NewLayoverDetector()

	layover := &DetectedLayover{
		Airport:     "LHR",
		IsOvernight: true,
		Duration:    15*time.Hour + 30*time.Minute,
	}

	msg := detector.FormatLayoverMessage(layover)
	assert.Contains(t, msg, "LHR")
	assert.Contains(t, msg, "15h 30m")
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{
			name:     "hours and minutes",
			duration: 5*time.Hour + 30*time.Minute,
			expected: "5h 30m",
		},
		{
			name:     "hours only",
			duration: 8 * time.Hour,
			expected: "8h",
		},
		{
			name:     "minutes only",
			duration: 45 * time.Minute,
			expected: "45m",
		},
		{
			name:     "zero duration",
			duration: 0,
			expected: "0m",
		},
		{
			name:     "exactly one hour",
			duration: 1 * time.Hour,
			expected: "1h",
		},
		{
			name:     "exactly one minute",
			duration: 1 * time.Minute,
			expected: "1m",
		},
		{
			name:     "large hours and minutes",
			duration: 24*time.Hour + 15*time.Minute,
			expected: "24h 15m",
		},
		{
			name:     "very long duration",
			duration: 48*time.Hour + 30*time.Minute,
			expected: "48h 30m",
		},
		{
			name:     "hours with zero minutes rounds down",
			duration: 2*time.Hour + 0*time.Minute,
			expected: "2h",
		},
		{
			name:     "partial hour minutes",
			duration: 30 * time.Minute,
			expected: "30m",
		},
		{
			name:     "long layover typical",
			duration: 14 * time.Hour,
			expected: "14h",
		},
		{
			name:     "long layover with minutes",
			duration: 12*time.Hour + 45*time.Minute,
			expected: "12h 45m",
		},
		{
			name:     "seconds are ignored in minutes calculation",
			duration: 1*time.Hour + 30*time.Minute + 45*time.Second,
			expected: "1h 30m",
		},
		{
			name:     "minutes only with seconds",
			duration: 45*time.Minute + 30*time.Second,
			expected: "45m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatDuration(tt.duration)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestLayoverDetector_DetectLayovers_EdgeCases(t *testing.T) {
	detector := NewLayoverDetector()

	t.Run("empty flight segments", func(t *testing.T) {
		selection := &pb.Transport{
			Details: &pb.Transport_Flight{
				Flight: &pb.Flight{
					Segments: []*pb.FlightSegment{},
				},
			},
		}
		layovers := detector.DetectLayovers(selection)
		assert.Nil(t, layovers)
	})

	t.Run("nil flight", func(t *testing.T) {
		selection := &pb.Transport{
			Details: &pb.Transport_Flight{
				Flight: nil,
			},
		}
		layovers := detector.DetectLayovers(selection)
		assert.Nil(t, layovers)
	})

	t.Run("three segments with mixed layovers", func(t *testing.T) {
		baseTime := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)

		selection := &pb.Transport{
			Details: &pb.Transport_Flight{
				Flight: &pb.Flight{
					Segments: []*pb.FlightSegment{
						{
							DepartureTime:        timestamppb.New(baseTime),
							ArrivalTime:          timestamppb.New(baseTime.Add(3 * time.Hour)),
							DepartureAirportCode: "SFO",
							ArrivalAirportCode:   "DEN",
						},
						{
							DepartureTime:        timestamppb.New(baseTime.Add(4 * time.Hour)),
							ArrivalTime:          timestamppb.New(baseTime.Add(7 * time.Hour)),
							DepartureAirportCode: "DEN",
							ArrivalAirportCode:   "ORD",
						},
						{
							DepartureTime:        timestamppb.New(baseTime.Add(22 * time.Hour)),
							ArrivalTime:          timestamppb.New(baseTime.Add(25 * time.Hour)),
							DepartureAirportCode: "ORD",
							ArrivalAirportCode:   "JFK",
						},
					},
				},
			},
		}

		layovers := detector.DetectLayovers(selection)
		assert.Len(t, layovers, 1)
		assert.Equal(t, "ORD", layovers[0].Airport)
		assert.Equal(t, 15*time.Hour, layovers[0].Duration)
	})
}
