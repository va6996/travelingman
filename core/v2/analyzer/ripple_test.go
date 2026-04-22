package analyzer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	pb "github.com/va6996/travelingman/pb/v2"
)

func TestNewRippleAnalyzer(t *testing.T) {
	bp := &pb.Blueprint{
		Id:   "test_bp",
		Name: "Test Blueprint",
	}
	ra := NewRippleAnalyzer(bp)
	assert.NotNil(t, ra)
	assert.Equal(t, bp, ra.blueprint)
}

func TestAnalyzeRipple(t *testing.T) {
	tests := []struct {
		name            string
		blueprint       *pb.Blueprint
		diffs           []*pb.NodeDiff
		expectedEffects int
		checkEffect     func(t *testing.T, effects []Effect)
	}{
		{
			name: "empty diffs returns empty effects",
			blueprint: &pb.Blueprint{
				Id:     "test_bp",
				Blocks: []*pb.Block{},
			},
			diffs:           []*pb.NodeDiff{},
			expectedEffects: 0,
		},
		{
			name: "nil diffs returns empty effects",
			blueprint: &pb.Blueprint{
				Id:     "test_bp",
				Blocks: []*pb.Block{},
			},
			diffs:           nil,
			expectedEffects: 0,
		},
		{
			name: "MODIFIED change with downstream effects",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_search",
						Name: "Search Flights",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
					},
					{
						Id:   "block_select",
						Name: "Select Flight",
						Type: pb.BlockType_BLOCK_TYPE_SELECT,
						Inputs: map[string]*pb.Argument{
							"options": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_search.options"},
								},
							},
						},
					},
				},
			},
			diffs: []*pb.NodeDiff{
				{
					NodeId:     "block_search.options",
					ChangeType: "MODIFIED",
				},
			},
			expectedEffects: 1,
			checkEffect: func(t *testing.T, effects []Effect) {
				assert.Equal(t, "block_search.options", effects[0].RootNodeID)
				assert.Contains(t, effects[0].AffectedNodeIDs, "block_select")
				assert.Contains(t, effects[0].ImpactDescription, "Search Flights")
				assert.Contains(t, effects[0].ImpactDescription, "1 downstream")
				assert.Equal(t, "indirect", effects[0].ChangeCategory)
			},
		},
		{
			name: "ADDED change with downstream effects",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_start",
						Name: "Start",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
					{
						Id:   "block_search",
						Name: "Search Flights",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
						Inputs: map[string]*pb.Argument{
							"origin": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_start.origin"},
								},
							},
						},
					},
				},
			},
			diffs: []*pb.NodeDiff{
				{
					NodeId:     "block_start.origin",
					ChangeType: "ADDED",
				},
			},
			expectedEffects: 1,
			checkEffect: func(t *testing.T, effects []Effect) {
				assert.Equal(t, "block_start.origin", effects[0].RootNodeID)
				assert.Contains(t, effects[0].AffectedNodeIDs, "block_search")
			},
		},
		{
			name: "REMOVED change is ignored",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_search",
						Name: "Search Flights",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
					},
					{
						Id:   "block_select",
						Name: "Select Flight",
						Type: pb.BlockType_BLOCK_TYPE_SELECT,
						Inputs: map[string]*pb.Argument{
							"options": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_search.options"},
								},
							},
						},
					},
				},
			},
			diffs: []*pb.NodeDiff{
				{
					NodeId:     "block_search.options",
					ChangeType: "REMOVED",
				},
			},
			expectedEffects: 0,
		},
		{
			name: "multiple diffs with mixed change types",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_search",
						Name: "Search Flights",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
					},
					{
						Id:   "block_select",
						Name: "Select Flight",
						Type: pb.BlockType_BLOCK_TYPE_SELECT,
						Inputs: map[string]*pb.Argument{
							"options": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_search.options"},
								},
							},
						},
					},
					{
						Id:   "block_hotel",
						Name: "Search Hotel",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_HOTEL,
					},
				},
			},
			diffs: []*pb.NodeDiff{
				{
					NodeId:     "block_search.options",
					ChangeType: "MODIFIED",
				},
				{
					NodeId:     "block_hotel.location",
					ChangeType: "REMOVED",
				},
				{
					NodeId:     "block_select.selection",
					ChangeType: "ADDED",
				},
			},
			expectedEffects: 1,
			checkEffect: func(t *testing.T, effects []Effect) {
				assert.Equal(t, "block_search.options", effects[0].RootNodeID)
			},
		},
		{
			name: "no downstream effects returns empty",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_search",
						Name: "Search Flights",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
					},
					{
						Id:   "block_return",
						Name: "Return",
						Type: pb.BlockType_BLOCK_TYPE_RETURN,
					},
				},
			},
			diffs: []*pb.NodeDiff{
				{
					NodeId:     "block_search.options",
					ChangeType: "MODIFIED",
				},
			},
			expectedEffects: 0,
		},
		{
			name: "multiple downstream blocks",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_start",
						Name: "Start",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
					{
						Id:   "block_search_flight",
						Name: "Search Flights",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
						Inputs: map[string]*pb.Argument{
							"origin": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_start.origin"},
								},
							},
						},
					},
					{
						Id:   "block_search_hotel",
						Name: "Search Hotels",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_HOTEL,
						Inputs: map[string]*pb.Argument{
							"location": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_other.location"},
								},
							},
						},
					},
				},
			},
			diffs: []*pb.NodeDiff{
				{
					NodeId:     "block_start.origin",
					ChangeType: "MODIFIED",
				},
			},
			expectedEffects: 1,
			checkEffect: func(t *testing.T, effects []Effect) {
				assert.Len(t, effects[0].AffectedNodeIDs, 1)
				assert.Contains(t, effects[0].AffectedNodeIDs, "block_search_flight")
			},
		},
		{
			name: "change with no affected nodes not included",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_isolated",
						Name: "Isolated Block",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
				},
			},
			diffs: []*pb.NodeDiff{
				{
					NodeId:     "block_isolated.output",
					ChangeType: "MODIFIED",
				},
			},
			expectedEffects: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ra := NewRippleAnalyzer(tt.blueprint)
			effects := ra.AnalyzeRipple(tt.diffs)
			assert.Len(t, effects, tt.expectedEffects)
			if tt.checkEffect != nil {
				tt.checkEffect(t, effects)
			}
		})
	}
}

func TestFindDownstream(t *testing.T) {
	tests := []struct {
		name             string
		blueprint        *pb.Blueprint
		nodeID           string
		expectedAffected []string
	}{
		{
			name: "single downstream block",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_search",
						Name: "Search Flights",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
					},
					{
						Id:   "block_select",
						Name: "Select Flight",
						Type: pb.BlockType_BLOCK_TYPE_SELECT,
						Inputs: map[string]*pb.Argument{
							"options": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_search.options"},
								},
							},
						},
					},
				},
			},
			nodeID:           "block_search.options",
			expectedAffected: []string{"block_select"},
		},
		{
			name: "multiple downstream blocks for same source block",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_start",
						Name: "Start",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
					{
						Id:   "block_search_a",
						Name: "Search A",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
						Inputs: map[string]*pb.Argument{
							"input": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_start.origin"},
								},
							},
						},
					},
					{
						Id:   "block_search_b",
						Name: "Search B",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_HOTEL,
						Inputs: map[string]*pb.Argument{
							"input": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_start.destination"},
								},
							},
						},
					},
				},
			},
			nodeID:           "block_start.origin",
			expectedAffected: []string{"block_search_a", "block_search_b"},
		},
		{
			name: "no downstream blocks",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_return",
						Name: "Return",
						Type: pb.BlockType_BLOCK_TYPE_RETURN,
					},
					{
						Id:   "block_isolated",
						Name: "Isolated",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
				},
			},
			nodeID:           "block_isolated.output",
			expectedAffected: []string{},
		},
		{
			name: "empty blueprint",
			blueprint: &pb.Blueprint{
				Id:     "test_bp",
				Blocks: []*pb.Block{},
			},
			nodeID:           "any_node",
			expectedAffected: []string{},
		},
		{
			name: "block with literal inputs only",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_source",
						Name: "Source",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
					{
						Id:   "block_target",
						Name: "Target",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
						Inputs: map[string]*pb.Argument{
							"origin": {
								Value: &pb.Argument_Literal{
									Literal: "NYC",
								},
							},
						},
					},
				},
			},
			nodeID:           "block_source.output",
			expectedAffected: []string{},
		},
		{
			name: "node ID with dot notation",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_calc",
						Name: "Calculate",
						Type: pb.BlockType_BLOCK_TYPE_CALCULATE,
					},
					{
						Id:   "block_select",
						Name: "Select",
						Type: pb.BlockType_BLOCK_TYPE_SELECT,
						Inputs: map[string]*pb.Argument{
							"date": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_calc.checkout_date"},
								},
							},
						},
					},
				},
			},
			nodeID:           "block_calc.checkout_date",
			expectedAffected: []string{"block_select"},
		},
		{
			name: "reference to different block not matched",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_a",
						Name: "Block A",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
					{
						Id:   "block_b",
						Name: "Block B",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
					{
						Id:   "block_c",
						Name: "Block C",
						Type: pb.BlockType_BLOCK_TYPE_SELECT,
						Inputs: map[string]*pb.Argument{
							"input": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_b.output"},
								},
							},
						},
					},
				},
			},
			nodeID:           "block_a.output",
			expectedAffected: []string{},
		},
		{
			name: "multiple inputs some with references",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_source",
						Name: "Source",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
					{
						Id:   "block_target",
						Name: "Target",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
						Inputs: map[string]*pb.Argument{
							"origin": {
								Value: &pb.Argument_Literal{
									Literal: "NYC",
								},
							},
							"destination": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_source.dest"},
								},
							},
						},
					},
				},
			},
			nodeID:           "block_source.dest",
			expectedAffected: []string{"block_target"},
		},
		{
			name: "reference with expression input",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_source",
						Name: "Source",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
					{
						Id:   "block_target",
						Name: "Target",
						Type: pb.BlockType_BLOCK_TYPE_CALCULATE,
						Inputs: map[string]*pb.Argument{
							"expr": {
								Value: &pb.Argument_Expression{
									Expression: &pb.Expression{
										Operator: "add",
									},
								},
							},
							"ref": {
								Value: &pb.Argument_Reference{
									Reference: &pb.Reference{Ref: "block_source.value"},
								},
							},
						},
					},
				},
			},
			nodeID:           "block_source.value",
			expectedAffected: []string{"block_target"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ra := NewRippleAnalyzer(tt.blueprint)
			affected := ra.findDownstream(tt.nodeID)
			assert.ElementsMatch(t, tt.expectedAffected, affected)
		})
	}
}

func TestGetNodeName(t *testing.T) {
	tests := []struct {
		name         string
		blueprint    *pb.Blueprint
		nodeID       string
		expectedName string
	}{
		{
			name: "block found returns name",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_search",
						Name: "Search Flights",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
					},
				},
			},
			nodeID:       "block_search.options",
			expectedName: "Search Flights",
		},
		{
			name: "block not found returns block ID",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_other",
						Name: "Other Block",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
				},
			},
			nodeID:       "block_missing.output",
			expectedName: "block_missing",
		},
		{
			name: "node ID without dot notation",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_start",
						Name: "Start Block",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
				},
			},
			nodeID:       "block_start",
			expectedName: "Start Block",
		},
		{
			name: "empty blueprint returns block ID",
			blueprint: &pb.Blueprint{
				Id:     "test_bp",
				Blocks: []*pb.Block{},
			},
			nodeID:       "any_block.output",
			expectedName: "any_block",
		},
		{
			name: "multiple blocks finds correct one",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_start",
						Name: "Start",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
					{
						Id:   "block_search",
						Name: "Search Flights",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
					},
					{
						Id:   "block_select",
						Name: "Select Flight",
						Type: pb.BlockType_BLOCK_TYPE_SELECT,
					},
				},
			},
			nodeID:       "block_select.selection",
			expectedName: "Select Flight",
		},
		{
			name: "block with empty name returns empty string",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_unnamed",
						Name: "",
						Type: pb.BlockType_BLOCK_TYPE_START,
					},
				},
			},
			nodeID:       "block_unnamed.output",
			expectedName: "",
		},
		{
			name: "complex node ID with multiple dots",
			blueprint: &pb.Blueprint{
				Id: "test_bp",
				Blocks: []*pb.Block{
					{
						Id:   "block_flight",
						Name: "Flight Search",
						Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
					},
				},
			},
			nodeID:       "block_flight.selection.cost.value",
			expectedName: "Flight Search",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ra := NewRippleAnalyzer(tt.blueprint)
			name := ra.getNodeName(tt.nodeID)
			assert.Equal(t, tt.expectedName, name)
		})
	}
}

func TestEffectStruct(t *testing.T) {
	effect := Effect{
		RootNodeID:        "block_search",
		AffectedNodeIDs:   []string{"block_select", "block_hotel"},
		ImpactDescription: "Test impact description",
		ChangeCategory:    "direct",
	}

	assert.Equal(t, "block_search", effect.RootNodeID)
	assert.Len(t, effect.AffectedNodeIDs, 2)
	assert.Equal(t, "Test impact description", effect.ImpactDescription)
	assert.Equal(t, "direct", effect.ChangeCategory)
}

func TestAnalyzeRipple_Integration(t *testing.T) {
	bp := &pb.Blueprint{
		Id:   "integration_bp",
		Name: "Integration Test Blueprint",
		Blocks: []*pb.Block{
			{
				Id:   "block_start",
				Name: "Start",
				Type: pb.BlockType_BLOCK_TYPE_START,
			},
			{
				Id:   "block_search_flight",
				Name: "Search Flights",
				Type: pb.BlockType_BLOCK_TYPE_SEARCH_FLIGHT,
				Inputs: map[string]*pb.Argument{
					"origin": {
						Value: &pb.Argument_Reference{
							Reference: &pb.Reference{Ref: "block_start.origin"},
						},
					},
				},
			},
			{
				Id:   "block_select_flight",
				Name: "Select Flight",
				Type: pb.BlockType_BLOCK_TYPE_SELECT,
				Inputs: map[string]*pb.Argument{
					"options": {
						Value: &pb.Argument_Reference{
							Reference: &pb.Reference{Ref: "block_search_flight.options"},
						},
					},
				},
			},
			{
				Id:   "block_search_hotel",
				Name: "Search Hotels",
				Type: pb.BlockType_BLOCK_TYPE_SEARCH_HOTEL,
				Inputs: map[string]*pb.Argument{
					"location": {
						Value: &pb.Argument_Reference{
							Reference: &pb.Reference{Ref: "block_start.destination"},
						},
					},
				},
			},
			{
				Id:   "block_return",
				Name: "Return",
				Type: pb.BlockType_BLOCK_TYPE_RETURN,
			},
		},
	}

	ra := NewRippleAnalyzer(bp)

	diffs := []*pb.NodeDiff{
		{
			NodeId:     "block_start.origin",
			ChangeType: "MODIFIED",
		},
		{
			NodeId:     "block_search_flight.options",
			ChangeType: "MODIFIED",
		},
	}

	effects := ra.AnalyzeRipple(diffs)

	assert.Len(t, effects, 2)

	var startEffect, searchEffect Effect
	for _, e := range effects {
		if e.RootNodeID == "block_start.origin" {
			startEffect = e
		} else if e.RootNodeID == "block_search_flight.options" {
			searchEffect = e
		}
	}

	assert.Contains(t, startEffect.AffectedNodeIDs, "block_search_flight")
	assert.Contains(t, startEffect.ImpactDescription, "Start")

	assert.Contains(t, searchEffect.AffectedNodeIDs, "block_select_flight")
	assert.Contains(t, searchEffect.ImpactDescription, "Search Flights")
}
