package compiler

import (
	"fmt"
	"strings"
	"testing"
)

func runtimeArithmeticSource(
	dataType string,
	expression string,
) string {
	return fmt.Sprintf(`
PROGRAM RuntimeArithmeticTest

VAR
    A : %s;
    B : %s;
    C : %s;
    Result : %s;
END_VAR

Result := %s;

END_PROGRAM
`,
		dataType,
		dataType,
		dataType,
		dataType,
		expression,
	)
}

func TestRuntimeArithmeticOperators(t *testing.T) {
	tests := []struct {
		expression string
		expected   string
	}{
		{
			"A + B",
			"cf::add<int16_t>(cf_var_a, cf_var_b)",
		},
		{
			"A - B",
			"cf::sub<int16_t>(cf_var_a, cf_var_b)",
		},
		{
			"A * B",
			"cf::mul<int16_t>(cf_var_a, cf_var_b)",
		},
		{
			"A / B",
			"cf::div<int16_t>(cf_var_a, cf_var_b)",
		},
		{
			"A MOD B",
			"cf::mod<int16_t>(cf_var_a, cf_var_b)",
		},
		{
			"-A",
			"cf::neg<int16_t>(cf_var_a)",
		},
	}

	for _, test := range tests {
		t.Run(test.expression, func(t *testing.T) {
			result := Compile(
				runtimeArithmeticSource(
					"INT",
					test.expression,
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			if !strings.Contains(
				result.Output,
				test.expected,
			) {
				t.Fatal(
					"missing operation:",
					test.expected,
				)
			}
		})
	}
}

func TestRuntimeArithmeticAllNumericTypes(t *testing.T) {
	tests := []struct {
		dataType string
		cppType  string
	}{
		{"SINT", "int8_t"},
		{"INT", "int16_t"},
		{"DINT", "int32_t"},
		{"LINT", "int64_t"},
		{"USINT", "uint8_t"},
		{"UINT", "uint16_t"},
		{"UDINT", "uint32_t"},
		{"ULINT", "uint64_t"},
		{"REAL", "float"},
	}

	for _, test := range tests {
		t.Run(test.dataType, func(t *testing.T) {
			result := Compile(
				runtimeArithmeticSource(
					test.dataType,
					"A + B",
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			expected := fmt.Sprintf(
				"cf::add<%s>(cf_var_a, cf_var_b)",
				test.cppType,
			)

			if !strings.Contains(
				result.Output,
				expected,
			) {
				t.Fatal("missing operation:", expected)
			}
		})
	}
}

func TestRuntimeArithmeticNestedOperations(t *testing.T) {
	result := Compile(
		runtimeArithmeticSource(
			"INT",
			"(A + B) * C",
		),
	)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	expected := []string{
		"const auto cf_tmp_1 = cf::add<int16_t>",
		"if (!cf_tmp_1.ok())",
		"cf_raise_fault(cf_tmp_1.fault);",
		"const auto cf_tmp_2 = cf::mul<int16_t>(cf_tmp_1.value, cf_var_c);",
		"if (!cf_tmp_2.ok())",
		"cf_raise_fault(cf_tmp_2.fault);",
		"cf_var_result = cf_tmp_2.value;",
	}

	previous := -1

	for _, fragment := range expected {
		position := strings.Index(
			result.Output,
			fragment,
		)

		if position <= previous {
			t.Fatalf(
				"missing or incorrectly ordered fragment %q",
				fragment,
			)
		}

		previous = position
	}
}

func TestRuntimeArithmeticPartialFolding(t *testing.T) {
	result := Compile(
		runtimeArithmeticSource(
			"INT",
			"A * (10 + 5)",
		),
	)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	expected :=
		"cf::mul<int16_t>(cf_var_a, static_cast<int16_t>(15LL))"

	if !strings.Contains(
		result.Output,
		expected,
	) {
		t.Fatal("constant subtree was not folded")
	}

	if strings.Contains(
		result.Output,
		"const auto cf_tmp_2",
	) {
		t.Error("unnecessary runtime operation generated")
	}
}

func TestRuntimeArithmeticConstantProgramOmission(t *testing.T) {
	result := Compile(
		numericLiteralSource(
			"INT",
			"(100 + 50) * 2",
		),
	)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	for _, forbidden := range []string{
		"namespace cf",
		"cf_raise_fault",
		"cf_tmp_",
	} {
		if strings.Contains(
			result.Output,
			forbidden,
		) {
			t.Errorf(
				"unnecessary runtime code %q",
				forbidden,
			)
		}
	}
}

func TestRuntimeArithmeticDeterministic(t *testing.T) {
	source := runtimeArithmeticSource(
		"INT",
		"(A + B) * (C - A)",
	)

	first := Compile(source)

	if !first.Success() {
		t.Fatal(first.Errors)
	}

	for i := 0; i < 20; i++ {
		next := Compile(source)

		if !next.Success() {
			t.Fatal(next.Errors)
		}

		if next.Output != first.Output {
			t.Fatal("non-deterministic code generation")
		}
	}
}

func TestRuntimeArithmeticUnaryPositive(t *testing.T) {
	result := Compile(
		runtimeArithmeticSource(
			"INT",
			"+A",
		),
	)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	if !strings.Contains(
		result.Output,
		"cf_var_result = cf_var_a;",
	) {
		t.Fatal("incorrect unary positive generation")
	}
}

func TestRuntimeArithmeticInvalidBooleanNesting(t *testing.T) {
	for _, expression := range []string{
		"(A + B) AND C",
		"NOT (A * B)",
		"A OR (-B)",
		"A XOR (+B)",
	} {
		t.Run(expression, func(t *testing.T) {
			result := Check(
				runtimeArithmeticSource(
					"BOOL",
					expression,
				),
			)

			if result.Success() {
				t.Fatal(
					"invalid Boolean arithmetic accepted",
				)
			}
		})
	}
}

func TestRuntimeArithmeticConditionalInclusion(t *testing.T) {
	tests := []struct {
		expression string
		runtime    bool
	}{
		{"A", false},
		{"+A", false},
		{"++A", false},
		{"+++A", false},
		{"100 + 50", false},
		{"+(100 + 50)", false},
		{"-150", false},
		{"--150", false},
		{"-A", true},
		{"+-A", true},
		{"-+A", true},
		{"A + B", true},
		{"+(A + B)", true},
		{"++(A + B)", true},
		{"A + (+B)", true},
		{"A * (10 + 5)", true},
	}

	for _, test := range tests {
		t.Run(test.expression, func(t *testing.T) {
			result := Compile(
				runtimeArithmeticSource(
					"INT",
					test.expression,
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			fragments := []string{
				"namespace cf",
				"cf_raise_fault",
				"static cf::Fault cf_fault",
				"const auto cf_tmp_",
			}

			for _, fragment := range fragments {
				included := strings.Contains(
					result.Output,
					fragment,
				)

				if included != test.runtime {
					t.Errorf(
						"expression %q: fragment %q inclusion = %t, want %t",
						test.expression,
						fragment,
						included,
						test.runtime,
					)
				}
			}
		})
	}
}
