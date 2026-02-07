package differ

import (
	"fmt"

	pb "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type Differ struct{}

func New() *Differ {
	return &Differ{}
}

func (d *Differ) Compare(ctxA, ctxB *pb.ExecutionContext) ([]*pb.NodeDiff, error) {
	diffs := []*pb.NodeDiff{}

	varsA := ctxA.Variables
	if varsA == nil {
		varsA = make(map[string]*pb.VariableValue)
	}
	varsB := ctxB.Variables
	if varsB == nil {
		varsB = make(map[string]*pb.VariableValue)
	}

	// Check Added/Modified
	for key, valB := range varsB {
		valA, exists := varsA[key]
		if !exists {
			diffs = append(diffs, &pb.NodeDiff{
				NodeId:     key,
				ChangeType: "ADDED",
			})
		} else {
			if !proto.Equal(valA, valB) {
				fieldDiffs := d.compareValues(valA, valB)
				diffs = append(diffs, &pb.NodeDiff{
					NodeId:     key,
					ChangeType: "MODIFIED",
					Fields:     fieldDiffs,
				})
			}
		}
	}

	// Check Removed
	for key := range varsA {
		if _, exists := varsB[key]; !exists {
			diffs = append(diffs, &pb.NodeDiff{
				NodeId:     key,
				ChangeType: "REMOVED",
			})
		}
	}

	return diffs, nil
}

func (d *Differ) compareValues(valA, valB *pb.VariableValue) []*pb.FieldDiff {
	// Unwrap and compare specific types
	if valA.Type != valB.Type {
		return []*pb.FieldDiff{{
			Path:     "type",
			OldValue: valA.Type.String(),
			NewValue: valB.Type.String(),
		}}
	}

	switch valA.Type {
	case pb.VariableType_VAR_TYPE_TRANSPORT:
		return d.deepCompare("", valA.GetTransportVal(), valB.GetTransportVal())
	case pb.VariableType_VAR_TYPE_ACCOMMODATION:
		return d.deepCompare("", valA.GetAccommodationVal(), valB.GetAccommodationVal())
	// Add other types as needed
	default:
		// Fallback for simple types
		return []*pb.FieldDiff{{
			Path:     "value",
			OldValue: valA.String(),
			NewValue: valB.String(),
		}}
	}
}

func (d *Differ) deepCompare(pathPrefix string, msgA, msgB proto.Message) []*pb.FieldDiff {
	diffs := []*pb.FieldDiff{}
	if msgA == nil || msgB == nil {
		return diffs
	}

	refA := msgA.ProtoReflect()
	refB := msgB.ProtoReflect()

	refB.Range(func(fd protoreflect.FieldDescriptor, vB protoreflect.Value) bool {
		vA := refA.Get(fd)

		// Simple equality check
		if !equalValues(vA, vB) {
			path := string(fd.Name())
			if pathPrefix != "" {
				path = pathPrefix + "." + path
			}

			diffs = append(diffs, &pb.FieldDiff{
				Path:     path,
				OldValue: fmt.Sprintf("%v", vA.Interface()),
				NewValue: fmt.Sprintf("%v", vB.Interface()),
			})
		}
		return true
	})

	return diffs
}

func equalValues(vA, vB protoreflect.Value) bool {
	// Basic equality provided by protoreflect
	// Note: This works for scalars. For Messages, it relies on pointer equality?
	// No, protoreflect.Value.Equal uses interface equality.
	// For messages, we might need recursive check if strict.
	// But let's assume if it returns false, it's different.
	return vA.Equal(vB)
}
