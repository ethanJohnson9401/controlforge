package codegen

import (
	"fmt"
	"maps"
	"slices"

	"github.com/ethanJohnson9401/controlforge/internal/codegen/runtime"
)

// generateArithmeticRuntime emits the embedded
// checked arithmetic implementation.
func (g *Generator) generateArithmeticRuntime() {
	if !g.arithmeticRuntime {
		return
	}

	g.writeLine("// ControlForge checked arithmetic runtime")
	g.writeLine(runtime.ArithmeticSource())
	g.writeLine("")
}

// generateFaultSupport creates the fault latch,
// output deactivation function, and fault handler.
func (g *Generator) generateFaultSupport() {
	if !g.arithmeticRuntime {
		return
	}

	g.writeLine(
		"static cf::Fault cf_fault = cf::Fault::None;",
	)

	g.writeLine("")

	g.writeLine(
		"static void cf_deactivate_outputs() {",
	)

	if g.hardwareConfig != nil {
		names := slices.Sorted(
			maps.Keys(g.hardwareConfig.Outputs),
		)

		for _, name := range names {
			output := g.hardwareConfig.Outputs[name]

			level := "LOW"

			if output.ActiveLow {
				level = "HIGH"
			}

			g.writeLine(fmt.Sprintf(
				"    digitalWrite(%d, %s);",
				*output.Pin,
				level,
			))

			g.writeLine(fmt.Sprintf(
				"    %s = false;",
				g.normalizeIdentifier(name),
			))
		}
	}

	g.writeLine("}")
	g.writeLine("")

	g.writeLine(
		"static void cf_raise_fault(cf::Fault fault) {",
	)

	g.writeLine(
		"    if (cf_fault == cf::Fault::None) {",
	)

	g.writeLine("        cf_fault = fault;")
	g.writeLine("    }")

	g.writeLine("    cf_deactivate_outputs();")
	g.writeLine("}")
	g.writeLine("")
}

// generateFaultGuard prevents additional scan
// execution after a latched runtime fault.
func (g *Generator) generateFaultGuard() {
	if !g.arithmeticRuntime {
		return
	}

	g.writeLine(
		"    if (cf_fault != cf::Fault::None) {",
	)

	g.writeLine("        cf_deactivate_outputs();")
	g.writeLine("        return;")
	g.writeLine("    }")
	g.writeLine("")
}
