package codegen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

func TestPrimitiveTypeTranslation(t *testing.T) {
	for _, definition := range typesystem.List() {
		t.Run(definition.Name, func(t *testing.T) {
			g := New()

			actual := g.translateDataType(definition.Name)

			if actual != definition.CPPType {
				t.Errorf(
					"expected %q, got %q",
					definition.CPPType,
					actual,
				)
			}

			if len(g.Errors()) != 0 {
				t.Fatal(g.Errors())
			}
		})
	}
}

func TestPrimitiveTypeTranslationCase(t *testing.T) {
	for _, definition := range typesystem.List() {
		g := New()

		actual := g.translateDataType(
			strings.ToLower(definition.Name),
		)

		if actual != definition.CPPType {
			t.Errorf(
				"incorrect translation for %s",
				definition.Name,
			)
		}
	}
}

func TestPrimitiveUnsupportedTranslation(t *testing.T) {
	for _, name := range []string{
		"",
		"UNKNOWN",
		"LREAL",
		"STRING",
		"TIME",
	} {
		t.Run(name, func(t *testing.T) {
			g := New()

			if g.translateDataType(name) != "" {
				t.Fatal("unsupported type accepted")
			}

			if len(g.Errors()) != 1 {
				t.Fatal("expected one diagnostic")
			}
		})
	}
}

func TestPrimitiveDeclarationGeneration(t *testing.T) {
	for _, definition := range typesystem.List() {
		t.Run(definition.Name, func(t *testing.T) {
			g := New()

			g.generateDeclaration(
				&ast.VariableDeclaration{
					Name: &ast.Identifier{
						Value: "Value",
					},
					DataType: definition.Name,
					Kind:     ast.VariableInternal,
				},
			)

			expected := fmt.Sprintf(
				"%s cf_var_value = %s;\n",
				definition.CPPType,
				definition.DefaultValue,
			)

			if g.String() != expected {
				t.Errorf(
					"expected %q, got %q",
					expected,
					g.String(),
				)
			}

			if len(g.Errors()) != 0 {
				t.Fatal(g.Errors())
			}
		})
	}
}

func TestPrimitiveInvalidDeclaration(t *testing.T) {
	tests := []*ast.VariableDeclaration{
		nil,
		{},
		{
			Name: &ast.Identifier{
				Value: "Value",
			},
			DataType: "UNKNOWN",
		},
	}

	for index, declaration := range tests {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			g := New()

			g.generateDeclaration(declaration)

			if len(g.Errors()) != 1 {
				t.Fatal("expected one diagnostic")
			}

			if g.String() != "" {
				t.Fatal("invalid declaration generated output")
			}
		})
	}
}

func TestPrimitiveGeneratorReuse(t *testing.T) {
	g := New()

	program := &ast.Program{
		Declarations: []*ast.VariableDeclaration{
			{
				Name: &ast.Identifier{
					Value: "Count",
				},
				DataType: "DINT",
				Kind:     ast.VariableInternal,
			},
		},
	}

	if !g.Generate(program) {
		t.Fatal(g.Errors())
	}

	expected := g.String()

	program.Declarations[0].DataType = "UNKNOWN"

	if g.Generate(program) {
		t.Fatal("unsupported type accepted")
	}

	program.Declarations[0].DataType = "DINT"

	if !g.Generate(program) {
		t.Fatal(g.Errors())
	}

	if g.String() != expected {
		t.Error("generation changed after reuse")
	}

	if len(g.Errors()) != 0 {
		t.Error("previous diagnostics persisted")
	}
}
