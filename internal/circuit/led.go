package circuit

import (
	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/electrical"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

func designLED(
	board *hardware.BoardProfile,
	pin hardware.PinProfile,
	policy DesignPolicy,
	design *CircuitDesign,
) {
	forwardVoltage, _ := design.Component.Parameter(
		"forward_voltage_mv",
	)

	targetCurrent, _ := design.Component.Parameter(
		"target_current_ma",
	)

	maximumCurrent, _ := design.Component.Parameter(
		"max_current_ma",
	)

	var driveCurrent int

	if design.ActiveLow {
		design.Topology = TopologyLEDSink

		driveCurrent = policy.MaximumSinkCurrentMA

		rail, exists := board.GetPowerRail("5V")

		if !exists ||
			rail.Kind != hardware.PowerRailOutput ||
			rail.VoltageMV != pin.LogicVoltageMV {

			design.block(
				"unsupported_supply_rail",
				"No matching board supply rail is available for this current-sinking topology.",
			)

			return
		}

		design.warn(
			"supply_budget_unverified",
			"The available supply rail current budget and GPIO off-state voltage compatibility must be verified.",
		)
	} else {
		design.Topology = TopologyLEDSource

		driveCurrent = policy.MaximumSourceCurrentMA
	}

	if policy.MaximumDriveVoltageMV <
		pin.LogicVoltageMV {

		design.block(
			"drive_voltage_bound_required",
			"Supply a maximum drive voltage bound at least as high as the board's nominal logic voltage.",
		)

		return
	}

	if driveCurrent <= 0 {
		design.block(
			"drive_current_bound_required",
			"Supply an applicable GPIO sourcing or sinking current limit.",
		)

		return
	}

	driveCurrent = min(
		driveCurrent,
		pin.CurrentLimitMA,
	)

	calculation, err := electrical.DesignLED(
		electrical.LEDRequest{
			MaximumDriveVoltageMV: policy.MaximumDriveVoltageMV,

			MinimumForwardVoltageMV: forwardVoltage,

			TargetCurrentMA: targetCurrent,

			MaximumLEDCurrentMA: maximumCurrent,

			MaximumDriveCurrentMA: driveCurrent,

			ResistorTolerancePercent: policy.ResistorTolerancePercent,

			Series: policy.ResistanceSeries,
		},
	)

	if err != nil {
		design.block(
			"led_calculation_failed",
			err.Error(),
		)

		return
	}

	resistor, err := newSupportingResistor(
		design.Component.ID+"-series-resistor",
		design.Variable+" series resistor",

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

	design.LEDCalculation = &calculation

	design.SupportingComponents = append(
		design.SupportingComponents,
		resistor,
	)

	design.addDiagnostic(
		"series_resistor_proposed",
		components.SeverityInfo,
		"A series resistor has been calculated using the supplied design constraints.",
	)

	design.warn(
		"led_operating_conditions_unverified",
		"Verify the supplied voltage bounds, LED forward-voltage range, GPIO drive characteristics and resistor operating conditions.",
	)
}

// newSupportingResistor converts an electrical
// calculation into a catalog component instance.
func newSupportingResistor(
	id string,
	label string,
	resistanceOhm int,
	powerRatingMW int,
	tolerancePercent int,
) (components.Instance, error) {
	return components.NewInstance(
		id,
		components.ComponentResistor,
		label,

		map[string]int{
			"resistance_ohm": resistanceOhm,

			"power_rating_mw": powerRatingMW,

			"tolerance_percent": tolerancePercent,
		},
	)
}
