package semantic

import (
	"reflect"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
	"github.com/ethanJohnson9401/controlforge/internal/parser"
)

func parseTestProgram(t *testing.T, source string) *ast.Program {
	t.Helper()

	p := parser.New(lexer.New(source))
	program := p.ParseProgram()

	if len(p.Errors()) > 0 || program == nil {
		t.Fatalf("parsing failed: %v", p.Errors())
	}

	return program
}

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name         string
		declarations string
		statements   string
		wantErrors   int
	}{
		{
			name: "empty program",
		},
		{
			name:         "valid assignment",
			declarations: "VAR Motor : BOOL; END_VAR",
			statements:   "Motor := TRUE;",
		},
		{
			name:         "case insensitive identifier",
			declarations: "VAR Motor : BOOL; END_VAR",
			statements:   "motor := TRUE;",
		},
		{
			name:         "unary expression",
			declarations: "VAR Motor : BOOL; END_VAR",
			statements:   "Motor := NOT FALSE;",
		},
		{
			name:         "binary expression",
			declarations: "VAR Motor : BOOL; END_VAR",
			statements:   "Motor := TRUE AND FALSE;",
		},
		{
			name:         "nested expression",
			declarations: "VAR Motor : BOOL; END_VAR",
			statements:   "Motor := NOT (TRUE AND FALSE) XOR TRUE;",
		},
		{
			name:         "valid input read",
			declarations: "VAR_INPUT Button : BOOL; END_VAR VAR_OUTPUT Motor : BOOL; END_VAR",
			statements:   "Motor := Button;",
		},
		{
			name:         "duplicate declaration",
			declarations: "VAR Motor : BOOL; Motor : BOOL; END_VAR",
			wantErrors:   1,
		},
		{
			name:         "case insensitive duplicate",
			declarations: "VAR Motor : BOOL; motor : BOOL; END_VAR",
			wantErrors:   1,
		},
		{
			name:         "duplicate across blocks",
			declarations: "VAR_INPUT Motor : BOOL; END_VAR VAR_OUTPUT Motor : BOOL; END_VAR",
			wantErrors:   1,
		},
		{
			name:       "undefined assignment target",
			statements: "Motor := TRUE;",
			wantErrors: 1,
		},
		{
			name:         "undefined expression identifier",
			declarations: "VAR Motor : BOOL; END_VAR",
			statements:   "Motor := Unknown;",
			wantErrors:   1,
		},
		{
			name:       "both sides undefined",
			statements: "UnknownA := UnknownB;",
			wantErrors: 2,
		},
		{
			name:         "undefined unary operand",
			declarations: "VAR Motor : BOOL; END_VAR",
			statements:   "Motor := NOT Unknown;",
			wantErrors:   1,
		},
		{
			name:         "undefined binary operands",
			declarations: "VAR Motor : BOOL; END_VAR",
			statements:   "Motor := UnknownA AND UnknownB;",
			wantErrors:   2,
		},
		{
			name:         "read only input",
			declarations: "VAR_INPUT Button : BOOL; END_VAR",
			statements:   "Button := TRUE;",
			wantErrors:   1,
		},
		{
			name:         "read only input and undefined expression",
			declarations: "VAR_INPUT Button : BOOL; END_VAR",
			statements:   "Button := Unknown;",
			wantErrors:   2,
		},
		{
			name:       "multiple invalid statements",
			statements: "UnknownA := TRUE; UnknownB := FALSE;",
			wantErrors: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := "PROGRAM Test\n" +
				tt.declarations + "\n" +
				tt.statements + "\nEND_PROGRAM"

			program := parseTestProgram(t, source)
			a := New()

			success := a.Analyze(program)

			if success != (tt.wantErrors == 0) {
				t.Errorf("unexpected success: %v", success)
			}

			if len(a.Errors()) != tt.wantErrors {
				t.Errorf("expected %d errors, got %d: %v",
					tt.wantErrors, len(a.Errors()), a.Errors())
			}
		})
	}
}

func TestAnalyzerReset(t *testing.T) {
	a := New()

	invalid := parseTestProgram(t, `
PROGRAM Invalid
VAR
    OldVariable : BOOL;
END_VAR
Unknown := TRUE;
END_PROGRAM
`)

	valid := parseTestProgram(t, `
PROGRAM Valid
VAR
    Motor : BOOL;
END_VAR
Motor := TRUE;
END_PROGRAM
`)

	if a.Analyze(invalid) {
		t.Fatal("expected invalid program to fail")
	}

	if !a.Analyze(valid) {
		t.Fatalf("expected valid program to succeed: %v", a.Errors())
	}

	if len(a.Errors()) != 0 {
		t.Error("diagnostics were not reset")
	}

	if a.symbols.Exists("OldVariable") {
		t.Error("old symbols were not removed")
	}

	if !a.symbols.Exists("Motor") {
		t.Error("new symbol was not registered")
	}
}

func TestSemanticDiagnostics(t *testing.T) {
	program := parseTestProgram(t, `PROGRAM Test
VAR
    Motor : BOOL;
    motor : BOOL;
END_VAR
Motor := Unknown;
END_PROGRAM`)

	a := New()
	a.Analyze(program)

	want := []string{
		`4:5: duplicate declaration of variable "motor"`,
		`6:10: undefined variable "Unknown"`,
	}

	if !reflect.DeepEqual(a.Errors(), want) {
		t.Errorf("expected %v, got %v", want, a.Errors())
	}
}

func TestNilProgram(t *testing.T) {
	a := New()

	if a.Analyze(nil) {
		t.Fatal("nil program should fail")
	}

	want := []string{"invalid nil program"}

	if !reflect.DeepEqual(a.Errors(), want) {
		t.Errorf("expected %v, got %v", want, a.Errors())
	}
}

func TestNilExpression(t *testing.T) {
	a := New()

	if result := a.analyzeExpression(nil); result != "" {
		t.Errorf("expected empty type, got %q", result)
	}

	want := []string{"invalid nil expression"}

	if !reflect.DeepEqual(a.Errors(), want) {
		t.Errorf("expected %v, got %v", want, a.Errors())
	}
}

func TestNilStatement(t *testing.T) {
	a := New()
	a.analyzeStatement(nil)

	want := []string{"invalid nil statement"}

	if !reflect.DeepEqual(a.Errors(), want) {
		t.Errorf("expected %v, got %v", want, a.Errors())
	}
}

func TestTypeMismatch(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		wantError  string
	}{
		{
			name:       "invalid assignment type",
			expression: "Number",
			wantError:  `cannot assign INT to variable "Motor" of type BOOL`,
		},
		{
			name:       "invalid unary operand",
			expression: "NOT Number",
			wantError:  "operator NOT requires BOOL operand, got INT",
		},
		{
			name:       "invalid binary operand",
			expression: "Number AND TRUE",
			wantError:  "operator AND requires BOOL operands, got INT and BOOL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program := parseTestProgram(t,
				"PROGRAM Test\n"+
					"VAR Motor : BOOL; Number : BOOL; END_VAR\n"+
					"Motor := "+tt.expression+";\n"+
					"END_PROGRAM")

			// Simulate future INT support in the AST.
			program.Declarations[1].DataType = "INT"

			a := New()

			if a.Analyze(program) {
				t.Fatal("expected type checking to fail")
			}

			want := []string{"3:1: " + tt.wantError}

			switch tt.name {
			case "invalid unary operand":
				want[0] = "3:10: " + tt.wantError
			case "invalid binary operand":
				want[0] = "3:17: " + tt.wantError
			}

			if !reflect.DeepEqual(a.Errors(), want) {
				t.Errorf("expected %v, got %v", want, a.Errors())
			}
		})
	}
}
