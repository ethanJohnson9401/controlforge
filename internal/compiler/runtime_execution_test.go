package compiler

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// requireRuntimeExecution enables native generated
// firmware tests through an explicit environment flag.
func requireRuntimeExecution(t *testing.T) {
	t.Helper()

	if os.Getenv("CONTROLFORGE_RUNTIME_TESTS") != "1" {
		t.Skip("native runtime execution tests are disabled")
	}
}

// executeGeneratedFirmware compiles and executes actual
// generated firmware against the mock Arduino environment.
func executeGeneratedFirmware(
	t *testing.T,
	source string,
	harness string,
) {
	t.Helper()

	requireRuntimeExecution(t)

	for _, compiler := range []string{
		"g++",
		"clang++",
	} {
		t.Run(compiler, func(t *testing.T) {
			path, err := exec.LookPath(compiler)

			if err != nil {
				t.Fatalf(
					"required compiler unavailable: %s",
					compiler,
				)
			}

			directory := t.TempDir()

			mockHeader, err := os.ReadFile(
				"testdata/runtime/Arduino.h",
			)

			if err != nil {
				t.Fatal(err)
			}

			err = os.WriteFile(
				filepath.Join(directory, "Arduino.h"),
				mockHeader,
				0600,
			)

			if err != nil {
				t.Fatal(err)
			}

			// The test harness is appended to the
			// generated translation unit so it can
			// inspect internal variables and faults.
			program := source + "\n\n" + harness + "\n"

			sourcePath := filepath.Join(
				directory,
				"firmware.cpp",
			)

			err = os.WriteFile(
				sourcePath,
				[]byte(program),
				0600,
			)

			if err != nil {
				t.Fatal(err)
			}

			binary := filepath.Join(
				directory,
				"firmware-test",
			)

			buildContext, cancelBuild :=
				context.WithTimeout(
					context.Background(),
					30*time.Second,
				)

			defer cancelBuild()

			build := exec.CommandContext(
				buildContext,
				path,
				"-std=c++11",
				"-Wall",
				"-Wextra",
				"-Werror",
				"-O1",
				"-g",
				"-fsanitize=address,undefined",
				"-fno-sanitize-recover=all",
				"-fno-omit-frame-pointer",
				"-I", directory,
				sourcePath,
				"-o", binary,
			)

			output, err := build.CombinedOutput()

			if err != nil {
				t.Fatalf(
					"generated firmware build failed: %v\n%s",
					err,
					output,
				)
			}

			runContext, cancelRun :=
				context.WithTimeout(
					context.Background(),
					10*time.Second,
				)

			defer cancelRun()

			run := exec.CommandContext(
				runContext,
				binary,
			)

			output, err = run.CombinedOutput()

			if err != nil {
				t.Fatalf(
					"generated firmware execution failed: %v\n%s",
					err,
					output,
				)
			}

			t.Logf(
				"Generated firmware passed under %s",
				compiler,
			)
		})
	}
}

// Test arithmetic across repeated controller scans.
func TestRuntimeExecutionCounter(t *testing.T) {
	requireRuntimeExecution(t)

	source := `
PROGRAM CounterTest

VAR
    Count : INT;
    Result : INT;
END_VAR

Count := Count + 1;
Result := Count * 2;

END_PROGRAM
`

	result := Compile(source)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	executeGeneratedFirmware(
		t,
		result.Output,
		`
int main() {
    setup();

    assert(cf_var_count == 0);
    assert(cf_var_result == 0);

    for (int i = 1; i <= 100; ++i) {
        loop();

        assert(cf_var_count == i);
        assert(cf_var_result == i * 2);
        assert(cf_fault == cf::Fault::None);
    }

    return 0;
}
`,
	)
}

func TestRuntimeExecutionOperators(t *testing.T) {
	requireRuntimeExecution(t)

	tests := []struct {
		expression string
		expected   int
		runtime    bool
	}{
		{"A + B", 23, true},
		{"A - B", 17, true},
		{"A * B", 60, true},
		{"A / B", 6, true},
		{"A MOD B", 2, true},
		{"-A", -20, true},
		{"+A", 20, false},
		{"(A + B) * C", 46, true},
		{"A + B * C", 26, true},
		{"A * (10 + 5)", 300, true},
		{"-(A + B)", -23, true},
		{"-A / B", -6, true},
		{"-A MOD B", -2, true},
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

			faultAssertion := ""

			if test.runtime {
				faultAssertion =
					"assert(cf_fault == cf::Fault::None);"
			}

			harness := fmt.Sprintf(`
int main() {
    setup();

    cf_var_a = 20;
    cf_var_b = 3;
    cf_var_c = 2;

    loop();

    assert(cf_var_result == %d);

    %s

    return 0;
}
`,
				test.expected,
				faultAssertion,
			)

			executeGeneratedFirmware(
				t,
				result.Output,
				harness,
			)
		})
	}
}

// Execute generated arithmetic for all nine
// supported numeric data types.
func TestRuntimeExecutionNumericTypes(t *testing.T) {
	requireRuntimeExecution(t)

	for _, dataType := range []string{
		"SINT",
		"INT",
		"DINT",
		"LINT",
		"USINT",
		"UINT",
		"UDINT",
		"ULINT",
		"REAL",
	} {
		t.Run(dataType, func(t *testing.T) {
			result := Compile(
				runtimeArithmeticSource(
					dataType,
					"(A + B) * C",
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			executeGeneratedFirmware(
				t,
				result.Output,
				`
int main() {
    setup();

    cf_var_a = 20;
    cf_var_b = 3;
    cf_var_c = 2;

    loop();

    assert(cf_var_result == 46);
    assert(cf_fault == cf::Fault::None);

    return 0;
}
`,
			)
		})
	}
}

// Verify fractional REAL arithmetic.
func TestRuntimeExecutionReal(t *testing.T) {
	requireRuntimeExecution(t)

	result := Compile(
		runtimeArithmeticSource(
			"REAL",
			"(A + B) / C",
		),
	)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	executeGeneratedFirmware(
		t,
		result.Output,
		`
int main() {
    setup();

    cf_var_a = 10.25f;
    cf_var_b = 13.5f;
    cf_var_c = 2.0f;

    loop();

    assert(cf_var_result == 11.875f);
    assert(cf_fault == cf::Fault::None);

    return 0;
}
`,
	)
}

// Test arithmetic faults and failed assignment
// preservation using actual generated programs.
func TestRuntimeExecutionArithmeticFaults(t *testing.T) {
	requireRuntimeExecution(t)

	tests := []struct {
		name       string
		dataType   string
		expression string
		left       string
		right      string
		fault      string
	}{
		{
			"signed addition overflow",
			"INT", "A + B",
			"32767", "1",
			"Overflow",
		},
		{
			"signed subtraction overflow",
			"INT", "A - B",
			"-32768", "1",
			"Overflow",
		},
		{
			"signed multiplication overflow",
			"INT", "A * B",
			"20000", "2",
			"Overflow",
		},
		{
			"integer division by zero",
			"INT", "A / B",
			"10", "0",
			"DivisionByZero",
		},
		{
			"integer remainder by zero",
			"INT", "A MOD B",
			"10", "0",
			"DivisionByZero",
		},
		{
			"signed division overflow",
			"INT", "A / B",
			"-32768", "-1",
			"Overflow",
		},
		{
			"signed negation overflow",
			"INT", "-A",
			"-32768", "0",
			"Overflow",
		},
		{
			"unsigned addition overflow",
			"UINT", "A + B",
			"65535", "1",
			"Overflow",
		},
		{
			"unsigned subtraction underflow",
			"UINT", "A - B",
			"0", "1",
			"Overflow",
		},
		{
			"64-bit signed overflow",
			"LINT", "A + B",
			"INT64_MAX", "1",
			"Overflow",
		},
		{
			"64-bit unsigned overflow",
			"ULINT", "A + B",
			"UINT64_MAX", "1",
			"Overflow",
		},
		{
			"REAL overflow",
			"REAL", "A * B",
			"3.0e38f", "2.0f",
			"NonFinite",
		},
		{
			"REAL division by negative zero",
			"REAL", "A / B",
			"10.0f", "-0.0f",
			"DivisionByZero",
		},
		{
			"intermediate overflow",
			"INT", "(A + B) - B",
			"32767", "1",
			"Overflow",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := Compile(
				runtimeArithmeticSource(
					test.dataType,
					test.expression,
				),
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			harness := fmt.Sprintf(`
int main() {
    setup();

    cf_var_a = %s;
    cf_var_b = %s;

    cf_var_result = 42;

    loop();

    // The assignment must not overwrite the
    // previous value when arithmetic fails.
    assert(cf_var_result == 42);
    assert(cf_fault == cf::Fault::%s);

    // Correct the operands, but do not reset
    // the controller's latched fault.
    cf_var_a = 10;
    cf_var_b = 2;

    loop();

    assert(cf_var_result == 42);
    assert(cf_fault == cf::Fault::%s);

    return 0;
}
`,
				test.left,
				test.right,
				test.fault,
				test.fault,
			)

			executeGeneratedFirmware(
				t,
				result.Output,
				harness,
			)
		})
	}
}

// Verify signed minimum MOD -1 is zero rather
// than executing undefined C++ remainder behavior.
func TestRuntimeExecutionMinimumRemainder(t *testing.T) {
	requireRuntimeExecution(t)

	result := Compile(
		runtimeArithmeticSource(
			"LINT",
			"A MOD B",
		),
	)

	if !result.Success() {
		t.Fatal(result.Errors)
	}

	executeGeneratedFirmware(
		t,
		result.Output,
		`
int main() {
    setup();

    cf_var_a = INT64_MIN;
    cf_var_b = -1;

    loop();

    assert(cf_var_result == 0);
    assert(cf_fault == cf::Fault::None);

    return 0;
}
`,
	)
}

const runtimeExecutionGPIOProgram = `
PROGRAM GPIOController

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

VAR
    Count : INT;
    Before : INT;
    After : INT;
END_VAR

LED := Button;

Before := Before + 1;

Count := Count + 1;

After := After + 1;

END_PROGRAM
`

func TestRuntimeExecutionGPIOFaults(t *testing.T) {
	requireRuntimeExecution(t)

	for _, activeLow := range []bool{
		false,
		true,
	} {
		name := "active-high"

		if activeLow {
			name = "active-low"
		}

		t.Run(name, func(t *testing.T) {
			config := primitiveFirmwareConfig(
				"arduino-uno",
			)

			output := config.Outputs["LED"]
			output.ActiveLow = activeLow
			config.Outputs["LED"] = output

			input := config.Inputs["Button"]

			// Set explicit input polarity for the
			// simulation's expected electrical levels.
			input.ActiveLow = false
			config.Inputs["Button"] = input

			result := CompileWithHardware(
				runtimeExecutionGPIOProgram,
				config,
			)

			if !result.Success() {
				t.Fatal(result.Errors)
			}

			activeLevel := "HIGH"
			inactiveLevel := "LOW"

			if activeLow {
				activeLevel = "LOW"
				inactiveLevel = "HIGH"
			}

			harness := fmt.Sprintf(`
int main() {
    constexpr int inputPin = %d;
    constexpr int outputPin = %d;

    constexpr int activeLevel = %s;
    constexpr int inactiveLevel = %s;

    setup();

    // Output initialization must respect polarity.
    assert(mock::getMode(outputPin) == OUTPUT);
    assert(mock::getOutput(outputPin) == inactiveLevel);

    // First successful scan.
    mock::setInput(inputPin, HIGH);

    loop();

    assert(cf_var_button == true);
    assert(cf_var_led == true);
    assert(cf_var_count == 1);
    assert(cf_var_before == 1);
    assert(cf_var_after == 1);

    assert(mock::getOutput(outputPin) == activeLevel);
    assert(mock::readCount(inputPin) == 1);

    assert(cf_fault == cf::Fault::None);

    // Force the next scan to overflow.
    cf_var_count = INT16_MAX;

    loop();

    assert(cf_fault == cf::Fault::Overflow);

    // The successful preceding assignment remains.
    assert(cf_var_before == 2);

    // The failed assignment preserves its old value.
    assert(cf_var_count == INT16_MAX);

    // The remaining statement must not execute.
    assert(cf_var_after == 1);

    // Mapped output must become logically inactive.
    assert(cf_var_led == false);
    assert(mock::getOutput(outputPin) == inactiveLevel);

    // Inputs were read before the fault occurred.
    assert(mock::readCount(inputPin) == 2);

    const unsigned int readsBefore =
        mock::readCount(inputPin);

    // Make the arithmetic valid again.
    cf_var_count = 10;

    // Change the physical input.
    mock::setInput(inputPin, LOW);

    // Fault latch must block subsequent scans.
    for (int i = 0; i < 10; ++i) {
        loop();

        assert(cf_fault == cf::Fault::Overflow);

        assert(cf_var_count == 10);
        assert(cf_var_before == 2);
        assert(cf_var_after == 1);

        assert(cf_var_button == true);
        assert(cf_var_led == false);

        assert(
            mock::readCount(inputPin) ==
            readsBefore
        );

        assert(
            mock::getOutput(outputPin) ==
            inactiveLevel
        );
    }

    return 0;
}
`,
				*input.Pin,
				*output.Pin,
				activeLevel,
				inactiveLevel,
			)

			executeGeneratedFirmware(
				t,
				result.Output,
				harness,
			)
		})
	}
}
