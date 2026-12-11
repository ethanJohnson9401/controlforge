package semantic

import (
	"strings"
	"testing"
)

func TestPrimitiveInvalidASTDeclaration(t *testing.T) {
	program := parseTestProgram(t, `
PROGRAM TypeTest
VAR
    Value : BOOL;
END_VAR
END_PROGRAM
`)

	program.Declarations[0].DataType = "UNKNOWN"

	analyzer := New()

	if analyzer.Analyze(program) {
		t.Fatal("unsupported AST data type accepted")
	}

	if !strings.Contains(
		strings.Join(analyzer.Errors(), "\n"),
		"unsupported data type",
	) {
		t.Fatal(analyzer.Errors())
	}
}

func TestPrimitiveNormalizedSymbol(t *testing.T) {
	program := parseTestProgram(t, `
PROGRAM TypeTest
VAR
    Value : INT;
END_VAR
END_PROGRAM
`)

	program.Declarations[0].DataType = "int"

	analyzer := New()

	if !analyzer.Analyze(program) {
		t.Fatal(analyzer.Errors())
	}

	symbol, exists := analyzer.symbols.Lookup("Value")

	if !exists || symbol.DataType != "INT" {
		t.Error("symbol type was not normalized")
	}
}

func TestPrimitiveMissingDeclarationName(t *testing.T) {
	program := parseTestProgram(t, `
PROGRAM TypeTest
VAR
    Value : INT;
END_VAR
END_PROGRAM
`)

	program.Declarations[0].Name = nil

	analyzer := New()

	if analyzer.Analyze(program) {
		t.Fatal("declaration without a name accepted")
	}

	if len(analyzer.Errors()) != 1 {
		t.Fatal(analyzer.Errors())
	}
}
