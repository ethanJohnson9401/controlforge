package ast

import (
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

// Compile-time interface assertions.

var (
	_ Expression = (*Identifier)(nil)
	_ Expression = (*BooleanLiteral)(nil)
	_ Expression = (*UnaryExpression)(nil)
	_ Expression = (*BinaryExpression)(nil)
	_ Statement  = (*AssignmentStatement)(nil)
	_ Node       = (*VariableDeclaration)(nil)
	_ Node       = (*Program)(nil)
)

// ============================================================
// Test Helpers
// ============================================================

// tok constructs a token at a specified source location.
func tok(kind lexer.TokenType, literal string, line, column int) lexer.Token {
	return lexer.Token{
		Type:    kind,
		Literal: literal,
		Line:    line,
		Column:  column,
	}
}

// ident constructs an identifier node.
func ident(name string, line, column int) *Identifier {
	return &Identifier{
		Token: tok(lexer.TokenIdentifier, name, line, column),
		Value: name,
	}
}

// boolean constructs a Boolean literal while preserving its spelling.
func boolean(literal string, value bool, line, column int) *BooleanLiteral {
	kind := lexer.TokenFalse

	if value {
		kind = lexer.TokenTrue
	}

	return &BooleanLiteral{
		Token: tok(kind, literal, line, column),
		Value: value,
	}
}

// unary constructs a unary NOT expression.
func unary(right Expression, line, column int) *UnaryExpression {
	return &UnaryExpression{
		Token:    tok(lexer.TokenNot, "NOT", line, column),
		Operator: "NOT",
		Right:    right,
	}
}

// binary constructs a binary expression.
func binary(
	left Expression,
	operator string,
	kind lexer.TokenType,
	right Expression,
	line, column int,
) *BinaryExpression {
	return &BinaryExpression{
		Token:    tok(kind, operator, line, column),
		Left:     left,
		Operator: operator,
		Right:    right,
	}
}

// assignment constructs an assignment statement.
func assignment(
	target *Identifier,
	value Expression,
	line, column int,
) *AssignmentStatement {
	return &AssignmentStatement{
		Token:  tok(lexer.TokenAssign, ":=", line, column),
		Target: target,
		Value:  value,
	}
}

// declaration constructs a Boolean variable declaration.
func declaration(
	name string,
	kind VariableKind,
	line, column int,
) *VariableDeclaration {
	id := ident(name, line, column)

	return &VariableDeclaration{
		Token:    id.Token,
		Name:     id,
		DataType: "BOOL",
		Kind:     kind,
	}
}

// program constructs the root AST node.
func program(
	name string,
	declarations []*VariableDeclaration,
	statements []Statement,
) *Program {
	return &Program{
		Token:        tok(lexer.TokenProgram, "PROGRAM", 1, 1),
		Name:         ident(name, 1, 9),
		Declarations: declarations,
		Statements:   statements,
	}
}

// assertNode verifies the methods shared by every AST node.
func assertNode(
	t *testing.T,
	node Node,
	literal, representation string,
	line, column int,
) {
	t.Helper()

	if got := node.TokenLiteral(); got != literal {
		t.Errorf("TokenLiteral() = %q, want %q", got, literal)
	}

	if got := node.String(); got != representation {
		t.Errorf("String() = %q, want %q", got, representation)
	}

	if got := node.Line(); got != line {
		t.Errorf("Line() = %d, want %d", got, line)
	}

	if got := node.Column(); got != column {
		t.Errorf("Column() = %d, want %d", got, column)
	}
}

// assertEqual verifies two comparable values.
func assertEqual[T comparable](t *testing.T, field string, got, want T) {
	t.Helper()

	if got != want {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}

// ============================================================
// Expression Tests
// ============================================================

func TestIdentifier(t *testing.T) {
	node := ident("Motor", 5, 3)

	assertNode(t, node, "Motor", "Motor", 5, 3)
}

func TestBooleanLiteral(t *testing.T) {
	tests := []struct {
		literal string
		value   bool
		want    string
	}{
		{"TRUE", true, "TRUE"},
		{"True", true, "TRUE"},
		{"true", true, "TRUE"},
		{"FALSE", false, "FALSE"},
		{"False", false, "FALSE"},
		{"false", false, "FALSE"},
	}

	for _, tt := range tests {
		t.Run(tt.literal, func(t *testing.T) {
			node := boolean(tt.literal, tt.value, 8, 4)

			assertNode(t, node, tt.literal, tt.want, 8, 4)
		})
	}
}

func TestUnaryExpression(t *testing.T) {
	button := ident("Button", 10, 9)

	tests := []struct {
		name  string
		right Expression
		want  string
	}{
		{
			"identifier",
			button,
			"(NOT Button)",
		},
		{
			"true",
			boolean("True", true, 10, 9),
			"(NOT TRUE)",
		},
		{
			"false",
			boolean("False", false, 10, 9),
			"(NOT FALSE)",
		},
		{
			"nested unary",
			unary(ident("Button", 10, 13), 10, 9),
			"(NOT (NOT Button))",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := unary(tt.right, 10, 5)

			assertNode(t, node, "NOT", tt.want, 10, 5)
		})
	}
}

func TestBinaryExpression(t *testing.T) {
	a := ident("A", 10, 1)
	b := ident("B", 10, 9)
	c := ident("C", 10, 15)

	tests := []struct {
		name     string
		left     Expression
		operator string
		kind     lexer.TokenType
		right    Expression
		want     string
	}{
		{
			"AND",
			a, "AND", lexer.TokenAnd, b,
			"(A AND B)",
		},
		{
			"OR",
			a, "OR", lexer.TokenOr, b,
			"(A OR B)",
		},
		{
			"XOR",
			a, "XOR", lexer.TokenXor, b,
			"(A XOR B)",
		},
		{
			"boolean operands",
			boolean("TRUE", true, 10, 1),
			"AND",
			lexer.TokenAnd,
			boolean("FALSE", false, 10, 9),
			"(TRUE AND FALSE)",
		},
		{
			"nested unary",
			a,
			"AND",
			lexer.TokenAnd,
			unary(b, 10, 9),
			"(A AND (NOT B))",
		},
		{
			"nested binary",
			binary(a, "OR", lexer.TokenOr, b, 10, 3),
			"AND",
			lexer.TokenAnd,
			c,
			"((A OR B) AND C)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := binary(
				tt.left,
				tt.operator,
				tt.kind,
				tt.right,
				10, 5,
			)

			assertNode(t, node, tt.operator, tt.want, 10, 5)
		})
	}
}

// ============================================================
// Statement Tests
// ============================================================

func TestAssignmentStatement(t *testing.T) {
	motor := ident("Motor", 12, 1)
	button := ident("Button", 12, 10)
	limitSwitch := ident("LimitSwitch", 12, 21)

	tests := []struct {
		name  string
		value Expression
		want  string
	}{
		{
			"boolean assignment",
			boolean("TRUE", true, 12, 10),
			"Motor := TRUE;",
		},
		{
			"identifier assignment",
			button,
			"Motor := Button;",
		},
		{
			"unary assignment",
			unary(button, 12, 10),
			"Motor := (NOT Button);",
		},
		{
			"binary assignment",
			binary(
				button, "AND", lexer.TokenAnd,
				limitSwitch, 12, 17,
			),
			"Motor := (Button AND LimitSwitch);",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := assignment(motor, tt.value, 12, 7)

			// The statement begins at the target, not the operator.
			assertNode(t, node, ":=", tt.want, 12, 1)
		})
	}
}

// ============================================================
// Declaration Tests
// ============================================================

func TestVariableDeclaration(t *testing.T) {
	tests := []struct {
		name string
		kind VariableKind
		want string
	}{
		{"Running", VariableInternal, "Running: BOOL;"},
		{"Button", VariableInput, "Button: BOOL;"},
		{"Motor", VariableOutput, "Motor: BOOL;"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := declaration(tt.name, tt.kind, 6, 5)

			assertNode(t, node, tt.name, tt.want, 6, 5)

			assertEqual(t, "Kind", node.Kind, tt.kind)
			assertEqual(t, "DataType", node.DataType, "BOOL")
		})
	}
}

// ============================================================
// Program Tests
// ============================================================

func TestProgram(t *testing.T) {
	tests := []struct {
		name string
		node *Program
		want string
	}{
		{
			name: "empty program",
			node: program("Empty", nil, nil),
			want: `
PROGRAM Empty

END_PROGRAM
`,
		},
		{
			name: "internal variables",
			node: program(
				"Example",
				[]*VariableDeclaration{
					declaration("Running", VariableInternal, 4, 5),
				},
				nil,
			),
			want: `
PROGRAM Example

VAR
    Running: BOOL;
END_VAR

END_PROGRAM
`,
		},
		{
			name: "input and output variables",
			node: program(
				"Controller",
				[]*VariableDeclaration{
					declaration("Button", VariableInput, 4, 5),
					declaration("Motor", VariableOutput, 8, 5),
				},
				nil,
			),
			want: `
PROGRAM Controller

VAR_INPUT
    Button: BOOL;
END_VAR

VAR_OUTPUT
    Motor: BOOL;
END_VAR

END_PROGRAM
`,
		},
		{
			name: "declaration ordering",
			node: program(
				"Ordered",
				[]*VariableDeclaration{
					declaration("Motor", VariableOutput, 4, 5),
					declaration("Button", VariableInput, 8, 5),
					declaration("Running", VariableInternal, 12, 5),
					declaration("LimitSwitch", VariableInput, 16, 5),
				},
				nil,
			),
			want: `
PROGRAM Ordered

VAR
    Running: BOOL;
END_VAR

VAR_INPUT
    Button: BOOL;
    LimitSwitch: BOOL;
END_VAR

VAR_OUTPUT
    Motor: BOOL;
END_VAR

END_PROGRAM
`,
		},
		{
			name: "statements without declarations",
			node: program(
				"StatementsOnly",
				nil,
				[]Statement{
					assignment(
						ident("Motor", 3, 1),
						boolean("TRUE", true, 3, 10),
						3, 7,
					),
				},
			),
			want: `
PROGRAM StatementsOnly

Motor := TRUE;

END_PROGRAM
`,
		},
		{
			name: "multiple statements",
			node: program(
				"Multiple",
				[]*VariableDeclaration{
					declaration("Motor", VariableOutput, 4, 5),
					declaration("Light", VariableOutput, 5, 5),
				},
				[]Statement{
					assignment(
						ident("Motor", 8, 1),
						boolean("TRUE", true, 8, 10),
						8, 7,
					),
					assignment(
						ident("Light", 9, 1),
						boolean("FALSE", false, 9, 10),
						9, 7,
					),
				},
			),
			want: `
PROGRAM Multiple

VAR_OUTPUT
    Motor: BOOL;
    Light: BOOL;
END_VAR

Motor := TRUE;
Light := FALSE;

END_PROGRAM
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := strings.TrimPrefix(tt.want, "\n")

			assertNode(t, tt.node, "PROGRAM", want, 1, 1)
		})
	}
}

// ============================================================
// Integration Tests
// ============================================================

func TestCompleteAST(t *testing.T) {
	node := program(
		"Sorter",
		[]*VariableDeclaration{
			declaration("Button", VariableInput, 4, 5),
			declaration("LimitSwitch", VariableInput, 5, 5),
			declaration("Motor", VariableOutput, 9, 5),
		},
		[]Statement{
			assignment(
				ident("Motor", 12, 1),
				binary(
					ident("Button", 12, 10),
					"AND",
					lexer.TokenAnd,
					unary(
						ident("LimitSwitch", 12, 25),
						12, 21,
					),
					12, 17,
				),
				12, 7,
			),
		},
	)

	want := `PROGRAM Sorter

VAR_INPUT
    Button: BOOL;
    LimitSwitch: BOOL;
END_VAR

VAR_OUTPUT
    Motor: BOOL;
END_VAR

Motor := (Button AND (NOT LimitSwitch));

END_PROGRAM
`

	assertNode(t, node, "PROGRAM", want, 1, 1)

	assertEqual(t, "Declaration count", len(node.Declarations), 3)
	assertEqual(t, "Statement count", len(node.Statements), 1)
}
