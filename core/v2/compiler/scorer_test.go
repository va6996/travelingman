package compiler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
)

func TestNewScorer(t *testing.T) {
	scorer := NewScorer()
	assert.NotNil(t, scorer)
	assert.Equal(t, 0.5, scorer.priceWeight)
	assert.Equal(t, 0.3, scorer.durationWeight)
	assert.Equal(t, 0.2, scorer.comfortWeight)
}

func TestNewScorerWithWeights(t *testing.T) {
	tests := []struct {
		name            string
		price           float64
		duration        float64
		comfort         float64
		expectedPrice   float64
		expectedDur     float64
		expectedComfort float64
	}{
		{
			name:            "custom weights",
			price:           0.6,
			duration:        0.3,
			comfort:         0.1,
			expectedPrice:   0.6,
			expectedDur:     0.3,
			expectedComfort: 0.1,
		},
		{
			name:            "zero weights",
			price:           0,
			duration:        0,
			comfort:         0,
			expectedPrice:   0,
			expectedDur:     0,
			expectedComfort: 0,
		},
		{
			name:            "equal weights",
			price:           0.33,
			duration:        0.33,
			comfort:         0.34,
			expectedPrice:   0.33,
			expectedDur:     0.33,
			expectedComfort: 0.34,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorerWithWeights(tt.price, tt.duration, tt.comfort)
			assert.Equal(t, tt.expectedPrice, scorer.priceWeight)
			assert.Equal(t, tt.expectedDur, scorer.durationWeight)
			assert.Equal(t, tt.expectedComfort, scorer.comfortWeight)
		})
	}
}

func TestGetMaxPrice(t *testing.T) {
	tests := []struct {
		name     string
		options  []*pb.Transport
		expected float64
	}{
		{
			name:     "empty options",
			options:  []*pb.Transport{},
			expected: 0,
		},
		{
			name:     "nil options",
			options:  nil,
			expected: 0,
		},
		{
			name: "single option with cost",
			options: []*pb.Transport{
				{Cost: &pb.Cost{Value: 100.0}},
			},
			expected: 100.0,
		},
		{
			name: "single option without cost",
			options: []*pb.Transport{
				{Cost: nil},
			},
			expected: 0,
		},
		{
			name: "multiple options with varying costs",
			options: []*pb.Transport{
				{Cost: &pb.Cost{Value: 100.0}},
				{Cost: &pb.Cost{Value: 500.0}},
				{Cost: &pb.Cost{Value: 250.0}},
			},
			expected: 500.0,
		},
		{
			name: "mixed options some without cost",
			options: []*pb.Transport{
				{Cost: nil},
				{Cost: &pb.Cost{Value: 300.0}},
				{Cost: nil},
				{Cost: &pb.Cost{Value: 150.0}},
			},
			expected: 300.0,
		},
		{
			name: "zero cost option",
			options: []*pb.Transport{
				{Cost: &pb.Cost{Value: 0}},
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorer()
			result := scorer.getMaxPrice(tt.options)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetMaxDuration(t *testing.T) {
	tests := []struct {
		name     string
		options  []*pb.Transport
		expected float64
	}{
		{
			name:     "empty options",
			options:  []*pb.Transport{},
			expected: 0,
		},
		{
			name:     "nil options",
			options:  nil,
			expected: 0,
		},
		{
			name: "single flight with one segment",
			options: []*pb.Transport{
				{
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}},
						},
					},
				},
			},
			expected: 1.0,
		},
		{
			name: "single flight with multiple segments",
			options: []*pb.Transport{
				{
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}, {}, {}},
						},
					},
				},
			},
			expected: 3.0,
		},
		{
			name: "transport without flight",
			options: []*pb.Transport{
				{Details: nil},
			},
			expected: 0,
		},
		{
			name: "multiple flights varying segments",
			options: []*pb.Transport{
				{
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}},
						},
					},
				},
				{
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}, {}, {}, {}},
						},
					},
				},
				{
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}, {}},
						},
					},
				},
			},
			expected: 4.0,
		},
		{
			name: "flight with no segments",
			options: []*pb.Transport{
				{
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{},
						},
					},
				},
			},
			expected: 0,
		},
		{
			name: "mixed transport types",
			options: []*pb.Transport{
				{
					Details: &pb.Transport_Train{
						Train: &pb.Train{},
					},
				},
				{
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}, {}},
						},
					},
				},
			},
			expected: 2.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorer()
			result := scorer.getMaxDuration(tt.options)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestScoreTransport(t *testing.T) {
	tests := []struct {
		name        string
		transport   *pb.Transport
		preferences *pb_v2.Preferences
		maxPrice    float64
		maxDuration float64
	}{
		{
			name:        "nil transport returns zero",
			transport:   nil,
			preferences: nil,
			maxPrice:    1000,
			maxDuration: 3,
		},
		{
			name: "transport with cost within budget",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
			},
			maxPrice:    500,
			maxDuration: 2,
		},
		{
			name: "transport with cost over budget",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 1500.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
			},
			maxPrice:    2000,
			maxDuration: 2,
		},
		{
			name: "transport without cost",
			transport: &pb.Transport{
				Cost: nil,
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
			},
			maxPrice:    500,
			maxDuration: 2,
		},
		{
			name: "nil preferences",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}, {}},
					},
				},
			},
			preferences: nil,
			maxPrice:    500,
			maxDuration: 3,
		},
		{
			name: "zero budget",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 0,
			},
			maxPrice:    500,
			maxDuration: 2,
		},
		{
			name: "direct only preference with direct flight",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
				Filters: &pb_v2.Filters{
					Flight: &pb_v2.FlightFilters{
						DirectOnly: true,
					},
				},
			},
			maxPrice:    500,
			maxDuration: 2,
		},
		{
			name: "direct only preference with connecting flight",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}, {}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
				Filters: &pb_v2.Filters{
					Flight: &pb_v2.FlightFilters{
						DirectOnly: true,
					},
				},
			},
			maxPrice:    500,
			maxDuration: 3,
		},
		{
			name: "max layovers preference within limit",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}, {}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
				Filters: &pb_v2.Filters{
					Flight: &pb_v2.FlightFilters{
						MaxLayovers: 2,
					},
				},
			},
			maxPrice:    500,
			maxDuration: 3,
		},
		{
			name: "max layovers preference exceeded",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}, {}, {}, {}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
				Filters: &pb_v2.Filters{
					Flight: &pb_v2.FlightFilters{
						MaxLayovers: 1,
					},
				},
			},
			maxPrice:    500,
			maxDuration: 5,
		},
		{
			name: "zero max duration",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
			},
			maxPrice:    500,
			maxDuration: 0,
		},
		{
			name: "transport without flight details",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Train{
					Train: &pb.Train{},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
			},
			maxPrice:    500,
			maxDuration: 2,
		},
		{
			name: "filters nil flight filters",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}, {}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
				Filters: &pb_v2.Filters{
					Flight: nil,
				},
			},
			maxPrice:    500,
			maxDuration: 3,
		},
		{
			name: "filters nil",
			transport: &pb.Transport{
				Cost: &pb.Cost{Value: 200.0},
				Details: &pb.Transport_Flight{
					Flight: &pb.Flight{
						Segments: []*pb.FlightSegment{{}},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget:  1000,
				Filters: nil,
			},
			maxPrice:    500,
			maxDuration: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorer()
			result := scorer.scoreTransport(tt.transport, tt.preferences, tt.maxPrice, tt.maxDuration)
			assert.GreaterOrEqual(t, result, 0.0)
		})
	}
}

func TestScoreTransportOptions(t *testing.T) {
	tests := []struct {
		name             string
		options          []*pb.Transport
		preferences      *pb_v2.Preferences
		expectedLen      int
		expectNil        bool
		checkRecommended bool
	}{
		{
			name:        "empty options returns nil",
			options:     []*pb.Transport{},
			preferences: nil,
			expectNil:   true,
		},
		{
			name:        "nil options returns nil",
			options:     nil,
			preferences: nil,
			expectNil:   true,
		},
		{
			name: "single option gets recommended",
			options: []*pb.Transport{
				{
					Cost: &pb.Cost{Value: 100.0},
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}},
						},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			expectedLen:      1,
			checkRecommended: true,
		},
		{
			name: "multiple options marks best as recommended",
			options: []*pb.Transport{
				{
					Cost: &pb.Cost{Value: 400.0},
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}, {}},
						},
					},
				},
				{
					Cost: &pb.Cost{Value: 200.0},
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}},
						},
					},
				},
				{
					Cost: &pb.Cost{Value: 600.0},
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}, {}, {}},
						},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
			},
			expectedLen:      3,
			checkRecommended: true,
		},
		{
			name: "all options with same score",
			options: []*pb.Transport{
				{
					Cost: &pb.Cost{Value: 100.0},
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}},
						},
					},
				},
				{
					Cost: &pb.Cost{Value: 100.0},
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}},
						},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			expectedLen:      2,
			checkRecommended: true,
		},
		{
			name: "options with nil cost",
			options: []*pb.Transport{
				{
					Cost: nil,
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}},
						},
					},
				},
				{
					Cost: &pb.Cost{Value: 100.0},
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}},
						},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			expectedLen:      2,
			checkRecommended: true,
		},
		{
			name: "options with preferences with filters",
			options: []*pb.Transport{
				{
					Cost: &pb.Cost{Value: 200.0},
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}},
						},
					},
				},
				{
					Cost: &pb.Cost{Value: 150.0},
					Details: &pb.Transport_Flight{
						Flight: &pb.Flight{
							Segments: []*pb.FlightSegment{{}, {}},
						},
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
				Filters: &pb_v2.Filters{
					Flight: &pb_v2.FlightFilters{
						DirectOnly: true,
					},
				},
			},
			expectedLen:      2,
			checkRecommended: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorer()
			result := scorer.ScoreTransportOptions(tt.options, tt.preferences)

			if tt.expectNil {
				assert.Nil(t, result)
				return
			}

			assert.Len(t, result, tt.expectedLen)

			if tt.checkRecommended {
				recommendedCount := 0
				for _, opt := range result {
					if opt.IsRecommended {
						recommendedCount++
					}
				}
				assert.Equal(t, 1, recommendedCount, "exactly one option should be recommended")
			}

			for i, opt := range result {
				assert.Equal(t, i, opt.Index)
				assert.NotNil(t, opt.Option)
			}
		})
	}
}

func TestGetMaxAccommodationPrice(t *testing.T) {
	tests := []struct {
		name     string
		options  []*pb.Accommodation
		expected float64
	}{
		{
			name:     "empty options",
			options:  []*pb.Accommodation{},
			expected: 0,
		},
		{
			name:     "nil options",
			options:  nil,
			expected: 0,
		},
		{
			name: "single option with cost",
			options: []*pb.Accommodation{
				{Cost: &pb.Cost{Value: 200.0}},
			},
			expected: 200.0,
		},
		{
			name: "single option without cost",
			options: []*pb.Accommodation{
				{Cost: nil},
			},
			expected: 0,
		},
		{
			name: "multiple options varying costs",
			options: []*pb.Accommodation{
				{Cost: &pb.Cost{Value: 100.0}},
				{Cost: &pb.Cost{Value: 400.0}},
				{Cost: &pb.Cost{Value: 250.0}},
			},
			expected: 400.0,
		},
		{
			name: "mixed options some without cost",
			options: []*pb.Accommodation{
				{Cost: nil},
				{Cost: &pb.Cost{Value: 300.0}},
				{Cost: nil},
			},
			expected: 300.0,
		},
		{
			name: "all options without cost",
			options: []*pb.Accommodation{
				{Cost: nil},
				{Cost: nil},
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorer()
			result := scorer.getMaxAccommodationPrice(tt.options)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestScoreAccommodation(t *testing.T) {
	tests := []struct {
		name        string
		accom       *pb.Accommodation
		preferences *pb_v2.Preferences
		maxPrice    float64
	}{
		{
			name:        "nil accommodation returns zero",
			accom:       nil,
			preferences: nil,
			maxPrice:    500,
		},
		{
			name: "accommodation with cost within budget",
			accom: &pb.Accommodation{
				Cost: &pb.Cost{Value: 150.0},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			maxPrice: 300,
		},
		{
			name: "accommodation with cost over budget",
			accom: &pb.Accommodation{
				Cost: &pb.Cost{Value: 600.0},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			maxPrice: 700,
		},
		{
			name: "accommodation without cost",
			accom: &pb.Accommodation{
				Cost: nil,
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			maxPrice: 300,
		},
		{
			name: "nil preferences",
			accom: &pb.Accommodation{
				Cost: &pb.Cost{Value: 150.0},
			},
			preferences: nil,
			maxPrice:    300,
		},
		{
			name: "zero budget",
			accom: &pb.Accommodation{
				Cost: &pb.Cost{Value: 150.0},
			},
			preferences: &pb_v2.Preferences{
				Budget: 0,
			},
			maxPrice: 300,
		},
		{
			name: "min rating preference met",
			accom: &pb.Accommodation{
				Cost: &pb.Cost{Value: 150.0},
				Preferences: &pb.AccommodationPreferences{
					Rating: 4,
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
				Filters: &pb_v2.Filters{
					Hotel: &pb_v2.HotelFilters{
						MinRating: 3,
					},
				},
			},
			maxPrice: 300,
		},
		{
			name: "min rating preference not met",
			accom: &pb.Accommodation{
				Cost: &pb.Cost{Value: 150.0},
				Preferences: &pb.AccommodationPreferences{
					Rating: 2,
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
				Filters: &pb_v2.Filters{
					Hotel: &pb_v2.HotelFilters{
						MinRating: 4,
					},
				},
			},
			maxPrice: 300,
		},
		{
			name: "zero min rating preference",
			accom: &pb.Accommodation{
				Cost: &pb.Cost{Value: 150.0},
				Preferences: &pb.AccommodationPreferences{
					Rating: 3,
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
				Filters: &pb_v2.Filters{
					Hotel: &pb_v2.HotelFilters{
						MinRating: 0,
					},
				},
			},
			maxPrice: 300,
		},
		{
			name: "accommodation without preferences field",
			accom: &pb.Accommodation{
				Cost:        &pb.Cost{Value: 150.0},
				Preferences: nil,
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
				Filters: &pb_v2.Filters{
					Hotel: &pb_v2.HotelFilters{
						MinRating: 3,
					},
				},
			},
			maxPrice: 300,
		},
		{
			name: "filters nil hotel filters",
			accom: &pb.Accommodation{
				Cost: &pb.Cost{Value: 150.0},
				Preferences: &pb.AccommodationPreferences{
					Rating: 3,
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
				Filters: &pb_v2.Filters{
					Hotel: nil,
				},
			},
			maxPrice: 300,
		},
		{
			name: "nil filters",
			accom: &pb.Accommodation{
				Cost: &pb.Cost{Value: 150.0},
				Preferences: &pb.AccommodationPreferences{
					Rating: 3,
				},
			},
			preferences: &pb_v2.Preferences{
				Budget:  500,
				Filters: nil,
			},
			maxPrice: 300,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorer()
			result := scorer.scoreAccommodation(tt.accom, tt.preferences, tt.maxPrice)
			assert.GreaterOrEqual(t, result, 0.0)
		})
	}
}

func TestScoreAccommodationOptions(t *testing.T) {
	tests := []struct {
		name             string
		options          []*pb.Accommodation
		preferences      *pb_v2.Preferences
		expectedLen      int
		expectNil        bool
		checkRecommended bool
	}{
		{
			name:        "empty options returns nil",
			options:     []*pb.Accommodation{},
			preferences: nil,
			expectNil:   true,
		},
		{
			name:        "nil options returns nil",
			options:     nil,
			preferences: nil,
			expectNil:   true,
		},
		{
			name: "single option gets recommended",
			options: []*pb.Accommodation{
				{Cost: &pb.Cost{Value: 100.0}},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			expectedLen:      1,
			checkRecommended: true,
		},
		{
			name: "multiple options marks best as recommended",
			options: []*pb.Accommodation{
				{Cost: &pb.Cost{Value: 300.0}},
				{Cost: &pb.Cost{Value: 150.0}},
				{Cost: &pb.Cost{Value: 400.0}},
			},
			preferences: &pb_v2.Preferences{
				Budget: 1000,
			},
			expectedLen:      3,
			checkRecommended: true,
		},
		{
			name: "options with same score",
			options: []*pb.Accommodation{
				{Cost: &pb.Cost{Value: 100.0}},
				{Cost: &pb.Cost{Value: 100.0}},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			expectedLen:      2,
			checkRecommended: true,
		},
		{
			name: "options with nil cost",
			options: []*pb.Accommodation{
				{Cost: nil},
				{Cost: &pb.Cost{Value: 100.0}},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			expectedLen:      2,
			checkRecommended: true,
		},
		{
			name: "options with rating preferences",
			options: []*pb.Accommodation{
				{
					Cost: &pb.Cost{Value: 200.0},
					Preferences: &pb.AccommodationPreferences{
						Rating: 5,
					},
				},
				{
					Cost: &pb.Cost{Value: 150.0},
					Preferences: &pb.AccommodationPreferences{
						Rating: 3,
					},
				},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
				Filters: &pb_v2.Filters{
					Hotel: &pb_v2.HotelFilters{
						MinRating: 4,
					},
				},
			},
			expectedLen:      2,
			checkRecommended: true,
		},
		{
			name: "zero score options",
			options: []*pb.Accommodation{
				{Cost: nil},
				{Cost: nil},
			},
			preferences: &pb_v2.Preferences{
				Budget: 500,
			},
			expectedLen:      2,
			checkRecommended: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorer()
			result := scorer.ScoreAccommodationOptions(tt.options, tt.preferences)

			if tt.expectNil {
				assert.Nil(t, result)
				return
			}

			assert.Len(t, result, tt.expectedLen)

			if tt.checkRecommended {
				recommendedCount := 0
				for _, opt := range result {
					if opt.IsRecommended {
						recommendedCount++
					}
				}
				assert.Equal(t, 1, recommendedCount, "exactly one option should be recommended")
			}

			for i, opt := range result {
				assert.Equal(t, i, opt.Index)
				assert.NotNil(t, opt.Option)
			}
		})
	}
}

func TestSelectBest(t *testing.T) {
	tests := []struct {
		name         string
		scored       []*ScoredOption
		expectNil    bool
		expectedVal  interface{}
		checkIsFirst bool
	}{
		{
			name:      "nil scored returns nil",
			scored:    nil,
			expectNil: true,
		},
		{
			name:      "empty scored returns nil",
			scored:    []*ScoredOption{},
			expectNil: true,
		},
		{
			name: "returns recommended option",
			scored: []*ScoredOption{
				{Option: "option1", IsRecommended: false, Index: 0},
				{Option: "option2", IsRecommended: true, Index: 1},
				{Option: "option3", IsRecommended: false, Index: 2},
			},
			expectedVal: "option2",
		},
		{
			name: "no recommended returns first",
			scored: []*ScoredOption{
				{Option: "option1", IsRecommended: false, Index: 0},
				{Option: "option2", IsRecommended: false, Index: 1},
			},
			expectedVal: "option1",
		},
		{
			name: "single option returns it",
			scored: []*ScoredOption{
				{Option: "onlyOption", IsRecommended: true, Index: 0},
			},
			expectedVal: "onlyOption",
		},
		{
			name: "returns transport object",
			scored: []*ScoredOption{
				{
					Option:        &pb.Transport{Id: 1},
					IsRecommended: true,
					Index:         0,
				},
			},
			expectedVal: &pb.Transport{Id: 1},
		},
		{
			name: "returns accommodation object",
			scored: []*ScoredOption{
				{
					Option:        &pb.Accommodation{Id: 2},
					IsRecommended: true,
					Index:         0,
				},
			},
			expectedVal: &pb.Accommodation{Id: 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorer()
			result := scorer.SelectBest(tt.scored)

			if tt.expectNil {
				assert.Nil(t, result)
				return
			}

			assert.Equal(t, tt.expectedVal, result)
		})
	}
}

func TestSelectBestIndex(t *testing.T) {
	tests := []struct {
		name          string
		scored        []*ScoredOption
		expectedIndex int
	}{
		{
			name:          "nil scored returns -1",
			scored:        nil,
			expectedIndex: -1,
		},
		{
			name:          "empty scored returns -1",
			scored:        []*ScoredOption{},
			expectedIndex: -1,
		},
		{
			name: "returns recommended index",
			scored: []*ScoredOption{
				{Option: "option1", IsRecommended: false, Index: 0},
				{Option: "option2", IsRecommended: true, Index: 1},
				{Option: "option3", IsRecommended: false, Index: 2},
			},
			expectedIndex: 1,
		},
		{
			name: "no recommended returns first index",
			scored: []*ScoredOption{
				{Option: "option1", IsRecommended: false, Index: 0},
				{Option: "option2", IsRecommended: false, Index: 1},
			},
			expectedIndex: 0,
		},
		{
			name: "single option returns its index",
			scored: []*ScoredOption{
				{Option: "onlyOption", IsRecommended: true, Index: 0},
			},
			expectedIndex: 0,
		},
		{
			name: "returns correct index for middle option",
			scored: []*ScoredOption{
				{Option: "option1", IsRecommended: false, Index: 0},
				{Option: "option2", IsRecommended: false, Index: 1},
				{Option: "option3", IsRecommended: true, Index: 2},
				{Option: "option4", IsRecommended: false, Index: 3},
			},
			expectedIndex: 2,
		},
		{
			name: "index does not match position",
			scored: []*ScoredOption{
				{Option: "option1", IsRecommended: false, Index: 10},
				{Option: "option2", IsRecommended: true, Index: 20},
			},
			expectedIndex: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorer := NewScorer()
			result := scorer.SelectBestIndex(tt.scored)
			assert.Equal(t, tt.expectedIndex, result)
		})
	}
}

func TestScoredOption_Structure(t *testing.T) {
	transport := &pb.Transport{Id: 123}
	option := &ScoredOption{
		Option:        transport,
		Score:         0.85,
		Index:         2,
		IsRecommended: true,
	}

	assert.Equal(t, transport, option.Option)
	assert.Equal(t, 0.85, option.Score)
	assert.Equal(t, 2, option.Index)
	assert.True(t, option.IsRecommended)
}

func TestScorer_Integration(t *testing.T) {
	scorer := NewScorer()

	transportOptions := []*pb.Transport{
		{
			Cost: &pb.Cost{Value: 200.0},
			Details: &pb.Transport_Flight{
				Flight: &pb.Flight{
					Segments: []*pb.FlightSegment{{}},
				},
			},
		},
		{
			Cost: &pb.Cost{Value: 150.0},
			Details: &pb.Transport_Flight{
				Flight: &pb.Flight{
					Segments: []*pb.FlightSegment{{}},
				},
			},
		},
		{
			Cost: &pb.Cost{Value: 300.0},
			Details: &pb.Transport_Flight{
				Flight: &pb.Flight{
					Segments: []*pb.FlightSegment{{}, {}},
				},
			},
		},
	}

	preferences := &pb_v2.Preferences{
		Budget: 500,
		Filters: &pb_v2.Filters{
			Flight: &pb_v2.FlightFilters{
				DirectOnly: false,
			},
		},
	}

	scored := scorer.ScoreTransportOptions(transportOptions, preferences)
	assert.Len(t, scored, 3)

	best := scorer.SelectBest(scored)
	assert.NotNil(t, best)

	bestIdx := scorer.SelectBestIndex(scored)
	assert.GreaterOrEqual(t, bestIdx, 0)

	for _, opt := range scored {
		if opt.IsRecommended {
			assert.Equal(t, best, opt.Option)
			assert.Equal(t, bestIdx, opt.Index)
		}
	}
}

func TestScorer_AccommodationIntegration(t *testing.T) {
	scorer := NewScorer()

	accomOptions := []*pb.Accommodation{
		{
			Cost: &pb.Cost{Value: 150.0},
			Preferences: &pb.AccommodationPreferences{
				Rating: 4,
			},
		},
		{
			Cost: &pb.Cost{Value: 100.0},
			Preferences: &pb.AccommodationPreferences{
				Rating: 3,
			},
		},
		{
			Cost: &pb.Cost{Value: 200.0},
			Preferences: &pb.AccommodationPreferences{
				Rating: 5,
			},
		},
	}

	preferences := &pb_v2.Preferences{
		Budget: 300,
		Filters: &pb_v2.Filters{
			Hotel: &pb_v2.HotelFilters{
				MinRating: 3,
			},
		},
	}

	scored := scorer.ScoreAccommodationOptions(accomOptions, preferences)
	assert.Len(t, scored, 3)

	best := scorer.SelectBest(scored)
	assert.NotNil(t, best)

	bestIdx := scorer.SelectBestIndex(scored)
	assert.GreaterOrEqual(t, bestIdx, 0)
}

func TestScorer_CustomWeights(t *testing.T) {
	scorer := NewScorerWithWeights(0.7, 0.2, 0.1)

	options := []*pb.Transport{
		{
			Cost: &pb.Cost{Value: 100.0},
			Details: &pb.Transport_Flight{
				Flight: &pb.Flight{
					Segments: []*pb.FlightSegment{{}, {}},
				},
			},
		},
		{
			Cost: &pb.Cost{Value: 200.0},
			Details: &pb.Transport_Flight{
				Flight: &pb.Flight{
					Segments: []*pb.FlightSegment{{}},
				},
			},
		},
	}

	preferences := &pb_v2.Preferences{
		Budget: 500,
	}

	scored := scorer.ScoreTransportOptions(options, preferences)
	assert.Len(t, scored, 2)

	recommendedCount := 0
	for _, opt := range scored {
		if opt.IsRecommended {
			recommendedCount++
		}
	}
	assert.Equal(t, 1, recommendedCount)
}

func TestScorer_AllZeroScores(t *testing.T) {
	scorer := NewScorer()

	options := []*pb.Transport{
		{Cost: nil, Details: nil},
		{Cost: nil, Details: nil},
		{Cost: nil, Details: nil},
	}

	preferences := &pb_v2.Preferences{
		Budget: 500,
	}

	scored := scorer.ScoreTransportOptions(options, preferences)
	assert.Len(t, scored, 3)

	recommendedCount := 0
	for _, opt := range scored {
		if opt.IsRecommended {
			recommendedCount++
		}
	}
	assert.Equal(t, 1, recommendedCount, "first option should be recommended when all scores are zero")
}
