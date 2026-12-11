package compiler

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
	"github.com/ethanJohnson9401/controlforge/internal/typesystem"
)

func TestPrimitiveDeclarations(t *testing.T) {
	for _, definition := range typesystem.List() {
		t.Run(definition.Name, func(t *testing.T) {
			source := fmt.Sprintf(`
PROGRAM TypeTest
VAR
    Value : %s;
END_VAR
END_PROGRAM
`, strings.ToLower(definition.Name))

			result := Check(source)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			if len(result.Program.Declarations) != 1 {
				t.Fatal("incorrect declaration count")
			}

			actual :=
				result.Program.Declarations[0].DataType

			if actual != definition.Name {
				t.Errorf(
					"expected %s, got %s",
					definition.Name,
					actual,
				)
			}
		})
	}
}

func TestPrimitiveAssignments(t *testing.T) {
	for _, target := range typesystem.List() {
		for _, source := range typesystem.List() {
			name := target.Name + "_from_" + source.Name

			t.Run(name, func(t *testing.T) {
				program := fmt.Sprintf(`
PROGRAM TypeTest
VAR
    Destination : %s;
    Value : %s;
END_VAR

Destination := Value;

END_PROGRAM
`, target.Name, source.Name)

				result := Check(program)

				expected := target.Name == source.Name

				if result.Success() != expected {
					t.Errorf(
						"expected success %v, got %v",
						expected,
						result.Errors,
					)
				}
			})
		}
	}
}

func TestPrimitiveUnsupportedTypes(t *testing.T) {
	for _, name := range []string{
		"UNKNOWN",
		"STRING",
		"LREAL",
		"TIME",
	} {
		t.Run(name, func(t *testing.T) {
			source := fmt.Sprintf(`
PROGRAM Invalid
VAR
    Value : %s;
END_VAR
END_PROGRAM
`, name)

			if Check(source).Success() {
				t.Error("unsupported type accepted")
			}
		})
	}
}

func TestPrimitiveLogicalOperands(t *testing.T) {
	for _, operator := range []string{
		"AND",
		"OR",
		"XOR",
	} {
		t.Run(operator, func(t *testing.T) {
			source := fmt.Sprintf(`
PROGRAM TypeTest
VAR
    Number : INT;
    State : BOOL;
END_VAR

State := Number %s TRUE;

END_PROGRAM
`, operator)

			if Check(source).Success() {
				t.Error("numeric logical operand accepted")
			}
		})
	}

	source := `
PROGRAM TypeTest
VAR
    Number : INT;
    State : BOOL;
END_VAR
State := NOT Number;
END_PROGRAM
`

	if Check(source).Success() {
		t.Error("numeric NOT operand accepted")
	}
}

func TestPrimitiveReadOnlyInput(t *testing.T) {
	source := `
PROGRAM TypeTest
VAR_INPUT
    Sensor : INT;
END_VAR
VAR
    Value : INT;
END_VAR

Sensor := Value;

END_PROGRAM
`

	result := Check(source)

	if result.Success() {
		t.Fatal("assignment to input accepted")
	}

	if !strings.Contains(
		strings.Join(result.Errors, "\n"),
		"cannot assign to input variable",
	) {
		t.Fatal(result.Errors)
	}
}

func TestPrimitiveHardwareInternalVariables(t *testing.T) {
	source := `
PROGRAM Controller
VAR_INPUT
    Button : BOOL;
END_VAR
VAR_OUTPUT
    LED : BOOL;
END_VAR
VAR
    Speed : INT;
    Counter : DINT;
    Temperature : REAL;
END_VAR

LED := Button;

END_PROGRAM
`

	config, err := hardware.ParseConfig([]byte(`
board: arduino-uno-r4-wifi
inputs:
  Button:
    pin: 2
    mode: INPUT_PULLUP
outputs:
  LED:
    pin: 13
`))

	if err != nil {
		t.Fatal(err)
	}

	result := CheckWithHardware(source, config)

	if !result.Success() {
		t.Fatal(result.Errors)
	}
}

func TestPrimitiveRejectNumericGPIO(t *testing.T) {
	source := `
PROGRAM Controller
VAR_INPUT
    Sensor : INT;
END_VAR
END_PROGRAM
`

	config, err := hardware.ParseConfig([]byte(`
board: arduino-uno-r4-wifi
inputs:
  Sensor:
    pin: 2
    mode: INPUT
`))

	if err != nil {
		t.Fatal(err)
	}

	if !Check(source).Success() {
		t.Fatal("numeric input declaration rejected")
	}

	result := CheckWithHardware(source, config)

	if result.Success() {
		t.Fatal("numeric digital GPIO mapping accepted")
	}

	if !strings.Contains(
		strings.Join(result.Errors, "\n"),
		"must have type BOOL",
	) {
		t.Fatal(result.Errors)
	}
}

func TestPrimitiveRoundTrip(t *testing.T) {
	source := `
PROGRAM TypeTest
VAR
    Count : dint;
    Speed : int;
    Temperature : real;
    Status : bool;
END_VAR
END_PROGRAM
`

	first := Parse(source)

	if !first.Success() {
		t.Fatal(first.Errors)
	}

	second := Parse(first.Program.String())

	if !second.Success() {
		t.Fatal(second.Errors)
	}

	if first.Program.String() != second.Program.String() {
		t.Fatal("primitive declaration round trip changed")
	}
}

func TestPrimitiveUnknownASTType(t *testing.T) {
	result := Parse(`
PROGRAM TypeTest
VAR
    Value : BOOL;
END_VAR
END_PROGRAM
`)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	// Exercise declaration validation directly
	// through the semantic analyzer in its own tests.
	result.Program.Declarations[0].DataType = "UNKNOWN"

	if typesystem.IsSupported(
		result.Program.Declarations[0].DataType,
	) {
		t.Fatal("unknown AST type considered supported")
	}
}
