package core

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/va6996/travelingman/pb"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestValidateItinerary_MissingNodes(t *testing.T) {
	ctx := context.Background()

	// Test JSON with missing start_loc node
	jsonData := `{
  "startTime": "2026-02-15T10:00:00Z",
  "endTime": "2026-02-18T10:00:00Z",
  "title": "Long Weekend in Paris",
  "description": "A romantic long weekend trip to Paris for two.",
  "graph": {
    "nodes": [
      {
        "id": "node_1",
        "location": {"iataCodes": ["PAR"]}
      }
    ],
    "edges": [
      {
        "fromId": "start_loc",
        "toId": "node_1",
        "durationSeconds": "39600",
        "transport": {
          "type": "TRANSPORT_TYPE_FLIGHT",
          "travelerCount": 2,
          "originLocation": {"iataCodes": ["SFO"]},
          "destinationLocation": {"iataCodes": ["PAR"]},
          "flight": {"departureTime": "2026-02-15T10:00:00Z"}
        }
      },
      {
        "fromId": "node_1",
        "toId": "start_loc",
        "durationSeconds": "46800",
        "transport": {
          "type": "TRANSPORT_TYPE_FLIGHT",
          "travelerCount": 2,
          "originLocation": {"iataCodes": ["PAR"]},
          "destinationLocation": {"iataCodes": ["SFO"]},
          "flight": {"departureTime": "2026-02-18T08:00:00Z"}
        }
      }
    ]
  },
  "travelers": 2,
  "journeyType": "JOURNEY_TYPE_RETURN"
}`

	var itinerary pb.Itinerary
	err := protojson.Unmarshal([]byte(jsonData), &itinerary)
	assert.NoError(t, err)

	// This should fail validation due to missing start_loc node
	err = ValidateItinerary(ctx, &itinerary)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "FromId 'start_loc' not found in nodes")
	assert.Contains(t, err.Error(), "ToId 'start_loc' not found in nodes")
}

func TestValidateItinerary_ValidGraph(t *testing.T) {
	ctx := context.Background()

	// Test JSON with all nodes properly defined
	jsonData := `{
  "startTime": "2026-02-15T10:00:00Z",
  "endTime": "2026-02-18T10:00:00Z",
  "title": "Long Weekend in Paris",
  "description": "A romantic long weekend trip to Paris for two.",
  "graph": {
    "nodes": [
      {
        "id": "start_loc",
        "location": {"iataCodes": ["SFO"]}
      },
      {
        "id": "node_1",
        "location": {"iataCodes": ["PAR"]}
      }
    ],
    "edges": [
      {
        "fromId": "start_loc",
        "toId": "node_1",
        "durationSeconds": "39600",
        "transport": {
          "type": "TRANSPORT_TYPE_FLIGHT",
          "travelerCount": 2,
          "originLocation": {"iataCodes": ["SFO"]},
          "destinationLocation": {"iataCodes": ["PAR"]},
          "flight": {"departureTime": "2026-02-15T10:00:00Z"}
        }
      },
      {
        "fromId": "node_1",
        "toId": "start_loc",
        "durationSeconds": "46800",
        "transport": {
          "type": "TRANSPORT_TYPE_FLIGHT",
          "travelerCount": 2,
          "originLocation": {"iataCodes": ["PAR"]},
          "destinationLocation": {"iataCodes": ["SFO"]},
          "flight": {"departureTime": "2026-02-18T08:00:00Z"}
        }
      }
    ]
  },
  "travelers": 2,
  "journeyType": "JOURNEY_TYPE_RETURN"
}`

	var itinerary pb.Itinerary
	err := protojson.Unmarshal([]byte(jsonData), &itinerary)
	assert.NoError(t, err)

	// This should pass validation
	err = ValidateItinerary(ctx, &itinerary)
	assert.NoError(t, err)
}
