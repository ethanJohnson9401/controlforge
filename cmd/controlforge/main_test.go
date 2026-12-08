package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadSourceFile(t *testing.T) {
	// Arrange
	const expected string = "Motor := Button AND NOT LimitSwitch;"

	directory := t.TempDir()
	path := filepath.Join(directory, "temp.st")

	err := os.WriteFile(path, []byte(expected), 0644)

	if err != nil {
		t.Fatalf("Error creating temp file: %v", err)
	}

	// Act

	value, err := readSourceFile(path)

	if err != nil {
		t.Fatalf("Error reading temp file: %v", err)
	}

	// Assert

	if value != expected {
		t.Fatalf("expected %q, got %q", expected, value)
	}

}

func TestReadSourceFileNotFound(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "temp.st")

	data, err := readSourceFile(path)

	if err == nil {
		t.Fatalf("expected an error, got %v", err)
	}

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}

	if data != "" {
		t.Errorf("expected empty string, got %q", data)
	}
}

func TestReadSourceFileEmpty(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "temp.st")
	err := os.WriteFile(path, []byte(""), 0644)

	if err != nil {
		t.Fatalf("error creating temp file: %v", err)
	}

	value, err := readSourceFile(path)

	if err != nil {
		t.Fatalf("error reading temp file: %v", err)
	}

	if value != "" {
		t.Fatalf("expected empty string, got %q", value)
	}

}

func TestReadSourceFileMultiline(t *testing.T) {
	const source string = `PROGRAM Sorter
			Motor := Button AND NOT LimitSwitch;
		END_PROGRAM`

	directory := t.TempDir()
	path := filepath.Join(directory, "temp.st")
	err := os.WriteFile(path, []byte(source), 0644)

	if err != nil {
		t.Fatalf("error creating temp file: %v", err)
	}

	value, err := readSourceFile(path)

	if err != nil {
		t.Fatalf("error reading temp file: %v", err)
	}

	if value != source {
		t.Fatalf("expected %q, got %q", source, value)
	}
}
