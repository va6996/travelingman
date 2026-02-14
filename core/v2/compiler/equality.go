package compiler

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	pb_v1 "github.com/va6996/travelingman/pb"
	pb "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// FieldChange represents a single field that changed between two values
type FieldChange struct {
	Path     string // Dot-notation path (e.g., "cost.value", "flight.departure_time")
	OldValue string // String representation of old value
	NewValue string // String representation of new value
}

// DeepEqual compares two VariableValue objects for equality
func DeepEqual(v1, v2 *pb.VariableValue) bool {
	return proto.Equal(v1, v2)
}

// DeepCompare compares two VariableValue objects and returns the list of field changes
// This enables data-driven invalidation - only re-execute if fields that matter changed
func DeepCompare(v1, v2 *pb.VariableValue) []FieldChange {
	if v1 == nil && v2 == nil {
		return nil
	}
	if v1 == nil || v2 == nil {
		return []FieldChange{{Path: "", OldValue: fmt.Sprintf("%v", v1), NewValue: fmt.Sprintf("%v", v2)}}
	}

	// If types differ, that's a fundamental change
	if v1.Type != v2.Type {
		return []FieldChange{{Path: "type", OldValue: v1.Type.String(), NewValue: v2.Type.String()}}
	}

	// Compare based on type
	switch v1.Type {
	case pb.VariableType_VAR_TYPE_STRING:
		if v1.GetStringVal() != v2.GetStringVal() {
			return []FieldChange{{Path: "value", OldValue: v1.GetStringVal(), NewValue: v2.GetStringVal()}}
		}
	case pb.VariableType_VAR_TYPE_INT:
		if v1.GetIntVal() != v2.GetIntVal() {
			return []FieldChange{{Path: "value", OldValue: fmt.Sprintf("%d", v1.GetIntVal()), NewValue: fmt.Sprintf("%d", v2.GetIntVal())}}
		}
	case pb.VariableType_VAR_TYPE_BOOL:
		if v1.GetBoolVal() != v2.GetBoolVal() {
			return []FieldChange{{Path: "value", OldValue: fmt.Sprintf("%t", v1.GetBoolVal()), NewValue: fmt.Sprintf("%t", v2.GetBoolVal())}}
		}
	case pb.VariableType_VAR_TYPE_DATE:
		if v1.GetDateVal() != v2.GetDateVal() {
			return []FieldChange{{Path: "value", OldValue: v1.GetDateVal(), NewValue: v2.GetDateVal()}}
		}
	case pb.VariableType_VAR_TYPE_FLIGHT:
		return compareProtoMessages("", v1.GetFlightVal(), v2.GetFlightVal())
	case pb.VariableType_VAR_TYPE_ACCOMMODATION:
		return compareProtoMessages("", v1.GetAccommodationVal(), v2.GetAccommodationVal())
	case pb.VariableType_VAR_TYPE_TRANSPORT:
		return compareProtoMessages("", v1.GetTransportVal(), v2.GetTransportVal())
	case pb.VariableType_VAR_TYPE_LOCATION:
		return compareProtoMessages("", v1.GetLocationVal(), v2.GetLocationVal())
	default:
		// Fallback to proto.Equal for complex types
		if !proto.Equal(v1, v2) {
			return []FieldChange{{Path: "value", OldValue: v1.String(), NewValue: v2.String()}}
		}
	}

	return nil
}

// compareProtoMessages recursively compares two protobuf messages and returns field-level changes
func compareProtoMessages(prefix string, m1, m2 proto.Message) []FieldChange {
	var changes []FieldChange

	if m1 == nil && m2 == nil {
		return nil
	}
	if m1 == nil || m2 == nil {
		path := prefix
		if path == "" {
			path = "value"
		}
		return []FieldChange{{Path: path, OldValue: fmt.Sprintf("%v", m1), NewValue: fmt.Sprintf("%v", m2)}}
	}

	ref1 := m1.ProtoReflect()
	ref2 := m2.ProtoReflect()

	// Compare all fields in m2
	ref2.Range(func(fd protoreflect.FieldDescriptor, v2 protoreflect.Value) bool {
		v1 := ref1.Get(fd)
		fieldName := string(fd.Name())
		fullPath := fieldName
		if prefix != "" {
			fullPath = prefix + "." + fieldName
		}

		// Handle nested messages
		if fd.Kind() == protoreflect.MessageKind && !fd.IsList() && !fd.IsMap() {
			if m1Inner, ok := v1.Message().Interface().(proto.Message); ok {
				if m2Inner, ok := v2.Message().Interface().(proto.Message); ok {
					nestedChanges := compareProtoMessages(fullPath, m1Inner, m2Inner)
					changes = append(changes, nestedChanges...)
				}
			}
		} else if !v1.Equal(v2) {
			changes = append(changes, FieldChange{
				Path:     fullPath,
				OldValue: formatValue(v1),
				NewValue: formatValue(v2),
			})
		}
		return true
	})

	// Check for fields in m1 that don't exist in m2 (removed fields)
	ref1.Range(func(fd protoreflect.FieldDescriptor, v1 protoreflect.Value) bool {
		if !ref2.Has(fd) && ref1.Has(fd) {
			fieldName := string(fd.Name())
			fullPath := fieldName
			if prefix != "" {
				fullPath = prefix + "." + fieldName
			}
			changes = append(changes, FieldChange{
				Path:     fullPath,
				OldValue: formatValue(v1),
				NewValue: "",
			})
		}
		return true
	})

	return changes
}

func formatValue(v protoreflect.Value) string {
	if !v.IsValid() {
		return "<nil>"
	}
	return fmt.Sprintf("%v", v.Interface())
}

// GetChangedFields returns a map of field paths that changed, useful for selective invalidation
func GetChangedFields(v1, v2 *pb.VariableValue) map[string]bool {
	changes := DeepCompare(v1, v2)
	result := make(map[string]bool)
	for _, c := range changes {
		result[c.Path] = true
	}
	return result
}

// FieldsOverlap checks if any of the changed fields match the dependency fields
// This enables smart invalidation - only invalidate if the specific fields a block depends on changed
func FieldsOverlap(changedFields map[string]bool, dependencyFields []string) bool {
	for _, dep := range dependencyFields {
		// Check exact match
		if changedFields[dep] {
			return true
		}
		// Check prefix match (e.g., if "cost" changed and dep is "cost.value")
		for changed := range changedFields {
			if strings.HasPrefix(dep, changed+".") || strings.HasPrefix(changed, dep+".") {
				return true
			}
		}
	}
	return false
}

// ExtractReferencedFields parses a reference and returns the field path
// e.g., "block_1.selection.cost.value" -> ["cost", "value"]
func ExtractReferencedFields(ref string) []string {
	parts := strings.Split(ref, ".")
	if len(parts) <= 2 {
		return nil // Just block_id.output, no specific field
	}
	return parts[2:] // Skip block_id and output name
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

// HashFieldsOnly hashes only the specific fields from a VariableValue
// This enables field-level memoization
func HashFieldsOnly(v *pb.VariableValue, fields []string) string {
	if v == nil || len(fields) == 0 {
		return ""
	}

	h := sha256.New()
	for _, field := range fields {
		// Use symbol table logic to extract the field value
		val := extractFieldValue(v, field)
		h.Write([]byte(field))
		h.Write([]byte(val))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func extractFieldValue(v *pb.VariableValue, fieldPath string) string {
	if v == nil {
		return ""
	}

	// Get the underlying message based on type
	var msg proto.Message
	switch v.Type {
	case pb.VariableType_VAR_TYPE_FLIGHT:
		msg = v.GetFlightVal()
	case pb.VariableType_VAR_TYPE_ACCOMMODATION:
		msg = v.GetAccommodationVal()
	case pb.VariableType_VAR_TYPE_TRANSPORT:
		msg = v.GetTransportVal()
	case pb.VariableType_VAR_TYPE_LOCATION:
		msg = v.GetLocationVal()
	default:
		return fmt.Sprintf("%v", v)
	}

	if msg == nil {
		return ""
	}

	// Navigate to the field
	return navigateToField(msg.ProtoReflect(), strings.Split(fieldPath, "."))
}

func navigateToField(ref protoreflect.Message, path []string) string {
	if len(path) == 0 {
		return ""
	}

	fieldName := path[0]
	fd := ref.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil {
		// Try snake_case to camelCase conversion
		fd = ref.Descriptor().Fields().ByJSONName(fieldName)
	}
	if fd == nil {
		return ""
	}

	val := ref.Get(fd)

	if len(path) == 1 {
		return formatValue(val)
	}

	// Navigate deeper
	if fd.Kind() == protoreflect.MessageKind {
		return navigateToField(val.Message(), path[1:])
	}

	return ""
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

// BuildFieldDependencyGraph creates a detailed map showing which fields each block depends on
// Key: source block ID, Value: map of dependent block ID to list of field paths it uses
func BuildFieldDependencyGraph(blocks []*pb.Block) map[string]map[string][]string {
	graph := make(map[string]map[string][]string)

	for _, block := range blocks {
		for _, arg := range block.Inputs {
			if ref := arg.GetReference(); ref != nil {
				parts := strings.Split(ref.Ref, ".")
				if len(parts) >= 2 {
					sourceBlockID := parts[0]
					fieldPath := strings.Join(parts[1:], ".") // e.g., "selection.cost.value"

					if graph[sourceBlockID] == nil {
						graph[sourceBlockID] = make(map[string][]string)
					}
					graph[sourceBlockID][block.Id] = append(graph[sourceBlockID][block.Id], fieldPath)
				}
			}
		}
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

// Ensure pb_v1 is used (for Transport, Flight, etc. in VariableValue)
var _ = pb_v1.Flight{}
