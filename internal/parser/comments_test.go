package parser

import (
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

func TestParseProgramWithComments(t *testing.T) {
	source := `
(* Hardware controller *)

PROGRAM LedController

VAR_INPUT
    Button : BOOL; // Physical button
END_VAR

VAR_OUTPUT
    LED : BOOL; // Physical output
END_VAR

(* Update the LED
   based on the button state. *)

LED := Button;

END_PROGRAM

// End of source
`

	p := New(lexer.New(source))

	program := p.ParseProgram()

	if program == nil {
		t.Fatalf(
			"parse failed: %v",
			p.Errors(),
		)
	}

	if len(p.Errors()) != 0 {
		t.Fatalf(
			"unexpected errors: %v",
			p.Errors(),
		)
	}

	if len(program.Declarations) != 2 {
		t.Fatal("expected two declarations")
	}

	if len(program.Statements) != 1 {
		t.Fatal("expected one assignment")
	}
}

func TestParseProgramUnterminatedComment(t *testing.T) {
	source := `
PROGRAM Example

(* Missing closing delimiter

END_PROGRAM
`

	p := New(lexer.New(source))

	program := p.ParseProgram()

	if program != nil {
		t.Fatal("invalid comment was accepted")
	}

	if len(p.Errors()) == 0 {
		t.Fatal("expected parser diagnostics")
	}
}
