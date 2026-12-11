package main

import (
	"fmt"
	"slices"

	"github.com/ethanJohnson9401/controlforge/internal/circuit"
)

// CircuitGenerationResult contains both visual
// representations of a single electrical netlist.
//
// Success indicates that the generation pipeline
// completed, not that electrical safety is certified.
type CircuitGenerationResult struct {
	Success bool `json:"success"`

	Design circuit.DesignResult `json:"design"`

	Netlist *circuit.Netlist `json:"netlist,omitempty"`

	Allocation *circuit.PhysicalAllocation `json:"allocation,omitempty"`

	Physical *circuit.WiringScene `json:"physical,omitempty"`

	Schematic *circuit.SchematicScene `json:"schematic,omitempty"`

	Errors []string `json:"errors"`

	Warnings []string `json:"warnings"`
}

// GenerateCircuit generates both circuit views
// from the current editor buffers.
//
// The operation does not modify project files,
// compile firmware or communicate with hardware.
func (s *HardwareService) GenerateCircuit(
	request circuit.DesignRequest,
) CircuitGenerationResult {
	electrical := circuit.GenerateNetlist(request)

	result := CircuitGenerationResult{
		Design: electrical.Design,

		Errors: append(
			[]string{},
			electrical.Errors...,
		),

		Warnings: append(
			[]string{},
			electrical.Warnings...,
		),
	}

	fail := func(stage string, err error) CircuitGenerationResult {
		result.Errors = append(
			result.Errors,
			fmt.Sprintf("%s: %s", stage, err),
		)

		return result
	}

	if !electrical.Success ||
		electrical.Netlist == nil {

		if len(result.Errors) == 0 {
			result.Errors = append(
				result.Errors,
				"electrical netlist generation failed",
			)
		}

		return result
	}

	netlist := electrical.Netlist

	allocation, err := circuit.AllocatePhysical(
		*netlist,
	)

	if err != nil {
		return fail("Physical allocation", err)
	}

	physical, err := circuit.BuildWiringScene(
		*netlist,
		allocation,
	)

	if err != nil {
		return fail("Physical layout", err)
	}

	schematic, err := circuit.BuildSchematic(
		*netlist,
	)

	if err != nil {
		return fail("Electrical schematic", err)
	}

	appendWarnings := func(warnings []string) {
		for _, warning := range warnings {
			if !slices.Contains(
				result.Warnings,
				warning,
			) {
				result.Warnings = append(
					result.Warnings,
					warning,
				)
			}
		}
	}

	appendWarnings(allocation.Warnings)
	appendWarnings(physical.Warnings)
	appendWarnings(schematic.Warnings)

	// Publish the visual models together only
	// after all generation stages succeed.
	result.Netlist = netlist
	result.Allocation = &allocation
	result.Physical = &physical
	result.Schematic = &schematic
	result.Success = true

	return result
}
