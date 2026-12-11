package circuit

import (
	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/electrical"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func designSwitch(
	board *hardware.BoardProfile,
	pin hardware.PinProfile,
	policy DesignPolicy,
	design *CircuitDesign,
) {
	switch design.InputMode {
	case "INPUT_PULLUP":
		design.Topology = TopologyInternalPullup

		design.warn(
			"internal_pullup_conditions_unverified",
			"Verify the internal pull-up characteristics, switch contact ratings, wiring length and electrical noise requirements.",
		)

		return

	case "INPUT":
		designExternalPull(
			board,
			pin,
			policy,
			design,
		)

	default:
		design.block(
			"unsupported_switch_mode",
			"Selected input mode has no supported switch topology.",
		)
	}
}

func designExternalPull(
	board *hardware.BoardProfile,
	pin hardware.PinProfile,
	policy DesignPolicy,
	design *CircuitDesign,
) {
	var direction electrical.PullDirection

	if design.ActiveLow {
		design.Topology = TopologyExternalPullup

		direction = electrical.PullUp
	} else {
		design.Topology = TopologyExternalPulldown

		direction = electrical.PullDown
	}

	rail, exists := board.GetPowerRail("5V")

	if !exists ||
		rail.Kind != hardware.PowerRailOutput ||
		rail.VoltageMV != pin.LogicVoltageMV {

		design.block(
			"unsupported_pull_supply",
			"No matching board supply rail exists for the proposed switch circuit.",
		)

		return
	}

	if policy.MaximumDriveVoltageMV <
		rail.VoltageMV {

		design.block(
			"pull_voltage_bound_required",
			"An applicable maximum supply voltage bound is required.",
		)

		return
	}

	if policy.MaximumPullResistanceOhm <= 0 ||
		policy.MaximumPullCurrentMA <= 0 {

		design.block(
			"pull_constraints_required",
			"External bias circuits require explicit maximum resistance and closed-contact current constraints.",
		)

		return
	}

	calculation, err := electrical.DesignPull(
		electrical.PullRequest{
			Direction: direction,

			MaximumSupplyVoltageMV: policy.MaximumDriveVoltageMV,

			MaximumClosedCurrentMA: policy.MaximumPullCurrentMA,

			MaximumResistanceOhm: policy.MaximumPullResistanceOhm,

			ResistorTolerancePercent: policy.ResistorTolerancePercent,

			Series: policy.ResistanceSeries,
		},
	)

	if err != nil {
		design.block(
			"pull_calculation_failed",
			err.Error(),
		)

		return
	}

	resistor, err := newSupportingResistor(
		design.Component.ID+"-pull-resistor",
		design.Variable+" pull resistor",

		calculation.NominalResistanceOhm,
		calculation.RecommendedPowerRatingMW,
		calculation.ResistorTolerancePercent,
	)

	if err != nil {
		design.block(
			"supporting_component_failed",
			err.Error(),
		)

		return
	}

	design.PullCalculation = &calculation

	design.SupportingComponents = append(
		design.SupportingComponents,
		resistor,
	)

	design.addDiagnostic(
		"external_pull_resistor_proposed",
		components.SeverityInfo,
		"An external bias resistor has been calculated.",
	)

	design.warn(
		"input_characteristics_unverified",
		"Verify input voltage limits, leakage current, switching thresholds, contact ratings, response time and supply current budget.",
	)
}
