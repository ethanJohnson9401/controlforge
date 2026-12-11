package parser

import (
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

// Test helpers.

func newParser(source string) *Parser {
	return New(lexer.New(source))
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()

	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func assertNoErrors(t *testing.T, p *Parser) {
	t.Helper()

	if len(p.Errors()) != 0 {
		t.Fatalf("unexpected parser errors: %v", p.Errors())
	}
}

func assertError(t *testing.T, p *Parser, expected string) {
	t.Helper()

	errors := p.Errors()

	if len(errors) != 1 {
		t.Fatalf("expected one error, got %v", errors)
	}

	assertEqual(t, errors[0], expected)
}

// Parser initialization and token navigation.

func TestNew(t *testing.T) {
	p := newParser("A AND B")

	assertEqual(t, p.currentToken.Type, lexer.TokenIdentifier)
	assertEqual(t, p.currentToken.Literal, "A")
	assertEqual(t, p.peekToken.Type, lexer.TokenAnd)

	assertNoErrors(t, p)
}

func TestEmptyParser(t *testing.T) {
	p := newParser("")

	assertEqual(t, p.currentToken.Type, lexer.TokenEOF)
	assertEqual(t, p.peekToken.Type, lexer.TokenEOF)
}

func TestNextToken(t *testing.T) {
	p := newParser("A AND B")

	tests := []struct {
		current lexer.TokenType
		peek    lexer.TokenType
	}{
		{lexer.TokenAnd, lexer.TokenIdentifier},
		{lexer.TokenIdentifier, lexer.TokenEOF},
		{lexer.TokenEOF, lexer.TokenEOF},
	}

	for _, tt := range tests {
		p.nextToken()

		assertEqual(t, p.currentToken.Type, tt.current)
		assertEqual(t, p.peekToken.Type, tt.peek)
	}
}

func TestTokenComparisons(t *testing.T) {
	p := newParser("A AND B")

	assertEqual(t, p.currentTokenIs(lexer.TokenIdentifier), true)
	assertEqual(t, p.currentTokenIs(lexer.TokenAnd), false)
	assertEqual(t, p.peekTokenIs(lexer.TokenAnd), true)
	assertEqual(t, p.peekTokenIs(lexer.TokenIdentifier), false)
}

func TestExpectPeek(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		p := newParser("A : BOOL")

		assertEqual(t, p.expectPeek(lexer.TokenColon), true)
		assertEqual(t, p.currentToken.Type, lexer.TokenColon)
		assertEqual(t, p.peekToken.Type, lexer.TokenBool)

		assertNoErrors(t, p)
	})

	t.Run("failure", func(t *testing.T) {
		p := newParser("A BOOL")

		current := p.currentToken
		peek := p.peekToken

		assertEqual(t, p.expectPeek(lexer.TokenColon), false)

		// Failed validation must not advance tokens.
		assertEqual(t, p.currentToken, current)
		assertEqual(t, p.peekToken, peek)

		assertError(t, p,
			"1:3: expected next token to be COLON, got BOOL instead")
	})
}

func TestCurrentError(t *testing.T) {
	p := newParser("\n  TRUE")

	p.currentError("identifier")

	assertError(t, p,
		"2:3: expected identifier, got TRUE instead")
}

// Operator precedence.

func TestPrecedence(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"OR", precedenceOr},
		{"XOR", precedenceXor},
		{"AND", precedenceAnd},
		{"NOT", precedenceLowest},
		{"TRUE", precedenceLowest},
		{"Motor", precedenceLowest},
		{";", precedenceLowest},
		{"", precedenceLowest},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := newParser(tt.input)

			assertEqual(t, p.currentPrecedence(), tt.want)
		})
	}
}

func TestPeekPrecedence(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"A OR", precedenceOr},
		{"A XOR", precedenceXor},
		{"A AND", precedenceAnd},
		{"A B", precedenceLowest},
		{"A ;", precedenceLowest},
		{"A", precedenceLowest},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := newParser(tt.input)

			assertEqual(t, p.peekPrecedence(), tt.want)
		})
	}
}

// Basic expressions.

func TestParseIdentifier(t *testing.T) {
	p := newParser("\n  Motor")

	expression := p.parseIdentifier()

	identifier, ok := expression.(*ast.Identifier)

	if !ok {
		t.Fatalf("expected Identifier, got %T", expression)
	}

	assertEqual(t, identifier.Value, "Motor")
	assertEqual(t, identifier.TokenLiteral(), "Motor")
	assertEqual(t, identifier.Line(), 2)
	assertEqual(t, identifier.Column(), 3)

	assertNoErrors(t, p)
}

func TestParseBooleanLiteral(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"TRUE", true},
		{"true", true},
		{"True", true},
		{"FALSE", false},
		{"false", false},
		{"False", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := newParser(tt.input)

			expression := p.parseBooleanLiteral()

			value, ok := expression.(*ast.BooleanLiteral)

			if !ok {
				t.Fatalf("expected BooleanLiteral, got %T", expression)
			}

			assertEqual(t, value.Value, tt.want)
			assertEqual(t, value.TokenLiteral(), tt.input)

			assertNoErrors(t, p)
		})
	}
}

// Pratt expressions, precedence, and grouping.

func TestParseExpression(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"A", "A"},
		{"TRUE", "TRUE"},
		{"false", "FALSE"},

		// Unary expressions.
		{"NOT A", "(NOT A)"},
		{"not TRUE", "(NOT TRUE)"},
		{"NOT NOT A", "(NOT (NOT A))"},

		// Binary expressions.
		{"A AND B", "(A AND B)"},
		{"A OR B", "(A OR B)"},
		{"A XOR B", "(A XOR B)"},
		{"TRUE and false", "(TRUE AND FALSE)"},

		// Precedence.
		{"A OR B AND C", "(A OR (B AND C))"},
		{"A AND B OR C", "((A AND B) OR C)"},
		{"A OR B XOR C", "(A OR (B XOR C))"},
		{"A XOR B AND C", "(A XOR (B AND C))"},
		{"A AND B XOR C OR D", "(((A AND B) XOR C) OR D)"},
		{"A OR B XOR C AND D", "(A OR (B XOR (C AND D)))"},
		{"NOT A AND B", "((NOT A) AND B)"},
		{"A AND NOT B", "(A AND (NOT B))"},
		{"A OR NOT B AND C", "(A OR ((NOT B) AND C))"},

		// Left associativity.
		{"A AND B AND C", "((A AND B) AND C)"},
		{"A OR B OR C", "((A OR B) OR C)"},
		{"A XOR B XOR C", "((A XOR B) XOR C)"},

		// Grouped expressions.
		{"(A)", "A"},
		{"((A))", "A"},
		{"(A OR B) AND C", "((A OR B) AND C)"},
		{"A AND (B OR C)", "(A AND (B OR C))"},
		{"NOT (A AND B)", "(NOT (A AND B))"},
		{"(A OR B) AND (C XOR D)", "((A OR B) AND (C XOR D))"},
		{"NOT ((A OR B) AND C)", "(NOT ((A OR B) AND C))"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := newParser(tt.input)

			expression := p.parseExpression(precedenceLowest)

			assertNoErrors(t, p)

			if expression == nil {
				t.Fatal("expected expression, got nil")
			}

			assertEqual(t, expression.String(), tt.want)
			assertEqual(t, p.peekToken.Type, lexer.TokenEOF)
		})
	}
}

func TestInvalidExpressions(t *testing.T) {
	tests := []string{
		"",
		";",
		"AND",
		"NOT",
		"NOT ;",
		"NOT AND B",
		"A AND",
		"A AND ;",
		"A OR OR B",
		"A XOR NOT",
		"()",
		"(A",
		"(A AND B",
		"(A OR )",
		"NOT (A AND B",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			p := newParser(input)

			expression := p.parseExpression(precedenceLowest)

			if expression != nil {
				t.Fatalf("expected nil, got %T", expression)
			}

			assertEqual(t, len(p.Errors()), 1)
		})
	}
}

func TestBinaryExpressionStructure(t *testing.T) {
	p := newParser("A OR B AND NOT C")

	expression := p.parseExpression(precedenceLowest)

	assertNoErrors(t, p)

	root, ok := expression.(*ast.BinaryExpression)

	if !ok {
		t.Fatalf("expected BinaryExpression, got %T", expression)
	}

	assertEqual(t, root.Operator, "OR")
	assertEqual(t, root.Left.String(), "A")
	assertEqual(t, root.Line(), 1)
	assertEqual(t, root.Column(), 3)

	right, ok := root.Right.(*ast.BinaryExpression)

	if !ok {
		t.Fatalf("expected nested BinaryExpression, got %T", root.Right)
	}

	assertEqual(t, right.Operator, "AND")
	assertEqual(t, right.Left.String(), "B")

	unary, ok := right.Right.(*ast.UnaryExpression)

	if !ok {
		t.Fatalf("expected UnaryExpression, got %T", right.Right)
	}

	assertEqual(t, unary.Operator, "NOT")
	assertEqual(t, unary.Right.String(), "C")
}

// Assignment statements.

func TestParseAssignmentStatement(t *testing.T) {
	tests := []struct {
		input  string
		target string
		value  string
	}{
		{"Motor := TRUE;", "Motor", "TRUE"},
		{"Motor := Button;", "Motor", "Button"},
		{"Light := NOT Motor;", "Light", "(NOT Motor)"},
		{"Motor := A AND B;", "Motor", "(A AND B)"},
		{"Motor := (A OR B) AND C;", "Motor", "((A OR B) AND C)"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := newParser(tt.input)

			statement := p.parseAssignmentStatement()

			assertNoErrors(t, p)

			assignment, ok := statement.(*ast.AssignmentStatement)

			if !ok {
				t.Fatalf("expected AssignmentStatement, got %T", statement)
			}

			assertEqual(t, assignment.Target.Value, tt.target)
			assertEqual(t, assignment.Value.String(), tt.value)
			assertEqual(t, assignment.TokenLiteral(), ":=")
			assertEqual(t, p.currentToken.Type, lexer.TokenSemicolon)
		})
	}
}

func TestInvalidAssignments(t *testing.T) {
	tests := []string{
		"Motor TRUE;",
		"Motor : TRUE;",
		"Motor := ;",
		"Motor := TRUE",
		"Motor := NOT;",
		"Motor := A AND;",
		"Motor := (A OR B;",
		"Motor := A B;",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			p := newParser(input)

			if statement := p.parseAssignmentStatement(); statement != nil {
				t.Fatalf("expected nil, got %T", statement)
			}

			assertEqual(t, len(p.Errors()), 1)
		})
	}
}

// Variable declarations.

func TestParseVariableDeclaration(t *testing.T) {
	tests := []struct {
		input string
		name  string
		kind  ast.VariableKind
	}{
		{"Button : BOOL;", "Button", ast.VariableInput},
		{"Motor : bool;", "Motor", ast.VariableOutput},
		{"State : Bool;", "State", ast.VariableInternal},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := newParser(tt.input)

			declaration := p.parseVariableDeclaration(tt.kind)

			assertNoErrors(t, p)

			if declaration == nil {
				t.Fatal("expected declaration")
			}

			assertEqual(t, declaration.Name.Value, tt.name)
			assertEqual(t, declaration.DataType, "BOOL")
			assertEqual(t, declaration.Kind, tt.kind)
			assertEqual(t, declaration.TokenLiteral(), tt.name)
			assertEqual(t, p.currentToken.Type, lexer.TokenSemicolon)
		})
	}
}

func TestInvalidVariableDeclarations(t *testing.T) {
	tests := []string{
		"Button BOOL;",
		"Button : UNKNOWN_TYPE;",
		"Button : ;",
		"Button : BOOL",
		"Button := BOOL;",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			p := newParser(input)

			if declaration := p.parseVariableDeclaration(ast.VariableInput); declaration != nil {
				t.Fatal("expected nil declaration")
			}

			assertEqual(t, len(p.Errors()), 1)
		})
	}
}

// Variable declaration blocks.

func TestParseVariableBlock(t *testing.T) {
	tests := []struct {
		input string
		kind  ast.VariableKind
		names []string
	}{
		{
			"VAR A : BOOL; B : BOOL; END_VAR",
			ast.VariableInternal,
			[]string{"A", "B"},
		},
		{
			"VAR_INPUT Button : BOOL; END_VAR",
			ast.VariableInput,
			[]string{"Button"},
		},
		{
			"VAR_OUTPUT Motor : BOOL; Light : BOOL; END_VAR",
			ast.VariableOutput,
			[]string{"Motor", "Light"},
		},
		{
			"VAR END_VAR",
			ast.VariableInternal,
			[]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := newParser(tt.input)

			declarations := p.parseVariableBlock()

			assertNoErrors(t, p)

			if declarations == nil {
				t.Fatal("expected non-nil declaration slice")
			}

			assertEqual(t, len(declarations), len(tt.names))

			for i, declaration := range declarations {
				assertEqual(t, declaration.Name.Value, tt.names[i])
				assertEqual(t, declaration.Kind, tt.kind)
				assertEqual(t, declaration.DataType, "BOOL")
			}

			assertEqual(t, p.currentToken.Type, lexer.TokenEndVar)
		})
	}
}

func TestInvalidVariableBlocks(t *testing.T) {
	tests := []string{
		"VAR",
		"VAR A : BOOL;",
		"VAR_INPUT TRUE : BOOL; END_VAR",
		"VAR_INPUT A : UNKNOWN_TYPE; END_VAR",
		"VAR_OUTPUT A : BOOL END_VAR",
		"VAR_OUTPUT A BOOL; END_VAR",
		"VAR ; END_VAR",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			p := newParser(input)

			if declarations := p.parseVariableBlock(); declarations != nil {
				t.Fatal("expected nil declaration slice")
			}

			assertEqual(t, len(p.Errors()), 1)
		})
	}
}

func TestInvalidVariableBlockKeyword(t *testing.T) {
	p := newParser("TRUE")

	if declarations := p.parseVariableBlock(); declarations != nil {
		t.Fatal("expected nil declaration slice")
	}
}

// Complete programs.

func TestParseEmptyProgram(t *testing.T) {
	p := newParser("PROGRAM Empty END_PROGRAM")

	program := p.ParseProgram()

	assertNoErrors(t, p)

	if program == nil {
		t.Fatal("expected program")
	}

	assertEqual(t, program.Name.Value, "Empty")
	assertEqual(t, len(program.Declarations), 0)
	assertEqual(t, len(program.Statements), 0)
	assertEqual(t, p.currentToken.Type, lexer.TokenEOF)
}

func TestParseCompleteProgram(t *testing.T) {
	source := `PROGRAM Sorter

VAR
    State : BOOL;
END_VAR

VAR_INPUT
    Button : BOOL;
    LimitSwitch : BOOL;
END_VAR

VAR_OUTPUT
    Motor : BOOL;
    Light : BOOL;
END_VAR

Motor := Button AND NOT LimitSwitch;
Light := Motor OR State;

END_PROGRAM`

	p := newParser(source)

	program := p.ParseProgram()

	assertNoErrors(t, p)

	if program == nil {
		t.Fatal("expected program")
	}

	assertEqual(t, program.Name.Value, "Sorter")
	assertEqual(t, program.TokenLiteral(), "PROGRAM")
	assertEqual(t, program.Line(), 1)
	assertEqual(t, program.Column(), 1)

	assertEqual(t, len(program.Declarations), 5)
	assertEqual(t, len(program.Statements), 2)

	names := []string{
		"State",
		"Button",
		"LimitSwitch",
		"Motor",
		"Light",
	}

	kinds := []ast.VariableKind{
		ast.VariableInternal,
		ast.VariableInput,
		ast.VariableInput,
		ast.VariableOutput,
		ast.VariableOutput,
	}

	for i, declaration := range program.Declarations {
		assertEqual(t, declaration.Name.Value, names[i])
		assertEqual(t, declaration.Kind, kinds[i])
		assertEqual(t, declaration.DataType, "BOOL")
	}

	assertEqual(t,
		program.Statements[0].String(),
		"Motor := (Button AND (NOT LimitSwitch));")

	assertEqual(t,
		program.Statements[1].String(),
		"Light := (Motor OR State);")

	assertEqual(t, p.currentToken.Type, lexer.TokenEOF)
}

func TestCaseInsensitiveKeywords(t *testing.T) {
	source := `program Test
var_input
    Button : bool;
end_var
var_output
    Motor : Bool;
end_var
Motor := not Button;
end_program`

	p := newParser(source)

	program := p.ParseProgram()

	assertNoErrors(t, p)

	if program == nil {
		t.Fatal("expected program")
	}

	assertEqual(t, program.Name.Value, "Test")
	assertEqual(t, program.Declarations[0].DataType, "BOOL")
	assertEqual(t, program.Statements[0].String(),
		"Motor := (NOT Button);")
}

func TestInvalidPrograms(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"empty source", ""},
		{"missing PROGRAM", "Test END_PROGRAM"},
		{"missing name", "PROGRAM END_PROGRAM"},
		{"invalid name", "PROGRAM TRUE END_PROGRAM"},
		{"missing END_PROGRAM", "PROGRAM Test"},
		{"missing END_VAR", "PROGRAM Test VAR A : BOOL;"},
		{"invalid declaration", "PROGRAM Test VAR A : UNKNOWN_TYPE; END_VAR END_PROGRAM"},
		{"invalid assignment", "PROGRAM Test A := ; END_PROGRAM"},
		{"missing semicolon", "PROGRAM Test A := TRUE END_PROGRAM"},
		{"unexpected token", "PROGRAM Test TRUE END_PROGRAM"},
		{"trailing content", "PROGRAM Test END_PROGRAM TRUE"},
		{"declaration after statement", "PROGRAM Test A := TRUE; VAR A : BOOL; END_VAR END_PROGRAM"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newParser(tt.input)

			if program := p.ParseProgram(); program != nil {
				t.Fatal("expected nil program")
			}

			assertEqual(t, len(p.Errors()), 1)
		})
	}
}

func TestProgramDiagnostics(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{
			"TRUE",
			"1:1: expected PROGRAM, got TRUE instead",
		},
		{
			"PROGRAM TRUE",
			"1:9: expected next token to be IDENTIFIER, got TRUE instead",
		},
		{
			"PROGRAM Test\nA := ;",
			"2:6: expected expression, got SEMICOLON instead",
		},
		{
			"PROGRAM Test\nVAR\nTRUE : BOOL;\nEND_VAR",
			"3:1: expected identifier, got TRUE instead",
		},
		{
			"PROGRAM Test\nVAR\nA : BOOL;\n",
			"4:1: expected END_VAR, got EOF instead",
		},
		{
			"PROGRAM Test\n",
			"2:1: expected END_PROGRAM, got EOF instead",
		},
		{
			"PROGRAM Test END_PROGRAM\nTRUE",
			"2:1: expected next token to be EOF, got TRUE instead",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := newParser(tt.input)

			if program := p.ParseProgram(); program != nil {
				t.Fatal("expected nil program")
			}

			assertError(t, p, tt.want)
		})
	}
}

func TestProgramRoundTrip(t *testing.T) {
	source := `PROGRAM Test
VAR_INPUT
    Button : BOOL;
END_VAR
VAR_OUTPUT
    Motor : BOOL;
END_VAR
Motor := NOT Button;
END_PROGRAM`

	first := newParser(source)

	program := first.ParseProgram()

	assertNoErrors(t, first)

	if program == nil {
		t.Fatal("expected program")
	}

	formatted := program.String()

	second := newParser(formatted)

	reparsed := second.ParseProgram()

	assertNoErrors(t, second)

	if reparsed == nil {
		t.Fatal("expected reparsed program")
	}

	assertEqual(t, reparsed.String(), formatted)
}
