package project

import _ "embed"

//go:embed templates/main.st
var defaultSource string

//go:embed templates/hardware.yaml
var defaultHardware string

// DefaultSource returns the starter Structured Text program.
func DefaultSource() string {
	return defaultSource
}

// DefaultHardware returns the starter hardware configuration.
func DefaultHardware() string {
	return defaultHardware
}
