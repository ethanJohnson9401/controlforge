package lexer

import (
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

func TestPrimitiveTypeKeywords(t *testing.T) {
	for _, definition := range typesystem.List() {
		for _, spelling := range []string{
			definition.Name,
			strings.ToLower(definition.Name),
		} {
			t.Run(spelling, func(t *testing.T) {
				token := New(spelling).NextToken()

				if !token.Type.IsDataType() {
					t.Fatal("expected data type token")
				}

				if token.Type.String() != definition.Name {
					t.Error("incorrect canonical type name")
				}

				if token.Literal != spelling {
					t.Error("original spelling not preserved")
				}
			})
		}
	}
}

func TestPrimitiveTypeIdentifiers(t *testing.T) {
	for _, name := range []string{
		"INTValue",
		"INT1",
		"REAL_SENSOR",
		"BOOLState",
		"STRING",
		"LREAL",
	} {
		token := New(name).NextToken()

		if token.Type != TokenIdentifier {
			t.Errorf(
				"expected identifier for %q",
				name,
			)
		}

		if token.Type.IsDataType() {
			t.Error("identifier classified as data type")
		}
	}
}

func TestPrimitiveTokenClassification(t *testing.T) {
	for _, token := range []TokenType{
		TokenIllegal,
		TokenEOF,
		TokenIdentifier,
		TokenProgram,
		TokenTrue,
		TokenFalse,
		TokenAnd,
		TokenAssign,
		TokenType(999),
	} {
		if token.IsDataType() {
			t.Errorf(
				"unexpected data type: %s",
				token,
			)
		}
	}
}
