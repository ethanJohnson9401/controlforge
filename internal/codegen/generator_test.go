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
		{"Sensor_1", "cf_var_sensor_1"},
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
