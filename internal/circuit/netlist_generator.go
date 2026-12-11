package circuit

import (
	"fmt"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/components"
)

// GenerateNetlist produces a logical electrical
// netlist from a validated circuit design request.
func GenerateNetlist(
	request DesignRequest,
) NetlistResult {
	design := GenerateDesign(request)

	result := NetlistResult{
		Design: design,

		Errors: append(
			[]string{},
			design.Errors...,
		),

		Warnings: append(
			[]string{},
			design.Warnings...,
		),
	}

	if !design.ReadyForNetlist {
		return result
	}

	builder := newNetlistBuilder(
		design.BoardID,
	)

	for _, circuit := range design.Circuits {
		if err := buildCircuit(
			builder,
			circuit,
		); err != nil {
			result.Errors = append(
				result.Errors,

				fmt.Sprintf(
					"%s: %s",
					circuit.Variable,
					err.Error(),
				),
			)

			return result
		}
	}

	netlist := builder.finish()

	if err := netlist.Validate(); err != nil {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)

		return result
	}

	result.Success = true
	result.Netlist = &netlist

	return result
}

func buildCircuit(
	builder *netlistBuilder,
	design CircuitDesign,
) error {
	if design.Status != DesignProposed {
		return fmt.Errorf(
			"cannot generate a blocked circuit",
		)
	}

	if err := builder.addPrimary(design); err != nil {
		return err
	}

	if err := builder.addSupporting(design); err != nil {
		return err
	}

	switch design.Topology {
	case TopologyLEDSource,
		TopologyLEDSink:

		return buildLEDNetlist(
			builder,
			design,
		)

	case TopologyInternalPullup,
		TopologyExternalPullup,
		TopologyExternalPulldown:

		return buildSwitchNetlist(
			builder,
			design,
		)

	case TopologyOnboard:
		if design.Component.DefinitionID !=
			components.ComponentBuiltInLED {

			return fmt.Errorf(
				"unsupported onboard component",
			)
		}

		if len(design.SupportingComponents) != 0 {
			return fmt.Errorf(
				"onboard component must not have external support components",
			)
		}

		// The physical connection already exists
		// on the board. No external net is required.
		return nil

	default:
		return fmt.Errorf(
			"unsupported topology %q",
			design.Topology,
		)
	}
}

func buildLEDNetlist(
	builder *netlistBuilder,
	design CircuitDesign,
) error {
	if design.Component.DefinitionID !=
		components.ComponentLED {

		return fmt.Errorf(
			"LED topology requires an external LED",
		)
	}

	resistor, err := supportingResistor(design)

	if err != nil {
		return err
	}

	ledID := design.Component.ID

	anode := componentEndpoint(
		ledID,
		"anode",
	)

	cathode := componentEndpoint(
		ledID,
		"cathode",
	)

	r1 := componentEndpoint(
		resistor.ID,
		"p1",
	)

	r2 := componentEndpoint(
		resistor.ID,
		"p2",
	)

	gpio := boardEndpoint(
		design.PinID,
	)

	signalID := "gpio-" +
		strings.ToLower(design.PinID)

	seriesID := "series-" + ledID

	// The resistor-to-anode connection is the
	// same for both supported LED topologies.

	if err := builder.connect(
		seriesID,
		design.Variable+" series connection",
		NetIntermediate,
		r2,
		anode,
	); err != nil {
		return err
	}

	switch design.Topology {
	case TopologyLEDSource:
		// GPIO -> resistor -> LED -> GND

		if err := builder.connect(
			signalID,
			design.PinID,
			NetSignal,
			gpio,
			r1,
		); err != nil {
			return err
		}

		return builder.connectGround(
			cathode,
		)

	case TopologyLEDSink:
		// 5V -> resistor -> LED -> GPIO

		if err := builder.connectSupply(
			r1,
		); err != nil {
			return err
		}

		return builder.connect(
			signalID,
			design.PinID,
			NetSignal,
			gpio,
			cathode,
		)

	default:
		return fmt.Errorf(
			"invalid LED topology",
		)
	}
}

func buildSwitchNetlist(
	builder *netlistBuilder,
	design CircuitDesign,
) error {
	switch design.Component.DefinitionID {
	case components.ComponentPushButton,
		components.ComponentSPSTSwitch:
	default:
		return fmt.Errorf(
			"switch topology requires a switch component",
		)
	}

	switchID := design.Component.ID

	sw1 := componentEndpoint(
		switchID,
		"p1",
	)

	sw2 := componentEndpoint(
		switchID,
		"p2",
	)

	gpio := boardEndpoint(
		design.PinID,
	)

	signalID := "gpio-" +
		strings.ToLower(design.PinID)

	if design.Topology == TopologyInternalPullup {
		if len(design.SupportingComponents) != 0 {
			return fmt.Errorf(
				"internal pull-up must not generate an external resistor",
			)
		}

		if err := builder.connect(
			signalID,
			design.PinID,
			NetSignal,
			gpio,
			sw1,
		); err != nil {
			return err
		}

		return builder.connectGround(
			sw2,
		)
	}

	resistor, err := supportingResistor(
		design,
	)

	if err != nil {
		return err
	}

	r1 := componentEndpoint(
		resistor.ID,
		"p1",
	)

	r2 := componentEndpoint(
		resistor.ID,
		"p2",
	)

	switch design.Topology {
	case TopologyExternalPullup:
		// 5V -> resistor -> GPIO node
		// GPIO node -> switch -> GND

		if err := builder.connect(
			signalID,
			design.PinID,
			NetSignal,
			gpio,
			sw1,
			r2,
		); err != nil {
			return err
		}

		if err := builder.connectSupply(
			r1,
		); err != nil {
			return err
		}

		return builder.connectGround(
			sw2,
		)

	case TopologyExternalPulldown:
		// 5V -> switch -> GPIO node
		// GPIO node -> resistor -> GND

		if err := builder.connect(
			signalID,
			design.PinID,
			NetSignal,
			gpio,
			sw2,
			r1,
		); err != nil {
			return err
		}

		if err := builder.connectSupply(
			sw1,
		); err != nil {
			return err
		}

		return builder.connectGround(
			r2,
		)

	default:
		return fmt.Errorf(
			"invalid switch topology",
		)
	}
}
