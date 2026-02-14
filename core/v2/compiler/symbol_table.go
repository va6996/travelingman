package compiler

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// SymbolTable manages the state of variables during execution
type SymbolTable struct {
	variables map[string]*pb_v2.VariableValue
	parent    *SymbolTable // For scoping (e.g. inside a loop or branch)
}

// NewSymbolTable creates a new symbol table
func NewSymbolTable(parent *SymbolTable) *SymbolTable {
	return &SymbolTable{
		variables: make(map[string]*pb_v2.VariableValue),
		parent:    parent,
	}
}

// Set defined a variable in the current scope
func (st *SymbolTable) Set(name string, val *pb_v2.VariableValue) {
	st.variables[name] = val
}

// Get retrieves a variable, checking parent scopes if not found
func (st *SymbolTable) Get(name string) (*pb_v2.VariableValue, error) {
	if val, ok := st.variables[name]; ok {
		return val, nil
	}
	if st.parent != nil {
		return st.parent.Get(name)
	}
	return nil, fmt.Errorf("variable '%s' not found", name)
}

// ResolveReference resolves a dot-notation reference (e.g. "block1.output" or "block1.output.property.nested")
// Also handles "globalInputs.origin" references by stripping the prefix and looking up the variable directly
func (st *SymbolTable) ResolveReference(ref string) (*pb_v2.VariableValue, error) {
	// 0. Handle "globalInputs." prefix - strip it and look up the variable directly
	if strings.HasPrefix(ref, "globalInputs.") {
		varName := strings.TrimPrefix(ref, "globalInputs.")
		return st.Get(varName)
	}

	// 1. Try exact match first (for flattened keys like "block_id.output_name")
	if val, err := st.Get(ref); err == nil {
		return val, nil
	}

	parts := strings.Split(ref, ".")
	if len(parts) == 1 {
		return st.Get(parts[0])
	}

	// Deep path resolution for property access
	// First part is the base variable (e.g., "block_select")
	base, err := st.Get(parts[0])
	if err != nil {
		// Try with the first two parts as the base (e.g., "block_select.output")
		baseKey := strings.Join(parts[:2], ".")
		base, err = st.Get(baseKey)
		if err != nil {
			return nil, fmt.Errorf("cannot resolve base '%s' or '%s': %w", parts[0], baseKey, err)
		}
		parts = parts[2:] // Remove the first two parts
	} else {
		parts = parts[1:] // Remove the first part
	}

	// Walk the path
	return st.resolvePath(base, parts)
}

// resolvePath walks through a value following the path segments
func (st *SymbolTable) resolvePath(val *pb_v2.VariableValue, path []string) (*pb_v2.VariableValue, error) {
	if len(path) == 0 {
		return val, nil
	}

	current := path[0]
	remaining := path[1:]

	// Unwrap the VariableValue to get the actual object
	obj, err := st.unwrapValue(val)
	if err != nil {
		return nil, fmt.Errorf("cannot unwrap value: %w", err)
	}

	if obj == nil {
		return nil, fmt.Errorf("cannot access property '%s' on nil value", current)
	}

	// Get the property value
	propertyVal, err := st.getProperty(obj, current)
	if err != nil {
		return nil, fmt.Errorf("cannot get property '%s': %w", current, err)
	}

	// Wrap it back into a VariableValue
	wrapped, err := st.wrapValue(propertyVal)
	if err != nil {
		return nil, fmt.Errorf("cannot wrap property value: %w", err)
	}

	// Continue with remaining path
	return st.resolvePath(wrapped, remaining)
}

// unwrapValue extracts the actual object from a VariableValue
func (st *SymbolTable) unwrapValue(val *pb_v2.VariableValue) (interface{}, error) {
	if val == nil {
		return nil, nil
	}

	switch v := val.Value.(type) {
	case *pb_v2.VariableValue_StringVal:
		return v.StringVal, nil
	case *pb_v2.VariableValue_IntVal:
		return v.IntVal, nil
	case *pb_v2.VariableValue_BoolVal:
		return v.BoolVal, nil
	case *pb_v2.VariableValue_DateVal:
		return v.DateVal, nil
	case *pb_v2.VariableValue_DatetimeVal:
		return v.DatetimeVal, nil
	case *pb_v2.VariableValue_LocationVal:
		return v.LocationVal, nil
	case *pb_v2.VariableValue_TransportVal:
		return v.TransportVal, nil
	case *pb_v2.VariableValue_FlightVal:
		return v.FlightVal, nil
	case *pb_v2.VariableValue_AccommodationVal:
		return v.AccommodationVal, nil
	case *pb_v2.VariableValue_ListVal:
		return v.ListVal, nil
	case *pb_v2.VariableValue_ObjectVal:
		return v.ObjectVal, nil
	case *pb_v2.VariableValue_TransportListVal:
		return v.TransportListVal, nil
	case *pb_v2.VariableValue_AccommodationListVal:
		return v.AccommodationListVal, nil
	case *pb_v2.VariableValue_FlightListVal:
		return v.FlightListVal, nil
	default:
		return nil, fmt.Errorf("unknown value type: %T", val.Value)
	}
}

// wrapValue wraps a value back into a VariableValue
func (st *SymbolTable) wrapValue(val interface{}) (*pb_v2.VariableValue, error) {
	if val == nil {
		return nil, nil
	}

	switch v := val.(type) {
	case string:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: v},
		}, nil
	case int64:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_INT,
			Value: &pb_v2.VariableValue_IntVal{IntVal: v},
		}, nil
	case int32:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_INT,
			Value: &pb_v2.VariableValue_IntVal{IntVal: int64(v)},
		}, nil
	case int:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_INT,
			Value: &pb_v2.VariableValue_IntVal{IntVal: int64(v)},
		}, nil
	case float64:
		// Store as int for now (we could add a float type later)
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_INT,
			Value: &pb_v2.VariableValue_IntVal{IntVal: int64(v)},
		}, nil
	case float32:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_INT,
			Value: &pb_v2.VariableValue_IntVal{IntVal: int64(v)},
		}, nil
	case bool:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_BOOL,
			Value: &pb_v2.VariableValue_BoolVal{BoolVal: v},
		}, nil
	case *timestamppb.Timestamp:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_DATETIME,
			Value: &pb_v2.VariableValue_DatetimeVal{DatetimeVal: v},
		}, nil
	case time.Time:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_DATETIME,
			Value: &pb_v2.VariableValue_DatetimeVal{DatetimeVal: timestamppb.New(v)},
		}, nil
	case *pb.Location:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_LOCATION,
			Value: &pb_v2.VariableValue_LocationVal{LocationVal: v},
		}, nil
	case *pb.Transport:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_OBJECT,
			Value: &pb_v2.VariableValue_TransportVal{TransportVal: v},
		}, nil
	case *pb.Flight:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_FLIGHT,
			Value: &pb_v2.VariableValue_FlightVal{FlightVal: v},
		}, nil
	case *pb.Accommodation:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_ACCOMMODATION,
			Value: &pb_v2.VariableValue_AccommodationVal{AccommodationVal: v},
		}, nil
	case *pb.Cost:
		// Return the Cost object directly so we can access its fields via protobuf reflection
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_OBJECT,
			Value: &pb_v2.VariableValue_ObjectVal{ObjectVal: pbCostToStructpb(v)},
		}, nil
	case *structpb.Struct:
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_OBJECT,
			Value: &pb_v2.VariableValue_ObjectVal{ObjectVal: v},
		}, nil
	case proto.Message:
		// Handle other protobuf messages by converting to generic object
		return &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_OBJECT,
			Value: &pb_v2.VariableValue_ObjectVal{ObjectVal: protoMessageToStruct(v)},
		}, nil
	default:
		return nil, fmt.Errorf("cannot wrap value of type %T", val)
	}
}

// getProperty gets a property from an object using reflection
func (st *SymbolTable) getProperty(obj interface{}, property string) (interface{}, error) {
	// Handle nil
	if obj == nil {
		return nil, fmt.Errorf("cannot get property '%s' from nil", property)
	}

	// Handle structpb.Struct specially (must be before proto.Message check)
	if s, ok := obj.(*structpb.Struct); ok {
		if val, exists := s.Fields[property]; exists {
			return st.unwrapStructpbValue(val)
		}
		return nil, fmt.Errorf("property '%s' not found in struct", property)
	}

	// Handle proto messages specially
	if msg, ok := obj.(proto.Message); ok {
		// Special case for Transport: "flight" property maps to "details.flight"
		// because Transport uses a oneof Details field containing *Transport_Flight
		// The LLM often generates paths like "selection.flight.arrival_time" but the
		// actual structure requires going through "details" first
		if transport, ok := obj.(*pb.Transport); ok {
			// Allow "details" to pass through to the transport itself
			if strings.EqualFold(property, "details") {
				return transport, nil
			}

			// Try direct access first
			if val, err := st.getProtoProperty(msg, property); err == nil {
				return val, nil
			}

			// Fallback: check if property should be accessed via details
			if property == "flight" || property == "train" || property == "carRental" {
				if transport.Details != nil {
					switch d := transport.Details.(type) {
					case *pb.Transport_Flight:
						if property == "flight" {
							return d.Flight, nil
						}
					case *pb.Transport_Train:
						if property == "train" {
							return d.Train, nil
						}
					case *pb.Transport_CarRental:
						if property == "carRental" {
							return d.CarRental, nil
						}
					}
				}
				return nil, fmt.Errorf("transport does not contain %s details", property)
			}
		}
		return st.getProtoProperty(msg, property)
	}

	// Handle maps
	if m, ok := obj.(map[string]interface{}); ok {
		if val, exists := m[property]; exists {
			return val, nil
		}
		return nil, fmt.Errorf("property '%s' not found in map", property)
	}

	// Use reflection for struct fields
	v := reflect.ValueOf(obj)

	// Dereference pointers
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, fmt.Errorf("cannot get property '%s' from nil pointer", property)
		}
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("cannot get property '%s' from %T (not a struct)", property, obj)
	}

	// Try to find the field (case-insensitive)
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldName := field.Name
		jsonName := getJSONName(field)

		// Match by field name or json tag (case-insensitive)
		if strings.EqualFold(fieldName, property) ||
			strings.EqualFold(jsonName, property) ||
			strings.EqualFold(snakeToCamel(property), fieldName) {
			fieldVal := v.Field(i)
			return fieldVal.Interface(), nil
		}
	}

	return nil, fmt.Errorf("property '%s' not found in %T", property, obj)
}

// unwrapStructpbValue unwraps a structpb.Value to a Go native type
func (st *SymbolTable) unwrapStructpbValue(v *structpb.Value) (interface{}, error) {
	switch v := v.Kind.(type) {
	case *structpb.Value_NullValue:
		return nil, nil
	case *structpb.Value_NumberValue:
		return v.NumberValue, nil
	case *structpb.Value_StringValue:
		return v.StringValue, nil
	case *structpb.Value_BoolValue:
		return v.BoolValue, nil
	case *structpb.Value_StructValue:
		return v.StructValue, nil
	case *structpb.Value_ListValue:
		return v.ListValue, nil
	default:
		return nil, fmt.Errorf("unknown structpb value kind: %T", v)
	}
}

// getProtoProperty gets a property from a protobuf message
func (st *SymbolTable) getProtoProperty(msg proto.Message, property string) (interface{}, error) {
	// Use protobuf reflection
	reflect := msg.ProtoReflect()
	descriptor := reflect.Descriptor()

	// Find the field (case-insensitive)
	fields := descriptor.Fields()
	for i := 0; i < fields.Len(); i++ {
		field := fields.Get(i)
		fieldName := string(field.Name())
		jsonName := field.JSONName()

		if strings.EqualFold(fieldName, property) ||
			strings.EqualFold(jsonName, property) ||
			strings.EqualFold(snakeToCamel(property), fieldName) {
			value := reflect.Get(field)

			// Handle message types - need to unwrap them properly
			if field.Kind() == protoreflect.MessageKind {
				msgValue := value.Message()
				if !msgValue.IsValid() {
					return nil, nil
				}
				return msgValue.Interface(), nil
			}

			return value.Interface(), nil
		}
	}

	return nil, fmt.Errorf("property '%s' not found in proto message %T", property, msg)
}

// getJSONName extracts the json_name tag from a struct field
func getJSONName(field reflect.StructField) string {
	tag := field.Tag.Get("json")
	if tag == "" {
		return ""
	}
	// Handle "name,omitempty" format
	parts := strings.Split(tag, ",")
	return parts[0]
}

// snakeToCamel converts snake_case to CamelCase
func snakeToCamel(s string) string {
	parts := strings.Split(s, "_")
	for i := range parts {
		if len(parts[i]) > 0 {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// pbCostToStructpb converts a pb.Cost to a structpb.Struct for use in VariableValue
func pbCostToStructpb(cost *pb.Cost) *structpb.Struct {
	if cost == nil {
		return nil
	}
	return &structpb.Struct{
		Fields: map[string]*structpb.Value{
			"value":    structpb.NewNumberValue(cost.Value),
			"currency": structpb.NewStringValue(cost.Currency),
		},
	}
}

// protoMessageToStruct converts a proto message to a generic object (simplified)
func protoMessageToStruct(msg proto.Message) *structpb.Struct {
	// This is a simplified version - for complex messages we'd want full reflection
	return &structpb.Struct{
		Fields: map[string]*structpb.Value{
			"_type": structpb.NewStringValue(string(msg.ProtoReflect().Descriptor().FullName())),
		},
	}
}
