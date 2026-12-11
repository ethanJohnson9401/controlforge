package firmware

import (
	"os"
	"path/filepath"
	"testing"
)

const exampleSketch = `#include <Arduino.h>

void setup() {
    pinMode(13, OUTPUT);
}

void loop() {
    digitalWrite(13, HIGH);
}
`

func TestExportSketch(t *testing.T) {
	build := filepath.Join(
		t.TempDir(),
		"build",
	)

	sketch, err := ExportSketch(
		build,
		exampleSketch,
	)
	if err != nil {
		t.Fatal(err)
	}

	expectedDirectory := filepath.Join(
		build,
		"sketch",
	)

	expectedPath := filepath.Join(
		expectedDirectory,
		"sketch.ino",
	)

	if sketch.Directory != expectedDirectory {
		t.Error("incorrect sketch directory")
	}

	if sketch.Path != expectedPath {
		t.Error("incorrect sketch path")
	}

	data, err := os.ReadFile(sketch.Path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != exampleSketch {
		t.Error("incorrect exported source")
	}
}

func TestExportSketchOverwrite(t *testing.T) {
	build := t.TempDir()

	first, err := ExportSketch(
		build,
		exampleSketch,
	)
	if err != nil {
		t.Fatal(err)
	}

	updated := `void setup() {}
void loop() {}
`

	second, err := ExportSketch(
		build,
		updated,
	)
	if err != nil {
		t.Fatal(err)
	}

	if first != second {
		t.Error("export destination changed")
	}

	data, err := os.ReadFile(second.Path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != updated {
		t.Error("sketch was not replaced")
	}
}

func TestExportSketchInvalidDirectory(t *testing.T) {
	for _, directory := range []string{"", "   "} {
		_, err := ExportSketch(
			directory,
			exampleSketch,
		)

		if err == nil {
			t.Error("expected invalid directory error")
		}
	}
}

func TestExportSketchEmptySource(t *testing.T) {
	for _, source := range []string{"", "   "} {
		build := t.TempDir()

		_, err := ExportSketch(build, source)

		if err == nil {
			t.Error("expected empty source error")
		}

		entries, err := os.ReadDir(build)
		if err != nil {
			t.Fatal(err)
		}

		if len(entries) != 0 {
			t.Error("invalid export created files")
		}
	}
}

func TestExportSketchInvalidDestination(t *testing.T) {
	build := t.TempDir()

	path := filepath.Join(build, "sketch")

	if err := os.WriteFile(
		path,
		[]byte("preserve me"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	_, err := ExportSketch(
		build,
		exampleSketch,
	)

	if err == nil {
		t.Fatal("expected filesystem error")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "preserve me" {
		t.Error("existing file was modified")
	}
}

func TestExportSketchNaming(t *testing.T) {
	sketch, err := ExportSketch(
		t.TempDir(),
		exampleSketch,
	)
	if err != nil {
		t.Fatal(err)
	}

	expected := filepath.Base(
		sketch.Directory,
	) + ".ino"

	if filepath.Base(sketch.Path) != expected {
		t.Error("invalid Arduino sketch naming")
	}
}

func TestExportSketchTemporaryCleanup(t *testing.T) {
	sketch, err := ExportSketch(
		t.TempDir(),
		exampleSketch,
	)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(sketch.Directory)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatalf(
			"expected one sketch file, got %d",
			len(entries),
		)
	}

	if entries[0].Name() != SketchFilename {
		t.Error("unexpected file in sketch directory")
	}
}

func TestExportSketchRenameFailure(t *testing.T) {
	build := t.TempDir()

	destination := filepath.Join(
		build,
		SketchDirectoryName,
		SketchFilename,
	)

	if err := os.MkdirAll(
		destination,
		0755,
	); err != nil {
		t.Fatal(err)
	}

	sentinel := filepath.Join(
		destination,
		"sentinel.txt",
	)

	if err := os.WriteFile(
		sentinel,
		[]byte("preserve me"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := ExportSketch(
		build,
		exampleSketch,
	); err == nil {
		t.Fatal("expected replacement failure")
	}

	data, err := os.ReadFile(sentinel)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "preserve me" {
		t.Error("existing destination was modified")
	}

	entries, err := os.ReadDir(
		filepath.Dir(destination),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Error("temporary files were not cleaned up")
	}
}
