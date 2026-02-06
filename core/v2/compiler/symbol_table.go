package compiler

import (
	"fmt"
	"strings"

	pb "github.com/va6996/travelingman/pb/v2"
)

// SymbolTable manages the state of variables during execution
type SymbolTable struct {
	variables map[string]*pb.VariableValue
	parent    *SymbolTable // For scoping (e.g. inside a loop or branch)
}

// NewSymbolTable creates a new symbol table
func NewSymbolTable(parent *SymbolTable) *SymbolTable {
	return &SymbolTable{
		variables: make(map[string]*pb.VariableValue),
		parent:    parent,
	}
}

// Set defined a variable in the current scope
func (st *SymbolTable) Set(name string, val *pb.VariableValue) {
	st.variables[name] = val
}

// Get retrieves a variable, checking parent scopes if not found
func (st *SymbolTable) Get(name string) (*pb.VariableValue, error) {
	if val, ok := st.variables[name]; ok {
		return val, nil
	}
	if st.parent != nil {
		return st.parent.Get(name)
	}
	return nil, fmt.Errorf("variable '%s' not found", name)
}

// ResolveReference resolves a dot-notation reference (e.g. "block1.output")
func (st *SymbolTable) ResolveReference(ref string) (*pb.VariableValue, error) {
	// 1. Try exact match (for flattened keys like "block_id.output_name")
	if val, err := st.Get(ref); err == nil {
		return val, nil
	}

	parts := strings.Split(ref, ".")
	if len(parts) == 1 {
		return st.Get(parts[0])
	}

	// Handle object property access (simplified for now)
	// First part is the base variable
	base, err := st.Get(parts[0])
	if err != nil {
		return nil, err
	}

	// TODO: deeply walk the object for parts[1:]
	// For now, just returning the base if it matches complex types logic later
	_ = base

	return nil, fmt.Errorf("property access not yet implemented for '%s'", ref)
}
