package semantic

import "github.com/ethanJohnson9401/controlforge/internal/ast"

type Symbol struct {
	Name     string
	DataType string
	Kind     ast.VariableKind
	Line     int
	Column   int
}
