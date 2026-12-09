package semantic

import (
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
)

func TestNewSymbolTable(t *testing.T) {
	st := NewSymbolTable()

	if st == nil {
		t.Fatal("expected non-nil symbol table")
	}

	if st.symbols == nil {
		t.Fatal("expected initialized symbol map")
	}

	if st.Count() != 0 {
		t.Fatal("expected empty symbol table")
	}
}

func TestDefine(t *testing.T) {
	st := NewSymbolTable()

	symbols := []Symbol{
		{Name: "Button", DataType: "BOOL", Kind: ast.VariableInput},
		{Name: "Motor", DataType: "BOOL", Kind: ast.VariableOutput},
		{Name: "State", DataType: "BOOL", Kind: ast.VariableInternal},
	}

	for _, symbol := range symbols {
		if !st.Define(symbol) {
			t.Fatalf("failed to define %q", symbol.Name)
		}
	}

	if st.Count() != len(symbols) {
		t.Fatalf("got %d symbols, want %d", st.Count(), len(symbols))
	}
}

func TestDuplicateSymbols(t *testing.T) {
	st := NewSymbolTable()

	original := Symbol{
		Name:     "Motor",
		DataType: "BOOL",
		Kind:     ast.VariableOutput,
		Line:     3,
		Column:   5,
	}

	if !st.Define(original) {
		t.Fatal("failed to define original symbol")
	}

	for _, name := range []string{"Motor", "motor", "MOTOR", "MoToR"} {
		t.Run(name, func(t *testing.T) {
			duplicate := Symbol{
				Name: name,
				Kind: ast.VariableInput,
			}

			if st.Define(duplicate) {
				t.Fatal("duplicate symbol accepted")
			}

			got, ok := st.Lookup(name)

			if !ok || got != original {
				t.Fatal("original symbol was overwritten")
			}

			if st.Count() != 1 {
				t.Fatal("duplicate changed symbol count")
			}
		})
	}
}

func TestLookup(t *testing.T) {
	st := NewSymbolTable()

	original := Symbol{
		Name:     "Button",
		DataType: "BOOL",
		Kind:     ast.VariableInput,
		Line:     2,
		Column:   5,
	}

	st.Define(original)

	tests := []struct {
		name  string
		found bool
	}{
		{"Button", true},
		{"button", true},
		{"BUTTON", true},
		{"BuTtOn", true},
		{"Unknown", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := st.Lookup(tt.name)

			if ok != tt.found {
				t.Fatalf("found = %v, want %v", ok, tt.found)
			}

			want := Symbol{}

			if tt.found {
				want = original
			}

			if got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestCount(t *testing.T) {
	st := NewSymbolTable()

	names := []string{"A", "B", "C"}

	for i, name := range names {
		st.Define(Symbol{Name: name})

		if st.Count() != i+1 {
			t.Fatalf("got %d symbols, want %d", st.Count(), i+1)
		}
	}
}

func TestExists(t *testing.T) {
	st := NewSymbolTable()

	st.Define(Symbol{Name: "Motor"})

	tests := []struct {
		name string
		want bool
	}{
		{"Motor", true},
		{"motor", true},
		{"MOTOR", true},
		{"Unknown", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := st.Exists(tt.name); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
