package main

import (
	"strings"
	"testing"
)

func TestCircuitExportValidFormats(t *testing.T) {
	for _, filename := range []string{
		"wiring.svg",
		"schematic.svg",
		"netlist.json",
		"bom.csv",
		"connections.txt",
	} {
		t.Run(filename, func(t *testing.T) {
			if err := validateCircuitExport(
				filename,
				"Example content",
			); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCircuitExportInvalidNames(t *testing.T) {
	for _, filename := range []string{
		"",
		"../netlist.json",
		"/tmp/netlist.json",
		"folder\\netlist.json",
		"invalid\x00.json",
		"firmware.exe",
		"project.yaml",
		"no-extension",
	} {
		t.Run(filename, func(t *testing.T) {
			if err := validateCircuitExport(
				filename,
				"Example content",
			); err == nil {
				t.Error("invalid filename accepted")
			}
		})
	}
}

func TestCircuitExportEmptyContent(t *testing.T) {
	for _, content := range []string{
		"",
		" ",
		"\n\t",
	} {
		if err := validateCircuitExport(
			"netlist.json",
			content,
		); err == nil {
			t.Error("empty export accepted")
		}
	}
}

func TestCircuitExportSizeLimit(t *testing.T) {
	content := strings.Repeat(
		"a",
		maximumExportBytes+1,
	)

	if err := validateCircuitExport(
		"netlist.json",
		content,
	); err == nil {
		t.Error("oversized export accepted")
	}
}

func TestCircuitExportUnicode(t *testing.T) {
	if err := validateCircuitExport(
		"bom.csv",
		"Resistance: 750 Ω, ±5%",
	); err != nil {
		t.Fatal(err)
	}
}

func TestCircuitExportInvalidUTF8(t *testing.T) {
	content := string([]byte{0xff, 0xfe})

	if err := validateCircuitExport(
		"connections.txt",
		content,
	); err == nil {
		t.Error("invalid UTF-8 accepted")
	}
}

func TestCircuitExportWithoutApplication(t *testing.T) {
	service := &HardwareService{}

	result, err := service.SaveCircuitExport(
		"netlist.json",
		"{}",
	)

	if err == nil || result.Saved {
		t.Error("export succeeded without desktop application")
	}
}
