package differ

import (
	"testing"

	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestNew(t *testing.T) {
	d := New()
	if d == nil {
		t.Error("New() returned nil")
	}
}

func TestDiffer_Compare(t *testing.T) {
	tests := []struct {
		name           string
		ctxA           *pb_v2.ExecutionContext
		ctxB           *pb_v2.ExecutionContext
		expectedDiffs  int
		expectedTypes  map[string]string
		expectedFields map[string][]string
	}{
		{
			name: "both empty contexts",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{},
			},
			expectedDiffs: 0,
		},
		{
			name: "nil variables in both contexts",
			ctxA: &pb_v2.ExecutionContext{
				Variables: nil,
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: nil,
			},
			expectedDiffs: 0,
		},
		{
			name: "added variable",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"flight": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "AA123",
						},
					},
				},
			},
			expectedDiffs: 1,
			expectedTypes: map[string]string{"flight": "ADDED"},
		},
		{
			name: "removed variable",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"hotel": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "Marriott",
						},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{},
			},
			expectedDiffs: 1,
			expectedTypes: map[string]string{"hotel": "REMOVED"},
		},
		{
			name: "modified string variable",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"destination": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "NYC",
						},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"destination": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "LAX",
						},
					},
				},
			},
			expectedDiffs: 1,
			expectedTypes: map[string]string{"destination": "MODIFIED"},
		},
		{
			name: "unchanged variable - no diff",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"origin": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "SFO",
						},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"origin": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "SFO",
						},
					},
				},
			},
			expectedDiffs: 0,
		},
		{
			name: "added, modified, and removed variables",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"removed": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "old",
						},
					},
					"modified": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "before",
						},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"modified": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "after",
						},
					},
					"added": {
						Type: pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{
							StringVal: "new",
						},
					},
				},
			},
			expectedDiffs: 3,
			expectedTypes: map[string]string{
				"added":    "ADDED",
				"modified": "MODIFIED",
				"removed":  "REMOVED",
			},
		},
		{
			name: "modified transport variable",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"transport": {
						Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
						Value: &pb_v2.VariableValue_TransportVal{
							TransportVal: &pb.Transport{
								TravelerCount: 2,
								Cost:          &pb.Cost{Value: 100, Currency: "USD"},
							},
						},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"transport": {
						Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
						Value: &pb_v2.VariableValue_TransportVal{
							TransportVal: &pb.Transport{
								TravelerCount: 2,
								Cost:          &pb.Cost{Value: 200, Currency: "USD"},
							},
						},
					},
				},
			},
			expectedDiffs: 1,
			expectedTypes: map[string]string{"transport": "MODIFIED"},
		},
		{
			name: "modified accommodation variable",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"hotel": {
						Type: pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
						Value: &pb_v2.VariableValue_AccommodationVal{
							AccommodationVal: &pb.Accommodation{
								Name:          "Hotel A",
								TravelerCount: 2,
							},
						},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"hotel": {
						Type: pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
						Value: &pb_v2.VariableValue_AccommodationVal{
							AccommodationVal: &pb.Accommodation{
								Name:          "Hotel B",
								TravelerCount: 2,
							},
						},
					},
				},
			},
			expectedDiffs: 1,
			expectedTypes: map[string]string{"hotel": "MODIFIED"},
		},
		{
			name: "unchanged transport - no diff",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"transport": {
						Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
						Value: &pb_v2.VariableValue_TransportVal{
							TransportVal: &pb.Transport{
								TravelerCount: 2,
								Cost:          &pb.Cost{Value: 100, Currency: "USD"},
							},
						},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"transport": {
						Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
						Value: &pb_v2.VariableValue_TransportVal{
							TransportVal: &pb.Transport{
								TravelerCount: 2,
								Cost:          &pb.Cost{Value: 100, Currency: "USD"},
							},
						},
					},
				},
			},
			expectedDiffs: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New()
			diffs, err := d.Compare(tt.ctxA, tt.ctxB)
			if err != nil {
				t.Errorf("Compare() returned error: %v", err)
				return
			}

			if len(diffs) != tt.expectedDiffs {
				t.Errorf("Compare() returned %d diffs, expected %d", len(diffs), tt.expectedDiffs)
			}

			if tt.expectedTypes != nil {
				for _, diff := range diffs {
					expectedType, ok := tt.expectedTypes[diff.NodeId]
					if !ok {
						t.Errorf("Unexpected diff for node %s", diff.NodeId)
						continue
					}
					if diff.ChangeType != expectedType {
						t.Errorf("Node %s: expected change type %s, got %s", diff.NodeId, expectedType, diff.ChangeType)
					}
				}
			}
		})
	}
}

func TestDiffer_Compare_EmptyContext(t *testing.T) {
	d := New()

	diffs, err := d.Compare(&pb_v2.ExecutionContext{}, &pb_v2.ExecutionContext{})
	if err != nil {
		t.Errorf("Compare() returned error: %v", err)
	}
	if diffs == nil {
		t.Error("Compare() should return non-nil slice")
	}
	if len(diffs) != 0 {
		t.Errorf("Compare() with empty contexts should return 0 diffs, got %d", len(diffs))
	}
}

func TestDiffer_compareValues(t *testing.T) {
	d := &Differ{}

	tests := []struct {
		name        string
		valA        *pb_v2.VariableValue
		valB        *pb_v2.VariableValue
		expectDiffs bool
		expectPath  string
	}{
		{
			name: "different types",
			valA: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{
					StringVal: "test",
				},
			},
			valB: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_INT,
				Value: &pb_v2.VariableValue_IntVal{
					IntVal: 42,
				},
			},
			expectDiffs: true,
			expectPath:  "type",
		},
		{
			name: "same type different string values",
			valA: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{
					StringVal: "old",
				},
			},
			valB: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{
					StringVal: "new",
				},
			},
			expectDiffs: true,
			expectPath:  "value",
		},
		{
			name: "transport type - different values",
			valA: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb_v2.VariableValue_TransportVal{
					TransportVal: &pb.Transport{
						TravelerCount: 1,
					},
				},
			},
			valB: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb_v2.VariableValue_TransportVal{
					TransportVal: &pb.Transport{
						TravelerCount: 2,
					},
				},
			},
			expectDiffs: true,
		},
		{
			name: "accommodation type - different values",
			valA: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
				Value: &pb_v2.VariableValue_AccommodationVal{
					AccommodationVal: &pb.Accommodation{
						Name: "Hotel A",
					},
				},
			},
			valB: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
				Value: &pb_v2.VariableValue_AccommodationVal{
					AccommodationVal: &pb.Accommodation{
						Name: "Hotel B",
					},
				},
			},
			expectDiffs: true,
		},
		{
			name: "default type - int values",
			valA: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_INT,
				Value: &pb_v2.VariableValue_IntVal{
					IntVal: 10,
				},
			},
			valB: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_INT,
				Value: &pb_v2.VariableValue_IntVal{
					IntVal: 20,
				},
			},
			expectDiffs: true,
			expectPath:  "value",
		},
		{
			name: "unspecified type",
			valA: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_UNSPECIFIED,
			},
			valB: &pb_v2.VariableValue{
				Type: pb_v2.VariableType_VAR_TYPE_UNSPECIFIED,
			},
			expectDiffs: true,
			expectPath:  "value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diffs := d.compareValues(tt.valA, tt.valB)

			if tt.expectDiffs && len(diffs) == 0 {
				t.Error("compareValues() expected diffs, got none")
			}
			if !tt.expectDiffs && len(diffs) > 0 {
				t.Errorf("compareValues() expected no diffs, got %d", len(diffs))
			}
			if tt.expectPath != "" && len(diffs) > 0 {
				if diffs[0].Path != tt.expectPath {
					t.Errorf("compareValues() path = %s, expected %s", diffs[0].Path, tt.expectPath)
				}
			}
		})
	}
}

func TestDiffer_deepCompare(t *testing.T) {
	d := &Differ{}

	tests := []struct {
		name        string
		pathPrefix  string
		msgA        proto.Message
		msgB        proto.Message
		expectDiffs bool
		expectPaths []string
	}{
		{
			name:        "both nil messages",
			pathPrefix:  "",
			msgA:        nil,
			msgB:        nil,
			expectDiffs: false,
		},
		{
			name:       "msgA nil",
			pathPrefix: "",
			msgA:       nil,
			msgB: &pb.Transport{
				TravelerCount: 2,
			},
			expectDiffs: false,
		},
		{
			name:       "msgB nil",
			pathPrefix: "",
			msgA: &pb.Transport{
				TravelerCount: 2,
			},
			msgB:        nil,
			expectDiffs: false,
		},
		{
			name:       "identical transport messages",
			pathPrefix: "",
			msgA: &pb.Transport{
				TravelerCount: 2,
				Cost:          &pb.Cost{Value: 100, Currency: "USD"},
			},
			msgB: &pb.Transport{
				TravelerCount: 2,
				Cost:          &pb.Cost{Value: 100, Currency: "USD"},
			},
			expectDiffs: false,
		},
		{
			name:       "different traveler count",
			pathPrefix: "",
			msgA: &pb.Transport{
				TravelerCount: 1,
			},
			msgB: &pb.Transport{
				TravelerCount: 2,
			},
			expectDiffs: true,
			expectPaths: []string{"traveler_count"},
		},
		{
			name:       "different cost value",
			pathPrefix: "",
			msgA: &pb.Transport{
				Cost: &pb.Cost{Value: 100, Currency: "USD"},
			},
			msgB: &pb.Transport{
				Cost: &pb.Cost{Value: 200, Currency: "USD"},
			},
			expectDiffs: true,
			expectPaths: []string{"cost"},
		},
		{
			name:       "with path prefix",
			pathPrefix: "transport",
			msgA: &pb.Transport{
				TravelerCount: 1,
			},
			msgB: &pb.Transport{
				TravelerCount: 2,
			},
			expectDiffs: true,
			expectPaths: []string{"transport.traveler_count"},
		},
		{
			name:       "accommodation different name",
			pathPrefix: "",
			msgA: &pb.Accommodation{
				Name: "Hotel A",
			},
			msgB: &pb.Accommodation{
				Name: "Hotel B",
			},
			expectDiffs: true,
			expectPaths: []string{"name"},
		},
		{
			name:       "accommodation different traveler count",
			pathPrefix: "",
			msgA: &pb.Accommodation{
				TravelerCount: 1,
			},
			msgB: &pb.Accommodation{
				TravelerCount: 3,
			},
			expectDiffs: true,
			expectPaths: []string{"traveler_count"},
		},
		{
			name:       "multiple field differences",
			pathPrefix: "",
			msgA: &pb.Transport{
				TravelerCount: 1,
				Plugin:        "pluginA",
			},
			msgB: &pb.Transport{
				TravelerCount: 2,
				Plugin:        "pluginB",
			},
			expectDiffs: true,
		},
		{
			name:       "timestamp fields",
			pathPrefix: "",
			msgA: &pb.Accommodation{
				CheckIn: timestamppb.New(timestamppb.Now().AsTime()),
			},
			msgB: &pb.Accommodation{
				CheckIn: timestamppb.New(timestamppb.Now().AsTime().Add(24 * 60 * 60 * 1000000000)),
			},
			expectDiffs: true,
			expectPaths: []string{"check_in"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diffs := d.deepCompare(tt.pathPrefix, tt.msgA, tt.msgB)

			if tt.expectDiffs && len(diffs) == 0 {
				t.Error("deepCompare() expected diffs, got none")
			}
			if !tt.expectDiffs && len(diffs) > 0 {
				t.Errorf("deepCompare() expected no diffs, got %d", len(diffs))
			}
			if tt.expectPaths != nil && len(diffs) > 0 {
				pathMap := make(map[string]bool)
				for _, diff := range diffs {
					pathMap[diff.Path] = true
				}
				for _, expectedPath := range tt.expectPaths {
					if !pathMap[expectedPath] {
						t.Errorf("deepCompare() missing expected path %s", expectedPath)
					}
				}
			}
		})
	}
}

func TestEqualValues(t *testing.T) {
	tests := []struct {
		name     string
		vA       protoreflect.Value
		vB       protoreflect.Value
		expected bool
	}{
		{
			name:     "equal string values",
			vA:       protoreflect.ValueOfString("test"),
			vB:       protoreflect.ValueOfString("test"),
			expected: true,
		},
		{
			name:     "different string values",
			vA:       protoreflect.ValueOfString("test1"),
			vB:       protoreflect.ValueOfString("test2"),
			expected: false,
		},
		{
			name:     "equal int values",
			vA:       protoreflect.ValueOfInt64(42),
			vB:       protoreflect.ValueOfInt64(42),
			expected: true,
		},
		{
			name:     "different int values",
			vA:       protoreflect.ValueOfInt64(10),
			vB:       protoreflect.ValueOfInt64(20),
			expected: false,
		},
		{
			name:     "equal bool values",
			vA:       protoreflect.ValueOfBool(true),
			vB:       protoreflect.ValueOfBool(true),
			expected: true,
		},
		{
			name:     "different bool values",
			vA:       protoreflect.ValueOfBool(true),
			vB:       protoreflect.ValueOfBool(false),
			expected: false,
		},
		{
			name:     "equal int32 values",
			vA:       protoreflect.ValueOfInt32(100),
			vB:       protoreflect.ValueOfInt32(100),
			expected: true,
		},
		{
			name:     "different int32 values",
			vA:       protoreflect.ValueOfInt32(100),
			vB:       protoreflect.ValueOfInt32(200),
			expected: false,
		},
		{
			name:     "equal bytes values",
			vA:       protoreflect.ValueOfBytes([]byte("data")),
			vB:       protoreflect.ValueOfBytes([]byte("data")),
			expected: true,
		},
		{
			name:     "different bytes values",
			vA:       protoreflect.ValueOfBytes([]byte("data1")),
			vB:       protoreflect.ValueOfBytes([]byte("data2")),
			expected: false,
		},
		{
			name:     "equal float values",
			vA:       protoreflect.ValueOfFloat64(3.14),
			vB:       protoreflect.ValueOfFloat64(3.14),
			expected: true,
		},
		{
			name:     "different float values",
			vA:       protoreflect.ValueOfFloat64(3.14),
			vB:       protoreflect.ValueOfFloat64(2.71),
			expected: false,
		},
		{
			name:     "equal uint64 values",
			vA:       protoreflect.ValueOfUint64(999),
			vB:       protoreflect.ValueOfUint64(999),
			expected: true,
		},
		{
			name:     "different uint64 values",
			vA:       protoreflect.ValueOfUint64(999),
			vB:       protoreflect.ValueOfUint64(1000),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := equalValues(tt.vA, tt.vB)
			if result != tt.expected {
				t.Errorf("equalValues() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestEqualValues_MessageValues(t *testing.T) {
	msg := &pb.Transport{
		TravelerCount: 2,
	}
	msgSame := &pb.Transport{
		TravelerCount: 2,
	}
	msgDiff := &pb.Transport{
		TravelerCount: 3,
	}

	vA := protoreflect.ValueOfMessage(msg.ProtoReflect())
	vB := protoreflect.ValueOfMessage(msgSame.ProtoReflect())
	vC := protoreflect.ValueOfMessage(msgDiff.ProtoReflect())

	if !equalValues(vA, vA) {
		t.Error("equalValues() should return true for same message reference")
	}

	result := equalValues(vA, vB)
	_ = result

	result = equalValues(vA, vC)
	_ = result
}

func TestDiffer_Compare_AllVariableTypes(t *testing.T) {
	d := New()

	tests := []struct {
		name  string
		ctxA  *pb_v2.ExecutionContext
		ctxB  *pb_v2.ExecutionContext
		check func(t *testing.T, diffs []*pb_v2.NodeDiff)
	}{
		{
			name: "string type modification",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{StringVal: "old"},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_STRING,
						Value: &pb_v2.VariableValue_StringVal{StringVal: "new"},
					},
				},
			},
			check: func(t *testing.T, diffs []*pb_v2.NodeDiff) {
				if len(diffs) != 1 {
					t.Errorf("expected 1 diff, got %d", len(diffs))
					return
				}
				if diffs[0].ChangeType != "MODIFIED" {
					t.Errorf("expected MODIFIED, got %s", diffs[0].ChangeType)
				}
			},
		},
		{
			name: "int type modification",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_INT,
						Value: &pb_v2.VariableValue_IntVal{IntVal: 10},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_INT,
						Value: &pb_v2.VariableValue_IntVal{IntVal: 20},
					},
				},
			},
			check: func(t *testing.T, diffs []*pb_v2.NodeDiff) {
				if len(diffs) != 1 {
					t.Errorf("expected 1 diff, got %d", len(diffs))
					return
				}
				if diffs[0].ChangeType != "MODIFIED" {
					t.Errorf("expected MODIFIED, got %s", diffs[0].ChangeType)
				}
			},
		},
		{
			name: "bool type modification",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_BOOL,
						Value: &pb_v2.VariableValue_BoolVal{BoolVal: false},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_BOOL,
						Value: &pb_v2.VariableValue_BoolVal{BoolVal: true},
					},
				},
			},
			check: func(t *testing.T, diffs []*pb_v2.NodeDiff) {
				if len(diffs) != 1 {
					t.Errorf("expected 1 diff, got %d", len(diffs))
					return
				}
				if diffs[0].ChangeType != "MODIFIED" {
					t.Errorf("expected MODIFIED, got %s", diffs[0].ChangeType)
				}
			},
		},
		{
			name: "date type modification",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_DATE,
						Value: &pb_v2.VariableValue_DateVal{DateVal: "2026-01-01"},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_DATE,
						Value: &pb_v2.VariableValue_DateVal{DateVal: "2026-01-02"},
					},
				},
			},
			check: func(t *testing.T, diffs []*pb_v2.NodeDiff) {
				if len(diffs) != 1 {
					t.Errorf("expected 1 diff, got %d", len(diffs))
					return
				}
				if diffs[0].ChangeType != "MODIFIED" {
					t.Errorf("expected MODIFIED, got %s", diffs[0].ChangeType)
				}
			},
		},
		{
			name: "datetime type modification",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_DATETIME,
						Value: &pb_v2.VariableValue_DatetimeVal{DatetimeVal: timestamppb.New(timestamppb.Now().AsTime())},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"var": {
						Type:  pb_v2.VariableType_VAR_TYPE_DATETIME,
						Value: &pb_v2.VariableValue_DatetimeVal{DatetimeVal: timestamppb.New(timestamppb.Now().AsTime().Add(3600000000000))},
					},
				},
			},
			check: func(t *testing.T, diffs []*pb_v2.NodeDiff) {
				if len(diffs) != 1 {
					t.Errorf("expected 1 diff, got %d", len(diffs))
					return
				}
				if diffs[0].ChangeType != "MODIFIED" {
					t.Errorf("expected MODIFIED, got %s", diffs[0].ChangeType)
				}
			},
		},
		{
			name: "transport with nested cost changes",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"transport": {
						Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
						Value: &pb_v2.VariableValue_TransportVal{
							TransportVal: &pb.Transport{
								Cost: &pb.Cost{
									Value:    100,
									Currency: "USD",
								},
							},
						},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"transport": {
						Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
						Value: &pb_v2.VariableValue_TransportVal{
							TransportVal: &pb.Transport{
								Cost: &pb.Cost{
									Value:    200,
									Currency: "EUR",
								},
							},
						},
					},
				},
			},
			check: func(t *testing.T, diffs []*pb_v2.NodeDiff) {
				if len(diffs) != 1 {
					t.Errorf("expected 1 diff, got %d", len(diffs))
					return
				}
				if len(diffs[0].Fields) == 0 {
					t.Error("expected field diffs for transport")
				}
			},
		},
		{
			name: "accommodation with location changes",
			ctxA: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"hotel": {
						Type: pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
						Value: &pb_v2.VariableValue_AccommodationVal{
							AccommodationVal: &pb.Accommodation{
								Name: "Hotel A",
								Location: &pb.Location{
									City: "Paris",
								},
							},
						},
					},
				},
			},
			ctxB: &pb_v2.ExecutionContext{
				Variables: map[string]*pb_v2.VariableValue{
					"hotel": {
						Type: pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
						Value: &pb_v2.VariableValue_AccommodationVal{
							AccommodationVal: &pb.Accommodation{
								Name: "Hotel B",
								Location: &pb.Location{
									City: "London",
								},
							},
						},
					},
				},
			},
			check: func(t *testing.T, diffs []*pb_v2.NodeDiff) {
				if len(diffs) != 1 {
					t.Errorf("expected 1 diff, got %d", len(diffs))
					return
				}
				if len(diffs[0].Fields) == 0 {
					t.Error("expected field diffs for accommodation")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diffs, err := d.Compare(tt.ctxA, tt.ctxB)
			if err != nil {
				t.Errorf("Compare() returned error: %v", err)
				return
			}
			tt.check(t, diffs)
		})
	}
}

func TestDiffer_Compare_MultipleVariables(t *testing.T) {
	d := New()

	ctxA := &pb_v2.ExecutionContext{
		Variables: map[string]*pb_v2.VariableValue{
			"flight1": {
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "AA123"},
			},
			"flight2": {
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "UA456"},
			},
			"hotel": {
				Type: pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
				Value: &pb_v2.VariableValue_AccommodationVal{
					AccommodationVal: &pb.Accommodation{
						Name: "Marriott",
					},
				},
			},
		},
	}

	ctxB := &pb_v2.ExecutionContext{
		Variables: map[string]*pb_v2.VariableValue{
			"flight1": {
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "AA123"},
			},
			"flight2": {
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "UA789"},
			},
			"car": {
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "Hertz"},
			},
		},
	}

	diffs, err := d.Compare(ctxA, ctxB)
	if err != nil {
		t.Errorf("Compare() returned error: %v", err)
		return
	}

	changeTypes := make(map[string]string)
	for _, diff := range diffs {
		changeTypes[diff.NodeId] = diff.ChangeType
	}

	if changeTypes["flight2"] != "MODIFIED" {
		t.Errorf("flight2 should be MODIFIED, got %s", changeTypes["flight2"])
	}
	if changeTypes["hotel"] != "REMOVED" {
		t.Errorf("hotel should be REMOVED, got %s", changeTypes["hotel"])
	}
	if changeTypes["car"] != "ADDED" {
		t.Errorf("car should be ADDED, got %s", changeTypes["car"])
	}

	if _, exists := changeTypes["flight1"]; exists {
		t.Error("flight1 should not have a diff (unchanged)")
	}
}

func TestDiffer_deepCompare_EmptyMessages(t *testing.T) {
	d := &Differ{}

	msgA := &pb.Transport{}
	msgB := &pb.Transport{}

	diffs := d.deepCompare("", msgA, msgB)
	if len(diffs) != 0 {
		t.Errorf("deepCompare() with empty messages should have no diffs, got %d", len(diffs))
	}
}

func TestDiffer_compareValues_NilValueFields(t *testing.T) {
	d := &Differ{}

	valA := &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_TRANSPORT,
		Value: nil,
	}
	valB := &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_TRANSPORT,
		Value: nil,
	}

	diffs := d.compareValues(valA, valB)
	if diffs == nil {
		t.Error("compareValues() should return non-nil slice")
	}
}

func TestDiffer_Compare_ErrorReturns(t *testing.T) {
	d := New()

	diffs, err := d.Compare(&pb_v2.ExecutionContext{}, &pb_v2.ExecutionContext{})
	if err != nil {
		t.Errorf("Compare() should not return error for valid contexts: %v", err)
	}
	if diffs == nil {
		t.Error("Compare() should return non-nil diffs slice")
	}
}

func BenchmarkDiffer_Compare(b *testing.B) {
	d := New()

	ctxA := &pb_v2.ExecutionContext{
		Variables: map[string]*pb_v2.VariableValue{
			"var1": {
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "value1"},
			},
			"var2": {
				Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb_v2.VariableValue_TransportVal{
					TransportVal: &pb.Transport{
						TravelerCount: 2,
						Cost:          &pb.Cost{Value: 100, Currency: "USD"},
					},
				},
			},
		},
	}

	ctxB := &pb_v2.ExecutionContext{
		Variables: map[string]*pb_v2.VariableValue{
			"var1": {
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "value2"},
			},
			"var2": {
				Type: pb_v2.VariableType_VAR_TYPE_TRANSPORT,
				Value: &pb_v2.VariableValue_TransportVal{
					TransportVal: &pb.Transport{
						TravelerCount: 3,
						Cost:          &pb.Cost{Value: 200, Currency: "EUR"},
					},
				},
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.Compare(ctxA, ctxB)
	}
}
