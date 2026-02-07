package compiler

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	pb "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/proto"
)

// DeepEqual compares two VariableValue objects for equality
func DeepEqual(v1, v2 *pb.VariableValue) bool {
	return proto.Equal(v1, v2)
}

// HashVariableValue returns a hash string for a variable value
func HashVariableValue(v *pb.VariableValue) string {
	if v == nil {
		return ""
	}
	b, _ := proto.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// HashInputs returns a consistent hash of a block's inputs
func HashInputs(inputs map[string]*pb.VariableValue) string {
	if len(inputs) == 0 {
		return ""
	}

	// Sort keys for consistency
	keys := make([]string, 0, len(inputs))
	for k := range inputs {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := sha256.New()
	for _, k := range keys {
		val := inputs[k]
		h.Write([]byte(k))
		if val != nil {
			b, _ := proto.Marshal(val)
			h.Write(b)
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// BuildDependencyGraph creates a map from block ID to list of block IDs that depend on its outputs
func BuildDependencyGraph(blocks []*pb.Block) map[string][]string {
	graph := make(map[string][]string)

	for _, block := range blocks {
		for _, arg := range block.Inputs {
			if ref := arg.GetReference(); ref != nil {
				// Parse source block ID from reference (e.g. "block1.selection" -> "block1")
				sourceBlockID := strings.Split(ref.Ref, ".")[0]
				if sourceBlockID != "" {
					graph[sourceBlockID] = append(graph[sourceBlockID], block.Id)
				}
			}
		}
	}

	// Deduplicate
	for k, v := range graph {
		graph[k] = deduplicate(v)
	}

	return graph
}

func deduplicate(slice []string) []string {
	keys := make(map[string]bool)
	list := []string{}
	for _, entry := range slice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}
