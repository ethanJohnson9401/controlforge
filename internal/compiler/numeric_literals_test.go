package compiler

import (
	"fmt"
	"strings"
	"testing"
)

func numericLiteralSource(
	dataType string,
	value string,
) string {
	return fmt.Sprintf(`
PROGRAM NumericTest

VAR
    Value : %s;
END_VAR

Value := %s;

END_PROGRAM
`, dataType, value)
}

func TestNumericCompileValidLiterals(t *testing.T) {
	tests := []struct {
		dataType string
		value    string
		cpp      string
	}{
		{"SINT", "-128", "static_cast<int8_t>(-128LL)"},
		{"SINT", "127", "static_cast<int8_t>(127LL)"},

		{"INT", "-32768", "static_cast<int16_t>(-32768LL)"},
		{"INT", "32767", "static_cast<int16_t>(32767LL)"},

		{"DINT", "-2147483648", "static_cast<int32_t>(-2147483648LL)"},
		{"DINT", "2147483647", "static_cast<int32_t>(2147483647LL)"},

		{
			"LINT",
			"-9223372036854775808",
			"static_cast<int64_t>((-9223372036854775807LL - 1LL))",
		},

		{"LINT", "9223372036854775807", "static_cast<int64_t>(9223372036854775807LL)"},

		{"USINT", "255", "static_cast<uint8_t>(255ULL)"},
		{"UINT", "65535", "static_cast<uint16_t>(65535ULL)"},
		{"UDINT", "4294967295", "static_cast<uint32_t>(4294967295ULL)"},

		{
			"ULINT",
			"18446744073709551615",
			"static_cast<uint64_t>(18446744073709551615ULL)",
		},

		{"REAL", "23.75", "23.75f"},
		{"REAL", "-23.75", "-23.75f"},
		{"REAL", "150", "150.0f"},
		{"REAL", "1e3", "1000.0f"},
		{"REAL", "-0.0", "-0.0f"},

		{"INT", "00123", "static_cast<int16_t>(123LL)"},
		{"INT", "+150", "static_cast<int16_t>(150LL)"},
		{"INT", "(-150)", "static_cast<int16_t>(-150LL)"},
	}

	for _, test := range tests {
		t.Run(
			test.dataType+"_"+test.value,
			func(t *testing.T) {
				source := numericLiteralSource(
					test.dataType,
					test.value,
				)

				result := Compile(source)

				if !result.Success() {
					t.Fatal(result.Errors)
				}

				expected := "cf_var_value = " +
					test.cpp + ";"

				if !strings.Contains(
					result.Output,
					expected,
				) {
					t.Errorf(
						"missing %q in:\n%s",
						expected,
						result.Output,
					)
				}
			},
		)
	}
}

func TestNumericCompileInvalidLiterals(t *testing.T) {
	tests := []struct {
		dataType string
		value    string
	}{
		{"BOOL", "1"},

		{"SINT", "-129"},
		{"SINT", "128"},

		{"INT", "-32769"},
		{"INT", "32768"},

		{"DINT", "-2147483649"},
		{"DINT", "2147483648"},

		{"LINT", "-9223372036854775809"},
		{"LINT", "9223372036854775808"},

		{"USINT", "256"},
		{"UINT", "-1"},
		{"UINT", "65536"},
		{"UDINT", "4294967296"},
		{"ULINT", "18446744073709551616"},

		{"INT", "1.5"},
		{"INT", "1e3"},

		{"REAL", "1e999"},
		{"REAL", "1e-999"},

		{"INT", "--32768"},
		{"INT", "+-32769"},
	}

	for _, test := range tests {
		t.Run(
			test.dataType+"_"+test.value,
			func(t *testing.T) {
				result := Compile(
					numericLiteralSource(
						test.dataType,
						test.value,
					),
				)

				if result.Success() {
					t.Fatal("invalid literal compiled")
				}

				if len(result.Errors) == 0 {
					t.Error("missing diagnostics")
				}

				if result.Output != "" {
					t.Error("failed compilation exposed output")
				}
			},
		)
	}
}

func TestNumericRejectBooleanExpressions(t *testing.T) {
	for _, expression := range []string{
		"1 AND TRUE",
		"TRUE OR 1",
		"1 XOR 0",
		"NOT 1",
		"NOT 1.5",
	} {
		t.Run(expression, func(t *testing.T) {
			result := Check(
				numericLiteralSource(
					"BOOL",
					expression,
				),
			)

			if result.Success() {
				t.Error("numeric Boolean expression accepted")
			}
		})
	}
}

func TestNumericReadOnlyInput(t *testing.T) {
	source := `
PROGRAM NumericTest

VAR_INPUT
    Sensor : INT;
END_VAR

Sensor := 150;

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

func TestNumericUndefinedDestination(t *testing.T) {
	result := Check(`
PROGRAM NumericTest

Missing := 150;

END_PROGRAM
`)

	if result.Success() {
		t.Fatal("undefined destination accepted")
	}

	if !strings.Contains(
		strings.Join(result.Errors, "\n"),
		"undefined variable",
	) {
		t.Fatal(result.Errors)
	}
}

func TestNumericCaseInsensitiveDestination(t *testing.T) {
	result := Compile(`
PROGRAM NumericTest

VAR
    Speed : int;
END_VAR

SPEED := -150;

END_PROGRAM
`)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	if !strings.Contains(
		result.Output,
		"cf_var_speed = static_cast<int16_t>(-150LL);",
	) {
		t.Fatal(result.Output)
	}
}
