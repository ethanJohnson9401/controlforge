package firmware

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRequiredFirmwareArtifact(t *testing.T) {
	tests := []struct {
		fqbn     string
		expected string
	}{
		{
			"arduino:avr:uno",
			"sketch.ino.hex",
		},
		{
			"arduino:renesas_uno:unor4wifi",
			"sketch.ino.bin",
		},
	}

	for _, test := range tests {
		t.Run(test.fqbn, func(t *testing.T) {
			filename, err := RequiredFirmwareArtifact(
				test.fqbn,
			)
			if err != nil {
				t.Fatal(err)
			}

			if filename != test.expected {
				t.Error("incorrect firmware filename")
			}
		})
	}
}

func TestRequiredFirmwareArtifactUnsupported(t *testing.T) {
	_, err := RequiredFirmwareArtifact(
		"unsupported:board:test",
	)

	if err == nil {
		t.Fatal("expected unsupported board error")
	}
}

func TestVerifyBuildArtifacts(t *testing.T) {
	for _, fqbn := range []string{
		"arduino:avr:uno",
		"arduino:renesas_uno:unor4wifi",
	} {
		t.Run(fqbn, func(t *testing.T) {
			directory := t.TempDir()

			filename, err := RequiredFirmwareArtifact(
				fqbn,
			)
			if err != nil {
				t.Fatal(err)
			}

			path := filepath.Join(
				directory,
				filename,
			)

			if err := os.WriteFile(
				path,
				[]byte("mock firmware"),
				0644,
			); err != nil {
				t.Fatal(err)
			}

			build := BuildResult{
				Success:           true,
				FQBN:              fqbn,
				ArtifactDirectory: directory,
			}

			if err := VerifyBuildArtifacts(build); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestVerifyBuildArtifactsFailedBuild(t *testing.T) {
	build := BuildResult{
		Success:           false,
		FQBN:              unoR4FQBN,
		ArtifactDirectory: t.TempDir(),
	}

	if err := VerifyBuildArtifacts(build); err == nil {
		t.Fatal("expected failed build rejection")
	}
}

func TestVerifyBuildArtifactsMissingDirectory(t *testing.T) {
	build := BuildResult{
		Success: true,
		FQBN:    unoR4FQBN,
	}

	if err := VerifyBuildArtifacts(build); err == nil {
		t.Fatal("expected missing directory rejection")
	}
}

func TestVerifyBuildArtifactsMissingBinary(t *testing.T) {
	build := BuildResult{
		Success:           true,
		FQBN:              unoR4FQBN,
		ArtifactDirectory: t.TempDir(),
	}

	if err := VerifyBuildArtifacts(build); err == nil {
		t.Fatal("expected missing binary rejection")
	}
}

func TestVerifyBuildArtifactsEmptyBinary(t *testing.T) {
	directory := t.TempDir()

	path := filepath.Join(
		directory,
		"sketch.ino.bin",
	)

	if err := os.WriteFile(
		path,
		[]byte{},
		0644,
	); err != nil {
		t.Fatal(err)
	}

	build := BuildResult{
		Success:           true,
		FQBN:              unoR4FQBN,
		ArtifactDirectory: directory,
	}

	if err := VerifyBuildArtifacts(build); err == nil {
		t.Fatal("expected empty binary rejection")
	}
}

func TestVerifyBuildArtifactsInvalidFileType(t *testing.T) {
	directory := t.TempDir()

	path := filepath.Join(
		directory,
		"sketch.ino.bin",
	)

	if err := os.Mkdir(
		path,
		0755,
	); err != nil {
		t.Fatal(err)
	}

	build := BuildResult{
		Success:           true,
		FQBN:              unoR4FQBN,
		ArtifactDirectory: directory,
	}

	if err := VerifyBuildArtifacts(build); err == nil {
		t.Fatal("expected invalid file type rejection")
	}
}
