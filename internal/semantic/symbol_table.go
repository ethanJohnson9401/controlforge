package semantic

import "strings"

type SymbolTable struct {
	symbols map[string]Symbol
}

func NewSymbolTable() *SymbolTable {
	return &SymbolTable{
		symbols: make(map[string]Symbol),
	}
}

func (st *SymbolTable) Define(symbol Symbol) bool {
	// Normalize the symbol's name.
	key := strings.ToUpper(symbol.Name)
	// Check whether the symbol already exists.
	_, ok := st.symbols[key]
	// Return false if it exists.
	if ok {
		return false
	}
	// Insert the symbol into the map.
	st.symbols[key] = symbol
	// Return true.
	return true
}

func (st *SymbolTable) Lookup(name string) (Symbol, bool) {
	key := strings.ToUpper(name)
	value, ok := st.symbols[key]
	return value, ok
}

func (st *SymbolTable) Count() int {
	return len(st.symbols)
}

func (st *SymbolTable) Exists(name string) bool {
	_, ok := st.Lookup(name)
	return ok
}
