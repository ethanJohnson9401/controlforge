package codegen

import (
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
	"github.com/ethanJohnson9401/controlforge/internal/parser"
	"github.com/ethanJohnson9401/controlforge/internal/semantic"
)

func parseProgram(t *testing.T, source string) *ast.Program {
	t.Helper()

	p := parser.New(lexer.New(source))
	program := p.ParseProgram()

	if program == nil || len(p.Errors()) != 0 {
		t.Fatalf("parser errors: %v", p.Errors())
	}

	a := semantic.New()

	if !a.Analyze(program) {
		t.Fatalf("semantic errors: %v", a.Errors())
	}

	return program
}

func TestNewGenerator(t *testing.T) {
	g := New()

	if g == nil {
		t.Fatal("expected non-nil generator")
	}

	if g.String() != "" {
		t.Error("expected empty output")
	}

	if len(g.Errors()) != 0 {
		t.Error("expected no errors")
	}
}

func TestOutputBuffer(t *testing.T) {
	g := New()

	g.write("Hello")
	g.writeLine(" World")
	g.writeLine("")

	want := "Hello World\n\n"

	if got := g.String(); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestTranslateDataType(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"BOOL", "bool"},
		{"bool", "bool"},
		{"Bool", "bool"},
		{"INT", "int16_t"},
		{"DINT", "int32_t"},
		{"REAL", "float"},
		{"LREAL", "double"},
		{"UNKNOWN", ""},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			g := New()

			got := g.translateDataType(tt.input)

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}

			if tt.want == "" && len(g.Errors()) != 1 {
				t.Error("expected unsupported type diagnostic")
			}

			if tt.want != "" && len(g.Errors()) != 0 {
				t.Errorf("unexpected errors: %v", g.Errors())
			}
		})
	}
}

func TestNormalizeIdentifier(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Motor", "cf_var_motor"},
		{"MOTOR", "cf_var_motor"},
		{"motor", "cf_var_motor"},
		{"LimitSwitch", "cf_var_limitswitch"},
		{"class", "cf_var_class"},
		{"loop", "cf_var_loop"},
		{"setup", "cf_var_setup"},
		{"digitalWrite", "cf_var_digitalwrite"},
		{"Sensor_1", "cf_encoded_73656e736f725f31"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			g := New()

			if got := g.normalizeIdentifier(tt.input); got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestGenerateDeclaration(t *testing.T) {
	tests := []struct {
		dataType string
		want     string
	}{
		{"BOOL", "bool cf_var_motor = false;\n"},
		{"INT", "int16_t cf_var_motor = 0;\n"},
		{"DINT", "int32_t cf_var_motor = 0;\n"},
		{"REAL", "float cf_var_motor = 0;\n"},
		{"LREAL", "double cf_var_motor = 0;\n"},
		{"UNKNOWN", ""},
	}

	for _, tt := range tests {
		t.Run(tt.dataType, func(t *testing.T) {
			g := New()

			decl := &ast.VariableDeclaration{
				Name: &ast.Identifier{
					Value: "Motor",
				},
				DataType: tt.dataType,
				Kind:     ast.VariableInternal,
			}

			g.generateDeclaration(decl)

			if got := g.String(); got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}

			if tt.want == "" && len(g.Errors()) != 1 {
				t.Error("expected declaration error")
			}
		})
	}
}

func TestGenerateExpression(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"TRUE", "true"},
		{"FALSE", "false"},
		{"Button", "cf_var_button"},
		{"BUTTON", "cf_var_button"},
		{"NOT TRUE", "(!true)"},
		{"NOT FALSE", "(!false)"},
		{"NOT Button", "(!cf_var_button)"},
		{"NOT NOT Button", "(!(!cf_var_button))"},
		{"TRUE AND FALSE", "(true && false)"},
		{"TRUE OR FALSE", "(true || false)"},
		{"TRUE XOR FALSE", "(true != false)"},
		{
			"Button AND NOT LimitSwitch",
			"(cf_var_button && (!cf_var_limitswitch))",
		},
		{
			"NOT (Button OR LimitSwitch)",
			"(!(cf_var_button || cf_var_limitswitch))",
		},
		{
			"TRUE OR FALSE AND TRUE",
			"(true || (false && true))",
		},
		{
			"(TRUE OR FALSE) AND TRUE",
			"((true || false) && true)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			source := "PROGRAM Test\n" +
				"VAR\n" +
				"Motor : BOOL;\n" +
				"Button : BOOL;\n" +
				"LimitSwitch : BOOL;\n" +
				"END_VAR\n" +
				"Motor := " + tt.input + ";\n" +
				"END_PROGRAM"

			program := parseProgram(t, source)

			stmt := program.Statements[0].(*ast.AssignmentStatement)

			g := New()

			got := g.generateExpression(stmt.Value)

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}

			if len(g.Errors()) != 0 {
				t.Errorf("unexpected errors: %v", g.Errors())
			}
		})
	}
}

func TestInvalidExpressions(t *testing.T) {
	tests := []struct {
		name       string
		expression ast.Expression
		wantErrors int
	}{
		{
			name:       "nil expression",
			expression: nil,
			wantErrors: 1,
		},
		{
			name: "unsupported unary operator",
			expression: &ast.UnaryExpression{
				Operator: "INVALID",
				Right: &ast.BooleanLiteral{
					Value: true,
				},
			},
			wantErrors: 1,
		},
		{
			name: "unsupported binary operator",
			expression: &ast.BinaryExpression{
				Operator: "INVALID",
				Left: &ast.BooleanLiteral{
					Value: true,
				},
				Right: &ast.BooleanLiteral{
					Value: false,
				},
			},
			wantErrors: 1,
		},
		{
			name: "invalid unary operand",
			expression: &ast.UnaryExpression{
				Operator: "NOT",
				Right:    nil,
			},
			wantErrors: 1,
		},
		{
			name: "invalid binary operands",
			expression: &ast.BinaryExpression{
				Operator: "AND",
				Left:     nil,
				Right:    nil,
			},
			wantErrors: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New()

			if got := g.generateExpression(tt.expression); got != "" {
				t.Errorf("expected empty output, got %q", got)
			}

			if len(g.Errors()) != tt.wantErrors {
				t.Errorf("expected %d errors, got %v",
					tt.wantErrors, g.Errors())
			}
		})
	}
}

func TestGenerateAssignment(t *testing.T) {
	g := New()

	stmt := &ast.AssignmentStatement{
		Target: &ast.Identifier{
			Value: "Motor",
		},
		Value: &ast.BooleanLiteral{
			Value: true,
		},
	}

	g.generateAssignment(stmt)

	want := "    cf_var_motor = true;\n"

	if got := g.String(); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestInvalidAssignment(t *testing.T) {
	g := New()

	stmt := &ast.AssignmentStatement{
		Target: &ast.Identifier{
			Value: "Motor",
		},
		Value: nil,
	}

	g.generateAssignment(stmt)

	if g.String() != "" {
		t.Error("invalid assignment generated output")
	}

	if len(g.Errors()) != 1 {
		t.Error("expected one diagnostic")
	}
}

func TestNilStatement(t *testing.T) {
	g := New()
	g.generateStatement(nil)

	if len(g.Errors()) != 1 {
		t.Error("expected nil statement diagnostic")
	}

	if g.String() != "" {
		t.Error("unexpected generated output")
	}
}

func TestGenerateSetup(t *testing.T) {
	g := New()
	g.generateSetup()

	want := "void setup() {\n}\n\n"

	if got := g.String(); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestGenerateEmptyLoop(t *testing.T) {
	g := New()
	g.generateLoop(nil)

	want := "void loop() {\n}\n"

	if got := g.String(); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestGenerateProgram(t *testing.T) {
	source := `PROGRAM Sorter

VAR_INPUT
    Button : BOOL;
    LimitSwitch : BOOL;
END_VAR

VAR_OUTPUT
    Motor : BOOL;
END_VAR

Motor := Button AND NOT LimitSwitch;

END_PROGRAM`

	want := `#include <Arduino.h>

bool cf_var_button = false;
bool cf_var_limitswitch = false;
bool cf_var_motor = false;

void setup() {
}

void loop() {
    cf_var_motor = (cf_var_button && (!cf_var_limitswitch));
}
`

	program := parseProgram(t, source)
	g := New()

	if !g.Generate(program) {
		t.Fatalf("generation failed: %v", g.Errors())
	}

	if got := g.String(); got != want {
		t.Errorf("expected:\n%s\nactual:\n%s", want, got)
	}
}

func TestGenerateEmptyProgram(t *testing.T) {
	program := parseProgram(t, "PROGRAM Empty END_PROGRAM")
	g := New()

	if !g.Generate(program) {
		t.Fatalf("generation failed: %v", g.Errors())
	}

	want := "#include <Arduino.h>\n\n\n" +
		"void setup() {\n}\n\n" +
		"void loop() {\n}\n"

	if got := g.String(); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestGenerateNilProgram(t *testing.T) {
	g := New()

	if g.Generate(nil) {
		t.Error("nil program should fail")
	}

	if len(g.Errors()) != 1 {
		t.Error("expected nil program diagnostic")
	}

	if g.String() != "" {
		t.Error("expected empty output")
	}
}

func TestGeneratorReset(t *testing.T) {
	first := parseProgram(t,
		"PROGRAM First VAR Motor : BOOL; END_VAR END_PROGRAM")

	second := parseProgram(t,
		"PROGRAM Second VAR Button : BOOL; END_VAR END_PROGRAM")

	g := New()

	if !g.Generate(first) {
		t.Fatal(g.Errors())
	}

	if g.Generate(nil) {
		t.Fatal("nil program unexpectedly succeeded")
	}

	if !g.Generate(second) {
		t.Fatal(g.Errors())
	}

	if strings.Contains(g.String(), "cf_var_motor") {
		t.Error("previous output was not reset")
	}

	if !strings.Contains(g.String(), "cf_var_button") {
		t.Error("new declaration missing")
	}

	if len(g.Errors()) != 0 {
		t.Error("previous errors were not reset")
	}

	if strings.Count(g.String(), "#include <Arduino.h>") != 1 {
		t.Error("unexpected duplicate header")
	}
}

func TestNormalizeIdentifierEncoding(t *testing.T) {
	tests := []struct {
		name     string
		expected string
	}{
		{"Motor", "cf_var_motor"},
		{"MOTOR", "cf_var_motor"},
		{"motor", "cf_var_motor"},
		{"MoToR", "cf_var_motor"},
		{"Button1", "cf_var_button1"},
		{"_Motor", "cf_encoded_5f6d6f746f72"},
		{"A_B", "cf_encoded_615f62"},
		{"a_b", "cf_encoded_615f62"},
		{"A__B", "cf_encoded_615f5f62"},
		{"AB", "cf_var_ab"},
		{"_", "cf_encoded_5f"},
		{"__", "cf_encoded_5f5f"},
		{"A_", "cf_encoded_615f"},
		{"_A", "cf_encoded_5f61"},
		{"class", "cf_var_class"},
		{"int", "cf_var_int"},
		{"bool", "cf_var_bool"},
		{"setup", "cf_var_setup"},
		{"loop", "cf_var_loop"},
		{"digitalRead", "cf_var_digitalread"},
		{"digitalWrite", "cf_var_digitalwrite"},
		{"pinMode", "cf_var_pinmode"},
	}

	g := New()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := g.normalizeIdentifier(tt.name)

			if actual != tt.expected {
				t.Errorf(
					"expected %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}

// Ensure generated identifiers avoid reserved
// C++ underscore patterns.
func TestNormalizeIdentifierSafety(t *testing.T) {
	names := []string{
		"_",
		"__",
		"___",
		"_Motor",
		"Motor_",
		"Motor__Speed",
		"A_B_C",
		"__Internal__",
		"Class",
		"Motor123",
	}

	g := New()

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			result := g.normalizeIdentifier(name)

			if strings.Contains(result, "__") {
				t.Errorf(
					"reserved double underscore in %q",
					result,
				)
			}

			if strings.HasPrefix(result, "_") {
				t.Errorf(
					"unexpected leading underscore in %q",
					result,
				)
			}

			if !strings.HasPrefix(result, "cf_var_") &&
				!strings.HasPrefix(result, "cf_encoded_") {
				t.Errorf(
					"unexpected identifier namespace: %q",
					result,
				)
			}
		})
	}
}

// Distinct Structured Text identifiers must not
// collide after C++ identifier generation.
func TestNormalizeIdentifierCollisions(t *testing.T) {
	names := []string{
		"A",
		"A_",
		"_A",
		"AB",
		"A_B",
		"A__B",
		"_AB",
		"AB_",
		"__AB",
		"615f62",
		"cf_var_a",
		"cf_encoded_615f62",
		"Motor",
		"Motor1",
		"Motor_1",
		"Motor__1",
	}

	g := New()
	used := make(map[string]string)

	for _, name := range names {
		result := g.normalizeIdentifier(name)

		if previous, exists := used[result]; exists {
			t.Errorf(
				"identifier collision: %q and %q generated %q",
				previous,
				name,
				result,
			)
		}

		used[result] = name
	}
}

// Different capitalization must preserve the same
// Structured Text variable identity.
func TestNormalizeIdentifierCaseEquivalence(t *testing.T) {
	groups := [][]string{
		{"Motor", "MOTOR", "motor", "MoToR"},
		{"A_B", "a_b", "A_b", "a_B"},
		{"_Sensor", "_SENSOR", "_sensor"},
		{"Limit__Switch", "LIMIT__SWITCH", "limit__switch"},
	}

	g := New()

	for _, group := range groups {
		expected := g.normalizeIdentifier(group[0])

		for _, name := range group {
			actual := g.normalizeIdentifier(name)

			if actual != expected {
				t.Errorf(
					"case mismatch: %q generated %q, expected %q",
					name,
					actual,
					expected,
				)
			}
		}
	}
}
