package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const maximumExportBytes = 16 * 1024 * 1024

type CircuitExportResult struct {
	Saved     bool   `json:"saved"`
	Cancelled bool   `json:"cancelled"`
	Path      string `json:"path"`
	Bytes     int    `json:"bytes"`
}

func validateCircuitExport(
	filename string,
	content string,
) error {
	if filename == "" ||
		filepath.Base(filename) != filename ||
		strings.ContainsAny(filename, "/\\\x00") {
		return fmt.Errorf("invalid export filename")
	}

	switch strings.ToLower(filepath.Ext(filename)) {
	case ".svg", ".json", ".csv", ".txt":
	default:
		return fmt.Errorf("unsupported export format")
	}

	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("export content is empty")
	}

	if len(content) > maximumExportBytes {
		return fmt.Errorf("export exceeds maximum supported size")
	}

	if !utf8.ValidString(content) {
		return fmt.Errorf("export contains invalid UTF-8")
	}

	return nil
}

// SaveCircuitExport saves a generated circuit
// document at a user-selected filesystem path.
func (s *HardwareService) SaveCircuitExport(
	filename string,
	content string,
) (CircuitExportResult, error) {
	if err := validateCircuitExport(
		filename,
		content,
	); err != nil {
		return CircuitExportResult{}, err
	}

	app := application.Get()

	if app == nil {
		return CircuitExportResult{},
			fmt.Errorf("desktop application is unavailable")
	}

	path, err := app.Dialog.SaveFile().
		SetFilename(filename).
		PromptForSingleSelection()

	if err != nil {
		return CircuitExportResult{}, err
	}

	if path == "" {
		return CircuitExportResult{
			Cancelled: true,
		}, nil
	}

	expectedExtension :=
		strings.ToLower(filepath.Ext(filename))

	actualExtension :=
		strings.ToLower(filepath.Ext(path))

	if actualExtension != expectedExtension {
		return CircuitExportResult{}, fmt.Errorf(
			"export filename must end with %s",
			expectedExtension,
		)
	}

	// Use exclusive creation so an existing file
	// cannot be overwritten accidentally.
	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)

	if err != nil {
		if os.IsExist(err) {
			return CircuitExportResult{}, fmt.Errorf(
				"file already exists; choose a new filename",
			)
		}

		return CircuitExportResult{}, err
	}

	count, writeErr := file.WriteString(content)

	if writeErr == nil {
		writeErr = file.Sync()
	}

	closeErr := file.Close()

	if writeErr != nil {
		_ = os.Remove(path)

		return CircuitExportResult{}, writeErr
	}

	if closeErr != nil {
		_ = os.Remove(path)

		return CircuitExportResult{}, closeErr
	}

	return CircuitExportResult{
		Saved: true,
		Path:  path,
		Bytes: count,
	}, nil
}
