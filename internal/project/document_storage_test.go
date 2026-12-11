package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createStorageTestProject(t *testing.T) Project {
	t.Helper()

	p, err := CreateProject(
		filepath.Join(t.TempDir(), "Example"),
		NewConfig("Example"),
	)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func assertDocumentContent(
	t *testing.T,
	path string,
	expected string,
) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != expected {
		t.Errorf(
			"expected %q, got %q",
			expected,
			string(data),
		)
	}
}

func assertNoTemporaryFiles(
	t *testing.T,
	path string,
) {
	t.Helper()

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}

	prefix := "." + filepath.Base(path) + "-"

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), prefix) &&
			strings.HasSuffix(entry.Name(), ".tmp") {
			t.Errorf(
				"unexpected temporary file: %s",
				entry.Name(),
			)
		}
	}
}

func TestProjectSaveSource(t *testing.T) {
	p := createStorageTestProject(t)

	source := `PROGRAM Example

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := FALSE;

END_PROGRAM
`

	if err := p.SaveSource(source); err != nil {
		t.Fatal(err)
	}

	assertDocumentContent(
		t,
		p.EntryPointPath(),
		source,
	)

	assertNoTemporaryFiles(t, p.EntryPointPath())
}

func TestProjectSaveHardware(t *testing.T) {
	p := createStorageTestProject(t)

	hardware := `board: arduino-uno-r4-wifi

outputs:
  LED:
    pin: 12
    active_low: false
`

	if err := p.SaveHardware(hardware); err != nil {
		t.Fatal(err)
	}

	assertDocumentContent(
		t,
		p.HardwareConfigPath(),
		hardware,
	)

	assertNoTemporaryFiles(t, p.HardwareConfigPath())
}

func TestProjectSaveEmptySource(t *testing.T) {
	p := createStorageTestProject(t)

	if err := p.SaveSource(""); err != nil {
		t.Fatal(err)
	}

	assertDocumentContent(t, p.EntryPointPath(), "")
}

func TestProjectSaveEmptyHardware(t *testing.T) {
	p := createStorageTestProject(t)

	if err := p.SaveHardware(""); err != nil {
		t.Fatal(err)
	}

	assertDocumentContent(t, p.HardwareConfigPath(), "")
}

func TestProjectSaveIncompleteSource(t *testing.T) {
	p := createStorageTestProject(t)

	source := "PROGRAM"

	if err := p.SaveSource(source); err != nil {
		t.Fatal(err)
	}

	assertDocumentContent(
		t,
		p.EntryPointPath(),
		source,
	)
}

func TestProjectSaveInvalidHardware(t *testing.T) {
	p := createStorageTestProject(t)

	hardware := "board: ["

	if err := p.SaveHardware(hardware); err != nil {
		t.Fatal(err)
	}

	assertDocumentContent(
		t,
		p.HardwareConfigPath(),
		hardware,
	)
}

func TestProjectSaveSourceRepeatedly(t *testing.T) {
	p := createStorageTestProject(t)

	for _, source := range []string{
		"First version",
		"Second version",
		"Third version",
		"",
		"Final version",
	} {
		if err := p.SaveSource(source); err != nil {
			t.Fatal(err)
		}

		assertDocumentContent(
			t,
			p.EntryPointPath(),
			source,
		)

		assertNoTemporaryFiles(t, p.EntryPointPath())
	}
}

func TestProjectSaveSourceDoesNotModifyHardware(
	t *testing.T,
) {
	p := createStorageTestProject(t)

	original, err := os.ReadFile(p.HardwareConfigPath())
	if err != nil {
		t.Fatal(err)
	}

	if err := p.SaveSource("Updated source"); err != nil {
		t.Fatal(err)
	}

	assertDocumentContent(
		t,
		p.HardwareConfigPath(),
		string(original),
	)
}

func TestProjectSaveHardwareDoesNotModifySource(
	t *testing.T,
) {
	p := createStorageTestProject(t)

	original, err := os.ReadFile(p.EntryPointPath())
	if err != nil {
		t.Fatal(err)
	}

	if err := p.SaveHardware("Updated hardware"); err != nil {
		t.Fatal(err)
	}

	assertDocumentContent(
		t,
		p.EntryPointPath(),
		string(original),
	)
}

func TestProjectSaveSourceMissingDirectory(t *testing.T) {
	p := createStorageTestProject(t)

	if err := os.Remove(p.EntryPointPath()); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(
		filepath.Dir(p.EntryPointPath()),
	); err != nil {
		t.Fatal(err)
	}

	if err := p.SaveSource("Updated source"); err == nil {
		t.Fatal("expected missing directory error")
	}
}

func TestProjectSaveSourceRenameFailure(t *testing.T) {
	p := createStorageTestProject(t)

	path := p.EntryPointPath()

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	// Force replacement to fail by using a directory
	// as the destination.
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatal(err)
	}

	sentinel := filepath.Join(path, "sentinel.txt")

	if err := os.WriteFile(
		sentinel,
		[]byte("preserve me"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	if err := p.SaveSource("Updated source"); err == nil {
		t.Fatal("expected replacement failure")
	}

	assertDocumentContent(t, sentinel, "preserve me")
	assertNoTemporaryFiles(t, path)
}

func TestProjectSaveSourceLargeDocument(t *testing.T) {
	p := createStorageTestProject(t)

	source := strings.Repeat(
		"LED := TRUE;\n",
		100000,
	)

	if err := p.SaveSource(source); err != nil {
		t.Fatal(err)
	}

	assertDocumentContent(
		t,
		p.EntryPointPath(),
		source,
	)

	assertNoTemporaryFiles(t, p.EntryPointPath())
}
