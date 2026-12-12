package compiler

import (
	"strings"
	"testing"
)

func TestExtendedNumericCompilation(t *testing.T) {
	tests := []struct {
		dataType string
		value    string
		cpp      string
	}{
		{
			"INT",
			"INT#150",
			"static_cast<int16_t>(150LL)",
		},
		{
			"INT",
			"int#-150",
			"static_cast<int16_t>(-150LL)",
		},
		{
			"DINT",
			"DINT#100_000",
			"static_cast<int32_t>(100000LL)",
		},
		{
			"UINT",
			"UINT#16#FF_FF",
			"static_cast<uint16_t>(65535ULL)",
		},
		{
			"UINT",
			"UINT#2#1111_0000",
			"static_cast<uint16_t>(240ULL)",
		},
		{
			"UINT",
			"UINT#8#377",
			"static_cast<uint16_t>(255ULL)",
		},
		{
			"INT",
			"16#FF",
			"static_cast<int16_t>(255LL)",
		},
		{
			"INT",
			"-16#80",
			"static_cast<int16_t>(-128LL)",
		},
		{
			"ULINT",
			"ULINT#16#FFFF_FFFF_FFFF_FFFF",
			"static_cast<uint64_t>(18446744073709551615ULL)",
		},
		{
			"REAL",
			"REAL#23.75",
			"23.75f",
		},
		{
			"REAL",
			"REAL#150",
			"150.0f",
		},
		{
			"DINT",
			"100_000",
			"static_cast<int32_t>(100000LL)",
		},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			result := Compile(
				numericLiteralSource(
					test.dataType,
					test.value,
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			expected := "cf_var_value = " +
				test.cpp + ";"

			if !strings.Contains(
				result.Output,
				expected,
			) {
				t.Fatalf(
					"missing %q in:\n%s",
					expected,
					result.Output,
				)
			}
		})
	}
}

func TestExtendedNumericRejectedCompilation(t *testing.T) {
	tests := []struct {
		dataType string
		value    string
	}{
		{"DINT", "INT#150"},
		{"INT", "DINT#150"},
		{"REAL", "INT#150"},
		{"INT", "REAL#150"},

		{"INT", "INT#32768"},
		{"UINT", "UINT#-1"},
		{"USINT", "USINT#16#100"},

		{"INT", "2#102"},
		{"INT", "8#378"},
		{"INT", "16#FG"},

		{"DINT", "1__000"},
		{"DINT", "100_"},
		{"INT", "INT#"},
		{"INT", "-INT#150"},

		{"REAL", "REAL#16#FF"},
		{"REAL", "REAL#1e999"},
		{"REAL", "REAL#1e-999"},

		{"BOOL", "BOOL#1"},

		{
			"ULINT",
			"ULINT#16#1_0000_0000_0000_0000",
		},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			result := Compile(
				numericLiteralSource(
					test.dataType,
					test.value,
				),
			)

			if result.Success() {
				t.Fatal("invalid literal compiled")
			}

			if result.Output != "" {
				t.Error("failed compilation exposed output")
			}

			if len(result.Errors) == 0 {
				t.Error("missing diagnostic")
			}
		})
	}
}

func TestExtendedNumericRoundTrip(t *testing.T) {
	for _, value := range []string{
		"INT#150",
		"INT#-150",
		"UINT#16#FF_FF",
		"2#1111_0000",
		"REAL#1.5E-3",
		"100_000",
	} {
		t.Run(value, func(t *testing.T) {
			first := Parse(
				numericLiteralSource(
					"INT",
					value,
				),
			)

			if !first.Success() {
				t.Fatal(first.Errors)
			}

			second := Parse(
				first.Program.String(),
			)

			if !second.Success() {
				t.Fatal(second.Errors)
			}

			if first.Program.String() !=
				second.Program.String() {

				t.Error("AST round trip changed")
			}
		})
	}
}
