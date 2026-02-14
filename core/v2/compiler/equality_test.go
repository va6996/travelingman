package compiler

import (
	"testing"

	pb_v1 "github.com/va6996/travelingman/pb"
	pb "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestDeepEqual(t *testing.T) {
	tests := []struct {
		name     string
		v1       *pb.VariableValue
		v2       *pb.VariableValue
		expected bool
	}{
		{
			name:     "nil values",
			v1:       nil,
			v2:       nil,
			expected: true,
		},
		{
			name: "same string values",
			v1: &pb.VariableValue{
				Type:  pb.VariableType_VAR_TYPE_STRING,
				Value: &pb.VariableValue_StringVal{StringVal: "test"},
			},
			v2: &pb.VariableValue{
				Type:  pb.VariableType_VAR_TYPE_STRING,
				Value: &pb.VariableValue_StringVal{StringVal: "test"},
			},
			expected: true,
		},
		{
			name: "different string values",
			v1: &pb.VariableValue{
				Type:  pb.VariableType_VAR_TYPE_STRING,
				Value: &pb.VariableValue_StringVal{StringVal: "test1"},
			},
			v2: &pb.VariableValue{
				Type:  pb.VariableType_VAR_TYPE_STRING,
				Value: &pb.VariableValue_StringVal{StringVal: "test2"},
			},
			expected: false,
		},
		{
			name: "same transport",
			v1: &pb.VariableValue{
				Type: pb.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb.VariableValue_TransportVal{TransportVal: &pb_v1.Transport{
					TravelerCount: 2,
					Cost:          &pb_v1.Cost{Value: 100, Currency: "USD"},
				}},
			},
			v2: &pb.VariableValue{
				Type: pb.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb.VariableValue_TransportVal{TransportVal: &pb_v1.Transport{
					TravelerCount: 2,
					Cost:          &pb_v1.Cost{Value: 100, Currency: "USD"},
				}},
			},
			expected: true,
		},
		{
			name: "different transport cost",
			v1: &pb.VariableValue{
				Type: pb.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb.VariableValue_TransportVal{TransportVal: &pb_v1.Transport{
					TravelerCount: 2,
					Cost:          &pb_v1.Cost{Value: 100, Currency: "USD"},
				}},
			},
			v2: &pb.VariableValue{
				Type: pb.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb.VariableValue_TransportVal{TransportVal: &pb_v1.Transport{
					TravelerCount: 2,
					Cost:          &pb_v1.Cost{Value: 200, Currency: "USD"},
				}},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DeepEqual(tt.v1, tt.v2)
			if result != tt.expected {
				t.Errorf("DeepEqual() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDeepCompare(t *testing.T) {
	tests := []struct {
		name          string
		v1            *pb.VariableValue
		v2            *pb.VariableValue
		expectChanges bool
		expectFields  []string
	}{
		{
			name:          "nil values - no changes",
			v1:            nil,
			v2:            nil,
			expectChanges: false,
		},
		{
			name: "same values - no changes",
			v1: &pb.VariableValue{
				Type:  pb.VariableType_VAR_TYPE_STRING,
				Value: &pb.VariableValue_StringVal{StringVal: "test"},
			},
			v2: &pb.VariableValue{
				Type:  pb.VariableType_VAR_TYPE_STRING,
				Value: &pb.VariableValue_StringVal{StringVal: "test"},
			},
			expectChanges: false,
		},
		{
			name: "different string - one change",
			v1: &pb.VariableValue{
				Type:  pb.VariableType_VAR_TYPE_STRING,
				Value: &pb.VariableValue_StringVal{StringVal: "old"},
			},
			v2: &pb.VariableValue{
				Type:  pb.VariableType_VAR_TYPE_STRING,
				Value: &pb.VariableValue_StringVal{StringVal: "new"},
			},
			expectChanges: true,
			expectFields:  []string{"value"},
		},
		{
			name: "transport cost changed",
			v1: &pb.VariableValue{
				Type: pb.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb.VariableValue_TransportVal{TransportVal: &pb_v1.Transport{
					TravelerCount: 2,
					Cost:          &pb_v1.Cost{Value: 100, Currency: "USD"},
				}},
			},
			v2: &pb.VariableValue{
				Type: pb.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb.VariableValue_TransportVal{TransportVal: &pb_v1.Transport{
					TravelerCount: 2,
					Cost:          &pb_v1.Cost{Value: 200, Currency: "USD"},
				}},
			},
			expectChanges: true,
			expectFields:  []string{"cost.value"},
		},
		{
			name: "flight departure changed",
			v1: &pb.VariableValue{
				Type: pb.VariableType_VAR_TYPE_FLIGHT,
				Value: &pb.VariableValue_FlightVal{FlightVal: &pb_v1.Flight{
					CarrierCode:   "AA",
					FlightNumber:  "123",
					DepartureTime: timestamppb.Now(),
				}},
			},
			v2: &pb.VariableValue{
				Type: pb.VariableType_VAR_TYPE_FLIGHT,
				Value: &pb.VariableValue_FlightVal{FlightVal: &pb_v1.Flight{
					CarrierCode:   "AA",
					FlightNumber:  "456",
					DepartureTime: timestamppb.Now(),
				}},
			},
			expectChanges: true,
			expectFields:  []string{"flight_number"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changes := DeepCompare(tt.v1, tt.v2)
			hasChanges := len(changes) > 0

			if hasChanges != tt.expectChanges {
				t.Errorf("DeepCompare() hasChanges = %v, want %v", hasChanges, tt.expectChanges)
			}

			if tt.expectFields != nil {
				changedFields := GetChangedFields(tt.v1, tt.v2)
				for _, field := range tt.expectFields {
					if !changedFields[field] {
						t.Errorf("Expected field %q to be in changes, got: %v", field, changedFields)
					}
				}
			}
		})
	}
}

func TestHashInputs(t *testing.T) {
	inputs1 := map[string]*pb.VariableValue{
		"origin": {Type: pb.VariableType_VAR_TYPE_STRING, Value: &pb.VariableValue_StringVal{StringVal: "SFO"}},
		"dest":   {Type: pb.VariableType_VAR_TYPE_STRING, Value: &pb.VariableValue_StringVal{StringVal: "JFK"}},
	}

	inputs2 := map[string]*pb.VariableValue{
		"dest":   {Type: pb.VariableType_VAR_TYPE_STRING, Value: &pb.VariableValue_StringVal{StringVal: "JFK"}},
		"origin": {Type: pb.VariableType_VAR_TYPE_STRING, Value: &pb.VariableValue_StringVal{StringVal: "SFO"}},
	}

	inputs3 := map[string]*pb.VariableValue{
		"origin": {Type: pb.VariableType_VAR_TYPE_STRING, Value: &pb.VariableValue_StringVal{StringVal: "LAX"}},
		"dest":   {Type: pb.VariableType_VAR_TYPE_STRING, Value: &pb.VariableValue_StringVal{StringVal: "JFK"}},
	}

	hash1 := HashInputs(inputs1)
	hash2 := HashInputs(inputs2)
	hash3 := HashInputs(inputs3)

	// Same inputs in different order should produce same hash
	if hash1 != hash2 {
		t.Errorf("HashInputs should be order-independent: %s != %s", hash1, hash2)
	}

	// Different inputs should produce different hash
	if hash1 == hash3 {
		t.Errorf("Different inputs should produce different hashes")
	}
}

func TestBuildFieldDependencyGraph(t *testing.T) {
	blocks := []*pb.Block{
		{
			Id:   "block_flight",
			Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
		},
		{
			Id:   "block_hotel",
			Type: pb.BlockType_BLOCK_TYPE_SEARCH_HOTEL,
			Inputs: map[string]*pb.Argument{
				"check_in": {Value: &pb.Argument_Reference{Reference: &pb.Reference{Ref: "block_flight.selection.arrival_time"}}},
				"city":     {Value: &pb.Argument_Reference{Reference: &pb.Reference{Ref: "block_flight.selection.destination_location.city"}}},
			},
		},
		{
			Id:   "block_calculate",
			Type: pb.BlockType_BLOCK_TYPE_CALCULATE,
			Inputs: map[string]*pb.Argument{
				"flight_cost": {Value: &pb.Argument_Reference{Reference: &pb.Reference{Ref: "block_flight.selection.cost.value"}}},
				"hotel_cost":  {Value: &pb.Argument_Reference{Reference: &pb.Reference{Ref: "block_hotel.selection.cost.value"}}},
			},
		},
	}

	graph := BuildFieldDependencyGraph(blocks)

	// block_flight should have block_hotel and block_calculate as dependents
	if deps, ok := graph["block_flight"]; ok {
		if len(deps["block_hotel"]) != 2 {
			t.Errorf("block_hotel should depend on 2 fields from block_flight, got %d", len(deps["block_hotel"]))
		}
		if len(deps["block_calculate"]) != 1 {
			t.Errorf("block_calculate should depend on 1 field from block_flight, got %d", len(deps["block_calculate"]))
		}
	} else {
		t.Error("block_flight should be in dependency graph")
	}

	// block_hotel should have block_calculate as dependent
	if deps, ok := graph["block_hotel"]; ok {
		if len(deps["block_calculate"]) != 1 {
			t.Errorf("block_calculate should depend on 1 field from block_hotel, got %d", len(deps["block_calculate"]))
		}
	} else {
		t.Error("block_hotel should be in dependency graph")
	}
}

func TestFieldsOverlap(t *testing.T) {
	tests := []struct {
		name        string
		changed     map[string]bool
		deps        []string
		expectMatch bool
	}{
		{
			name:        "exact match",
			changed:     map[string]bool{"cost.value": true},
			deps:        []string{"cost.value"},
			expectMatch: true,
		},
		{
			name:        "no overlap",
			changed:     map[string]bool{"cost.value": true},
			deps:        []string{"arrival_time"},
			expectMatch: false,
		},
		{
			name:        "parent changed, child dep",
			changed:     map[string]bool{"cost": true},
			deps:        []string{"cost.value"},
			expectMatch: true,
		},
		{
			name:        "child changed, parent dep",
			changed:     map[string]bool{"cost.value": true},
			deps:        []string{"cost"},
			expectMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FieldsOverlap(tt.changed, tt.deps)
			if result != tt.expectMatch {
				t.Errorf("FieldsOverlap() = %v, want %v", result, tt.expectMatch)
			}
		})
	}
}
