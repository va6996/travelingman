package v2

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
)

func TestIntentResolver_resolveLocation(t *testing.T) {
	resolver := NewIntentResolver(nil, nil)

	ctx := context.Background()

	tests := []struct {
		name       string
		query      string
		expectCode string
		expectCity string
	}{
		{
			name:       "NYC",
			query:      "NYC",
			expectCode: "JFK",
			expectCity: "New York",
		},
		{
			name:       "San Francisco",
			query:      "San Francisco",
			expectCode: "SFO",
			expectCity: "San Francisco",
		},
		{
			name:       "Orlando",
			query:      "Orlando",
			expectCode: "MCO",
			expectCity: "Orlando",
		},
		{
			name:       "Paris",
			query:      "PARIS",
			expectCode: "CDG",
			expectCity: "Paris",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc, err := resolver.resolveLocation(ctx, tt.query)
			assert.NoError(t, err)
			assert.NotNil(t, loc)
			assert.Equal(t, tt.expectCity, loc.City)
			assert.Contains(t, loc.IataCodes, tt.expectCode)
		})
	}
}

func TestIntentResolver_resolveDate(t *testing.T) {
	resolver := NewIntentResolver(nil, nil)
	ctx := context.Background()

	tests := []struct {
		name        string
		query       string
		countryCode string
		expectErr   bool
	}{
		{
			name:        "today",
			query:       "today",
			countryCode: "US",
			expectErr:   false,
		},
		{
			name:        "tomorrow",
			query:       "tomorrow",
			countryCode: "US",
			expectErr:   false,
		},
		{
			name:        "next weekend",
			query:       "next weekend",
			countryCode: "US",
			expectErr:   false,
		},
		{
			name:        "concrete date",
			query:       "2026-03-15",
			countryCode: "US",
			expectErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := resolver.resolveDate(ctx, tt.query, tt.countryCode)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, date)
				// Verify it's a valid date
				_, parseErr := time.Parse("2006-01-02", date)
				assert.NoError(t, parseErr)
			}
		})
	}
}

func TestIntentResolver_ResolveIntent(t *testing.T) {
	resolver := NewIntentResolver(nil, nil)
	ctx := context.Background()

	intent := &pb_v2.Intent{
		Version: "2.0",
		Name:    "Test Trip",
		Locale: &pb_v2.Locale{
			Country:  "US",
			Currency: "USD",
		},
		Segments: map[string]*pb_v2.Segment{
			"flight1": {
				Type: pb_v2.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb_v2.Segment_Flight{
					Flight: &pb_v2.FlightSegment{
						FromQuery: "Orlando",
						ToQuery:   "San Francisco",
						DateQuery: "next weekend",
					},
				},
			},
			"hotel1": {
				Type: pb_v2.SegmentType_SEGMENT_TYPE_HOTEL,
				Details: &pb_v2.Segment_Hotel{
					Hotel: &pb_v2.HotelSegment{
						LocationQuery: "San Francisco",
						Nights:        2,
						CheckInSource: &pb_v2.HotelSegment_CheckInDate{
							CheckInDate: "2026-03-15",
						},
					},
				},
			},
		},
	}

	err := resolver.ResolveIntent(ctx, intent)
	assert.NoError(t, err)

	// Verify flight was resolved
	flight := intent.Segments["flight1"].GetFlight()
	assert.NotEmpty(t, flight.From, "From should be resolved")
	assert.NotEmpty(t, flight.To, "To should be resolved")
	assert.NotEmpty(t, flight.Date, "Date should be resolved")

	// Verify hotel was resolved
	hotel := intent.Segments["hotel1"].GetHotel()
	assert.NotEmpty(t, hotel.Location, "Location should be resolved")
}

func TestIntentResolver_getBestIATACode(t *testing.T) {
	resolver := NewIntentResolver(nil, nil)

	tests := []struct {
		name     string
		location *pb.Location
		expected string
	}{
		{
			name: "airport codes",
			location: &pb.Location{
				CityCode:  "NYC",
				IataCodes: []string{"JFK", "LGA", "EWR"},
			},
			expected: "JFK",
		},
		{
			name: "city code only",
			location: &pb.Location{
				CityCode: "LON",
			},
			expected: "LON",
		},
		{
			name:     "nil location",
			location: nil,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code := resolver.getBestIATACode(tt.location)
			assert.Equal(t, tt.expected, code)
		})
	}
}

func TestIntentResolver_cache(t *testing.T) {
	resolver := NewIntentResolver(nil, nil)
	ctx := context.Background()

	// First call should cache
	loc1, err := resolver.resolveLocation(ctx, "NYC")
	assert.NoError(t, err)

	// Second call should hit cache
	loc2, err := resolver.resolveLocation(ctx, "nyc") // lowercase to test normalization
	assert.NoError(t, err)

	// Should be same object (from cache)
	assert.Equal(t, loc1, loc2)
}

func TestIntentResolver_ClearCache(t *testing.T) {
	resolver := NewIntentResolver(nil, nil)

	// Manually add something to cache to test clearing
	resolver.cacheMu.Lock()
	resolver.locationCache["test-key"] = &pb.Location{City: "Test", CityCode: "TST"}
	resolver.cacheExpiry["test-key"] = time.Now().Add(24 * time.Hour)
	resolver.cacheMu.Unlock()

	// Verify cache has entries
	resolver.cacheMu.RLock()
	cacheLen := len(resolver.locationCache)
	resolver.cacheMu.RUnlock()
	assert.Greater(t, cacheLen, 0)

	// Clear cache
	resolver.ClearCache()

	// Verify cache is empty
	resolver.cacheMu.RLock()
	cacheLen = len(resolver.locationCache)
	resolver.cacheMu.RUnlock()
	assert.Equal(t, 0, cacheLen)
}
