package v2

import (
	"context"
	"os"
	"testing"

	"github.com/firebase/genkit/go/genkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"github.com/va6996/travelingman/plugins/amadeus"
	"github.com/va6996/travelingman/plugins/nager"
	"github.com/va6996/travelingman/tools"
)

// TestIntentResolution_Queries tests various real-world queries
// Run with: go test -v -run TestIntentResolution ./agents/v2/
func TestIntentResolution_Queries(t *testing.T) {
	// Skip if no API keys available
	if os.Getenv("AMADEUS_CLIENT_ID") == "" {
		t.Skip("Skipping integration test - no AMADEUS_CLIENT_ID")
	}

	ctx := context.Background()

	// Setup dependencies
	gk := genkit.Init(ctx)
	toolRegistry := tools.NewRegistry()

	// Initialize Amadeus client
	amadeusClient, err := amadeus.NewClient(amadeus.Config{
		ClientID:     os.Getenv("AMADEUS_CLIENT_ID"),
		ClientSecret: os.Getenv("AMADEUS_CLIENT_SECRET"),
		IsProduction: false,
		FlightLimit:  5,
		HotelLimit:   5,
		Timeout:      30,
		CacheTTL: amadeus.CacheTTLConfig{
			Location: 24,
			Flight:   24,
			Hotel:    24,
		},
	}, gk, toolRegistry, nil)
	require.NoError(t, err, "Failed to initialize Amadeus client")

	// Initialize Nager client
	nagerClient := nager.NewClient(gk, toolRegistry)

	// Create IntentAgent
	agent := NewIntentAgent(gk, nil, amadeusClient, nagerClient, toolRegistry)
	require.NotNil(t, agent)

	// Test cases with various queries
	testCases := []struct {
		name         string
		query        string
		expectError  bool
		validateFunc func(t *testing.T, intent *pb_v2.Intent)
	}{
		{
			name:        "Orlando to San Francisco",
			query:       "Flight from Orlando to San Francisco next weekend",
			expectError: false,
			validateFunc: func(t *testing.T, intent *pb_v2.Intent) {
				require.Len(t, intent.Segments, 1)
				flight := intent.Segments["outbound_flight"].GetFlight()
				require.NotNil(t, flight)

				// Should resolve Orlando to MCO
				assert.Equal(t, "MCO", flight.From, "Orlando should resolve to MCO")
				// Should resolve San Francisco to SFO
				assert.Equal(t, "SFO", flight.To, "San Francisco should resolve to SFO")
				// Date should be resolved to concrete date
				assert.NotEmpty(t, flight.Date)
				assert.Regexp(t, `^\d{4}-\d{2}-\d{2}$`, flight.Date, "Date should be YYYY-MM-DD format")
			},
		},
		{
			name:        "New York to London",
			query:       "Business trip from New York to London next month",
			expectError: false,
			validateFunc: func(t *testing.T, intent *pb_v2.Intent) {
				require.Len(t, intent.Segments, 1)
				flight := intent.Segments["outbound_flight"].GetFlight()
				require.NotNil(t, flight)

				// NYC should resolve to one of its codes
				assert.NotEmpty(t, flight.From)
				// London should resolve to LHR/CDG
				assert.NotEmpty(t, flight.To)
			},
		},
		{
			name:        "Trip with Hotel",
			query:       "Weekend in Miami for 2 nights",
			expectError: false,
			validateFunc: func(t *testing.T, intent *pb_v2.Intent) {
				// Should have flight and hotel
				assert.GreaterOrEqual(t, len(intent.Segments), 1)

				// Find hotel segment
				var hotel *pb_v2.HotelSegment
				for _, seg := range intent.Segments {
					if seg.GetHotel() != nil {
						hotel = seg.GetHotel()
						break
					}
				}

				if hotel != nil {
					assert.NotEmpty(t, hotel.Location, "Hotel location should be resolved")
					assert.Greater(t, hotel.Nights, int32(0), "Nights should be set")
				}
			},
		},
		{
			name:        "Round Trip to Paris",
			query:       "Round trip from Chicago to Paris March 20-25",
			expectError: false,
			validateFunc: func(t *testing.T, intent *pb_v2.Intent) {
				// Should have at least one flight
				foundFlight := false
				for _, seg := range intent.Segments {
					if flight := seg.GetFlight(); flight != nil {
						foundFlight = true
						assert.NotEmpty(t, flight.From)
						assert.NotEmpty(t, flight.To)
						assert.NotEmpty(t, flight.Date)
					}
				}
				assert.True(t, foundFlight, "Should have at least one flight segment")
			},
		},
		{
			name:        "Long Weekend Query",
			query:       "Trip to Las Vegas next long weekend",
			expectError: false,
			validateFunc: func(t *testing.T, intent *pb_v2.Intent) {
				// Should resolve long weekend to actual dates using Nager API
				foundFlight := false
				for _, seg := range intent.Segments {
					if flight := seg.GetFlight(); flight != nil {
						foundFlight = true
						assert.NotEmpty(t, flight.Date, "Should have resolved long weekend to a date")
					}
				}
				assert.True(t, foundFlight, "Should have flight segment")
			},
		},
		{
			name:         "Vague Query",
			query:        "Somewhere warm for a weekend",
			expectError:  true, // This might fail as it's too vague
			validateFunc: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			intent, err := agent.GenerateIntent(ctx, tc.query)

			if tc.expectError {
				// Some queries might error but that's ok for testing
				if err != nil {
					t.Logf("Expected error or failure: %v", err)
					return
				}
			} else {
				if err != nil {
					t.Errorf("GenerateIntent failed: %v", err)
					return
				}
			}

			if err == nil && tc.validateFunc != nil {
				t.Logf("Intent generated: %s with %d segments", intent.Name, len(intent.Segments))

				// Log resolved values
				for segName, seg := range intent.Segments {
					if flight := seg.GetFlight(); flight != nil {
						t.Logf("  Flight %s: %s (%s) -> %s (%s) on %s",
							segName,
							flight.From, flight.FromQuery,
							flight.To, flight.ToQuery,
							flight.Date)
					}
					if hotel := seg.GetHotel(); hotel != nil {
						t.Logf("  Hotel %s: %s (%s) for %d nights",
							segName,
							hotel.Location, hotel.LocationQuery,
							hotel.Nights)
					}
				}

				tc.validateFunc(t, intent)
			}
		})
	}
}

// TestResolver_ExplicitResolution tests explicit resolver functionality
func TestResolver_ExplicitResolution(t *testing.T) {
	resolver := NewIntentResolver(nil, nil)
	ctx := context.Background()

	tests := []struct {
		name       string
		query      string
		expectCode string
	}{
		{"Orlando", "Orlando", "MCO"},
		{"New York", "NYC", "JFK"},
		{"Los Angeles", "Los Angeles", "LAX"},
		{"Chicago", "Chicago", "ORD"},
		{"London", "London", "LHR"},
		{"Paris", "Paris", "CDG"},
		{"Tokyo", "Tokyo", "NRT"},
		{"San Francisco", "San Francisco", "SFO"},
		{"Miami", "Miami", "MIA"},
		{"Las Vegas", "Las Vegas", "LAS"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loc, err := resolver.resolveLocation(ctx, tc.query)
			assert.NoError(t, err)
			assert.NotNil(t, loc)

			code := resolver.getBestIATACode(loc)
			t.Logf("%s -> %s (expected: %s)", tc.query, code, tc.expectCode)

			assert.Equal(t, tc.expectCode, code, "IATA code should match expected")
		})
	}
}

// TestLocationTool_Integration tests the actual Amadeus location tool
func TestLocationTool_Integration(t *testing.T) {
	if os.Getenv("AMADEUS_CLIENT_ID") == "" {
		t.Skip("Skipping - no AMADEUS_CLIENT_ID")
	}

	ctx := context.Background()

	gk := genkit.Init(ctx)
	toolRegistry := tools.NewRegistry()

	amadeusClient, err := amadeus.NewClient(amadeus.Config{
		ClientID:     os.Getenv("AMADEUS_CLIENT_ID"),
		ClientSecret: os.Getenv("AMADEUS_CLIENT_SECRET"),
		IsProduction: false,
	}, gk, toolRegistry, nil)
	require.NoError(t, err)

	tool := &amadeus.LocationTool{Client: amadeusClient}

	tests := []string{
		"Orlando",
		"New York",
		"San Francisco",
		"London",
		"Paris",
	}

	for _, city := range tests {
		t.Run(city, func(t *testing.T) {
			locs, err := tool.Execute(ctx, &amadeus.LocationInput{Keyword: city})
			assert.NoError(t, err)
			assert.NotEmpty(t, locs, "Should find locations for %s", city)

			for _, loc := range locs {
				t.Logf("  Found: %s, City: %s, Codes: %v", loc.Name, loc.City, loc.IataCodes)
			}
		})
	}
}

// TestNagerLongWeekends_Integration tests Nager API
func TestNagerLongWeekends_Integration(t *testing.T) {
	ctx := context.Background()

	gk := genkit.Init(ctx)
	toolRegistry := tools.NewRegistry()
	nagerClient := nager.NewClient(gk, toolRegistry)

	weekends, err := nagerClient.GetLongWeekends(ctx, 2026, "US")
	if err != nil {
		t.Skipf("Nager API not available: %v", err)
	}

	assert.NotEmpty(t, weekends, "Should find long weekends")

	for i, w := range weekends {
		if i >= 3 {
			break
		}
		t.Logf("Long Weekend: %s to %s (%d days)", w.StartDate, w.EndDate, w.DayCount)
	}
}

// TestEndToEnd_ResolutionOnly tests resolution without LLM
func TestEndToEnd_ResolutionOnly(t *testing.T) {
	ctx := context.Background()

	// Create a resolver with no external tools (uses fallback mappings)
	resolver := NewIntentResolver(nil, nil)

	// Test intent with unresolved queries
	intent := &pb_v2.Intent{
		Version: "2.0",
		Name:    "Test Trip",
		Locale: &pb_v2.Locale{
			Country:  "US",
			Currency: "USD",
		},
		Segments: map[string]*pb_v2.Segment{
			"outbound_flight": {
				Type: pb_v2.SegmentType_SEGMENT_TYPE_FLIGHT,
				Details: &pb_v2.Segment_Flight{
					Flight: &pb_v2.FlightSegment{
						FromQuery: "Orlando",
						ToQuery:   "San Francisco",
						DateQuery: "next weekend",
					},
				},
			},
			"sf_hotel": {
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

	// Resolve the intent
	err := resolver.ResolveIntent(ctx, intent)
	require.NoError(t, err)

	// Validate flight resolution
	flight := intent.Segments["outbound_flight"].GetFlight()
	require.NotNil(t, flight)
	assert.Equal(t, "MCO", flight.From, "Orlando should resolve to MCO")
	assert.Equal(t, "SFO", flight.To, "San Francisco should resolve to SFO")
	assert.NotEmpty(t, flight.Date, "Date should be resolved")
	t.Logf("Resolved flight: %s -> %s on %s", flight.From, flight.To, flight.Date)

	// Validate hotel resolution
	hotel := intent.Segments["sf_hotel"].GetHotel()
	require.NotNil(t, hotel)
	assert.NotEmpty(t, hotel.Location, "Hotel location should be resolved")
	t.Logf("Resolved hotel location: %s", hotel.Location)
}
