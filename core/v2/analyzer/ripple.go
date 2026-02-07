package analyzer

import (
	"fmt"
	"strings"

	pb "github.com/va6996/travelingman/pb/v2"
)

type RippleAnalyzer struct {
	blueprint *pb.Blueprint
}

func NewRippleAnalyzer(bp *pb.Blueprint) *RippleAnalyzer {
	return &RippleAnalyzer{blueprint: bp}
}

type Effect struct {
	RootNodeID        string
	AffectedNodeIDs   []string
	ImpactDescription string
	ChangeCategory    string
}

func (ra *RippleAnalyzer) AnalyzeRipple(diffs []*pb.NodeDiff) []Effect {
	effects := []Effect{}
	if len(diffs) == 0 {
		return effects
	}

	// For each root change, find downstream dependencies
	for _, diff := range diffs {
		if diff.ChangeType == "MODIFIED" || diff.ChangeType == "ADDED" {
			affected := ra.findDownstream(diff.NodeId)
			if len(affected) > 0 {
				effects = append(effects, Effect{
					RootNodeID:      diff.NodeId,
					AffectedNodeIDs: affected,
					ImpactDescription: fmt.Sprintf("Change in %s affects %d downstream components",
						ra.getNodeName(diff.NodeId), len(affected)),
					ChangeCategory: "indirect",
				})
			}
		}
	}

	return effects
}

func (ra *RippleAnalyzer) findDownstream(nodeID string) []string {
	// Parse block ID from variable key (e.g. "block1.selection" -> "block1")
	blockID := strings.Split(nodeID, ".")[0]

	affected := []string{}
	// Simple graph traversal: find all blocks that reference this block ID in their inputs
	for _, b := range ra.blueprint.Blocks {
		for _, input := range b.Inputs {
			if ref := input.GetReference(); ref != nil {
				if strings.HasPrefix(ref.Ref, blockID+".") {
					affected = append(affected, b.Id)
				}
			}
		}
	}
	return affected
}

func (ra *RippleAnalyzer) getNodeName(nodeID string) string {
	blockID := strings.Split(nodeID, ".")[0]
	for _, b := range ra.blueprint.Blocks {
		if b.Id == blockID {
			return b.Name
		}
	}
	return blockID
}
