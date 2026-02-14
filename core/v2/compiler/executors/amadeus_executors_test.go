package executors

import (
	"testing"
	"time"

	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestToDate(t *testing.T) {
	tests := []struct {
		name     string
		input    *pb_v2.VariableValue
		wantErr  bool
		errMsg   string
		validate func(t *testing.T, result *timestamppb.Timestamp)
	}{
		{
			name: "VAR_TYPE_DATE - valid",
			input: &pb_v2.VariableValue{
				Type:  pb_v2.VariableType_VAR_TYPE_DATE,
				Value: &pb_v2.VariableValue_DateVal{DateVal: "2026-02-14"},
			},
			wantErr: false,
			validate: func(t *testing.T, result *timestamppb.Timestamp) {
				expected := time.Date(2026, 2, 14, 0, 0, 0, 0, time.UTC)
				if !result.AsTime().Equal(expected) {
					t.Errorf("expected %v, got %v", expected, result.AsTime())
				}
			},
		},
		{
			name: "VAR_TYPE_STRING - YYYY-MM-DD format",
			input: &pb_v2.VariableValue{
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "2026-03-15"},
			},
			wantErr: false,
			validate: func(t *testing.T, result *timestamppb.Timestamp) {
				expected := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
				if !result.AsTime().Equal(expected) {
					t.Errorf("expected %v, got %v", expected, result.AsTime())
				}
			},
		},
		{
			name: "VAR_TYPE_STRING - RFC3339 format",
			input: &pb_v2.VariableValue{
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "2026-03-15T10:30:00Z"},
			},
			wantErr: false,
			validate: func(t *testing.T, result *timestamppb.Timestamp) {
				expected := time.Date(2026, 3, 15, 10, 30, 0, 0, time.UTC)
				if !result.AsTime().Equal(expected) {
					t.Errorf("expected %v, got %v", expected, result.AsTime())
				}
			},
		},
		{
			name: "VAR_TYPE_INT - Unix timestamp",
			input: &pb_v2.VariableValue{
				Type:  pb_v2.VariableType_VAR_TYPE_INT,
				Value: &pb_v2.VariableValue_IntVal{IntVal: 1700000000},
			},
			wantErr: false,
			validate: func(t *testing.T, result *timestamppb.Timestamp) {
				expected := time.Unix(1700000000, 0)
				if !result.AsTime().Equal(expected) {
					t.Errorf("expected %v, got %v", expected, result.AsTime())
				}
			},
		},
		{
			name: "VAR_TYPE_STRING - invalid date",
			input: &pb_v2.VariableValue{
				Type:  pb_v2.VariableType_VAR_TYPE_STRING,
				Value: &pb_v2.VariableValue_StringVal{StringVal: "not-a-date"},
			},
			wantErr: true,
			errMsg:  "invalid date string",
		},
		{
			name:    "nil value",
			input:   nil,
			wantErr: true,
			errMsg:  "nil value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := toDate(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				} else if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing '%s', got '%s'", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if tt.validate != nil {
				tt.validate(t, result)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || containsInternal(s, substr))
}

func containsInternal(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
