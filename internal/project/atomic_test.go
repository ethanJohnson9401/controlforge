package project

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

func TestAtomicWriteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.txt")
	expected := []byte("ControlForge")

	if err := atomicWriteFile(
		path,
		expected,
		0644,
	); err != nil {
		t.Fatal(err)
	}

	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(actual, expected) {
		t.Errorf(
			"expected %q, got %q",
			expected,
			actual,
		)
	}
}

func TestAtomicWriteFileOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.txt")

	if err := atomicWriteFile(
		path,
		[]byte("original content"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	if err := atomicWriteFile(
		path,
		[]byte("updated"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "updated" {
		t.Errorf("unexpected content: %q", data)
	}
}

func TestAtomicWriteFileEmptyData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.txt")

	if err := atomicWriteFile(
		path,
		[]byte{},
		0644,
	); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if info.Size() != 0 {
		t.Error("expected an empty file")
	}
}

func TestAtomicWriteFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permissions are not supported on Windows")
	}

	path := filepath.Join(t.TempDir(), "test.txt")

	if err := atomicWriteFile(
		path,
		[]byte("content"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if info.Mode().Perm() != 0644 {
		t.Errorf(
			"expected permissions 0644, got %04o",
			info.Mode().Perm(),
		)
	}
}

func TestAtomicWriteFileMissingParent(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"missing",
		"test.txt",
	)

	if err := atomicWriteFile(
		path,
		[]byte("content"),
		0644,
	); err == nil {
		t.Fatal("expected filesystem error")
	}
}

func TestAtomicWriteFileNoTemporaryFiles(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "test.txt")

	if err := atomicWriteFile(
		path,
		[]byte("content"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatalf(
			"expected one file, found %d",
			len(entries),
		)
	}

	if entries[0].Name() != "test.txt" {
		t.Error("unexpected temporary file")
	}
}

func TestAtomicWriteFileRenameFailure(t *testing.T) {
	root := t.TempDir()

	// A regular file cannot replace a nonempty directory.
	destination := filepath.Join(root, "destination")

	if err := os.Mkdir(destination, 0755); err != nil {
		t.Fatal(err)
	}

	existing := filepath.Join(destination, "important.txt")

	if err := os.WriteFile(
		existing,
		[]byte("preserve me"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	err := atomicWriteFile(
		destination,
		[]byte("replacement"),
		0644,
	)
	if err == nil {
		t.Fatal("expected replacement failure")
	}

	data, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "preserve me" {
		t.Error("existing data was modified")
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Error("temporary file was not cleaned up")
	}
}

func TestAtomicConfigRepeatedSave(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ConfigFilename)

	names := []string{
		"FirstProject",
		"SecondProject",
		"ThirdProject",
	}

	for _, name := range names {
		config := NewConfig(name)

		if err := SaveConfig(path, config); err != nil {
			t.Fatal(err)
		}

		result, err := LoadConfig(path)
		if err != nil {
			t.Fatal(err)
		}

		if result != config {
			t.Errorf(
				"expected %+v, got %+v",
				config,
				result,
			)
		}
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Error("temporary configuration files remain")
	}
}

func TestAtomicConfigConcurrentReadWrite(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux atomic rename semantics")
	}

	path := filepath.Join(t.TempDir(), ConfigFilename)

	first := NewConfig("FirstProject")
	second := NewConfig("SecondProject")

	if err := SaveConfig(path, first); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	wg.Add(2)

	// Writer repeatedly replaces the configuration.
	go func() {
		defer wg.Done()

		for i := 0; i < 50; i++ {
			config := first

			if i%2 == 0 {
				config = second
			}

			if err := SaveConfig(path, config); err != nil {
				t.Errorf("save failed: %v", err)
				return
			}
		}
	}()

	// Reader must never observe partially written JSON.
	go func() {
		defer wg.Done()

		for i := 0; i < 100; i++ {
			config, err := LoadConfig(path)
			if err != nil {
				t.Errorf("load failed: %v", err)
				return
			}

			if config != first && config != second {
				t.Errorf(
					"unexpected configuration: %+v",
					config,
				)
				return
			}
		}
	}()

	wg.Wait()
}
