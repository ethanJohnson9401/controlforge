package runtime

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedArithmeticRuntime(t *testing.T) {
	source := ArithmeticSource()

	if strings.TrimSpace(source) == "" {
		t.Fatal("missing embedded arithmetic runtime")
	}

	for _, fragment := range []string{
		"namespace cf",
		"enum class Fault",
		"IntegerArithmetic",
		"DivisionByZero",
		"checkedReal",
	} {
		if !strings.Contains(source, fragment) {
			t.Errorf("missing runtime fragment %q", fragment)
		}
	}
}

func TestNativeArithmeticRuntime(t *testing.T) {
	if os.Getenv("CONTROLFORGE_RUNTIME_TESTS") != "1" {
		t.Skip("native runtime tests are disabled")
	}

	for _, compiler := range []string{
		"g++",
		"clang++",
	} {
		t.Run(compiler, func(t *testing.T) {
			path, err := exec.LookPath(compiler)
			if err != nil {
				t.Fatalf("required compiler unavailable: %s", compiler)
			}

			directory := t.TempDir()

			header := filepath.Join(directory, "arithmetic.hpp")

			if err := os.WriteFile(
				header,
				[]byte(ArithmeticSource()),
				0600,
			); err != nil {
				t.Fatal(err)
			}

			testDirectory := filepath.Join(directory, "testdata")

			if err := os.Mkdir(testDirectory, 0700); err != nil {
				t.Fatal(err)
			}

			testSource, err := os.ReadFile(
				"testdata/arithmetic_test.cpp",
			)
			if err != nil {
				t.Fatal(err)
			}

			testPath := filepath.Join(
				testDirectory,
				"arithmetic_test.cpp",
			)

			if err := os.WriteFile(
				testPath,
				testSource,
				0600,
			); err != nil {
				t.Fatal(err)
			}

			binary := filepath.Join(directory, "arithmetic-test")

			command := exec.Command(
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
				testPath,
				"-o",
				binary,
			)

			output, err := command.CombinedOutput()

			if err != nil {
				t.Fatalf(
					"runtime compilation failed: %v\n%s",
					err,
					output,
				)
			}

			output, err = exec.Command(binary).CombinedOutput()

			if err != nil {
				t.Fatalf(
					"runtime execution failed: %v\n%s",
					err,
					output,
				)
			}

			t.Logf("Runtime verification:\n%s", output)

			if !strings.Contains(
				string(output),
				"All arithmetic runtime tests passed",
			) {
				t.Fatal("missing completion message")
			}
		})
	}
}
