package electrical

import "fmt"

// LEDRequest contains the electrical assumptions
// and constraints required to design a directly
// driven LED series-resistor circuit.
//
// All current values use milliamps.
// All voltage values use millivolts.
type LEDRequest struct {
	// Maximum possible voltage applied to the
	// LED and resistor series combination.
	MaximumDriveVoltageMV int `json:"maximumDriveVoltageMv"`

	// Minimum applicable forward voltage of
	// the LED under the modeled conditions.
	MinimumForwardVoltageMV int `json:"minimumForwardVoltageMv"`

	TargetCurrentMA int `json:"targetCurrentMa"`

	MaximumLEDCurrentMA int `json:"maximumLedCurrentMa"`

	// Current limit applicable to the selected
	// GPIO and intended sourcing/sinking mode.
	MaximumDriveCurrentMA int `json:"maximumDriveCurrentMa"`

	ResistorTolerancePercent int `json:"resistorTolerancePercent"`

	Series ResistanceSeries `json:"series"`
}

// LEDDesign contains a proposed resistor selection
// and conservative estimates under the supplied
// electrical assumptions.
//
// Current and dissipation estimates are rounded
// upward to avoid understating calculated values.
type LEDDesign struct {
	MinimumRequiredResistanceOhm int `json:"minimumRequiredResistanceOhm"`

	NominalResistanceOhm int `json:"nominalResistanceOhm"`

	MinimumResistanceMilliohm int64 `json:"minimumResistanceMilliohm"`

	MaximumCurrentMicroamp int64 `json:"maximumCurrentMicroamp"`

	MaximumPowerMicrowatt int64 `json:"maximumPowerMicrowatt"`

	RecommendedPowerRatingMW int `json:"recommendedPowerRatingMw"`

	ResistorTolerancePercent int `json:"resistorTolerancePercent"`

	Series ResistanceSeries `json:"series"`
}

// Validate checks the supplied LED design constraints.
//
// Schema limits protect the supported calculation
// range. They do not establish safe hardware limits.
func (r LEDRequest) Validate() error {
	if r.MaximumDriveVoltageMV <= 0 ||
		r.MaximumDriveVoltageMV > 60000 {
		return fmt.Errorf(
			"maximum drive voltage must be between 1 and 60000 mV",
		)
	}

	if r.MinimumForwardVoltageMV <= 0 {
		return fmt.Errorf(
			"minimum forward voltage must be positive",
		)
	}

	if r.MinimumForwardVoltageMV >= r.MaximumDriveVoltageMV {
		return fmt.Errorf(
			"insufficient voltage headroom for LED circuit",
		)
	}

	if r.TargetCurrentMA <= 0 ||
		r.TargetCurrentMA > 1000 {
		return fmt.Errorf(
			"target current must be between 1 and 1000 mA",
		)
	}

	if r.MaximumLEDCurrentMA <= 0 ||
		r.MaximumLEDCurrentMA > 1000 {
		return fmt.Errorf(
			"LED current rating must be between 1 and 1000 mA",
		)
	}

	if r.MaximumDriveCurrentMA <= 0 ||
		r.MaximumDriveCurrentMA > 1000 {
		return fmt.Errorf(
			"drive current rating must be between 1 and 1000 mA",
		)
	}

	if r.TargetCurrentMA > r.MaximumLEDCurrentMA {
		return fmt.Errorf(
			"target current exceeds LED current rating",
		)
	}

	if r.TargetCurrentMA > r.MaximumDriveCurrentMA {
		return fmt.Errorf(
			"target current exceeds drive current rating",
		)
	}

	if r.ResistorTolerancePercent < 0 ||
		r.ResistorTolerancePercent > 20 {
		return fmt.Errorf(
			"resistor tolerance must be between 0 and 20 percent",
		)
	}

	if _, err := preferredValues(r.Series); err != nil {
		return err
	}

	return nil
}

// DesignLED calculates a proposed series resistor.
//
// The result is conditional on the supplied voltage,
// current, temperature-related and component assumptions.
//
// This is not a complete electrical safety assessment.
func DesignLED(
	request LEDRequest,
) (LEDDesign, error) {
	if err := request.Validate(); err != nil {
		return LEDDesign{}, err
	}

	dropMV := int64(
		request.MaximumDriveVoltageMV -
			request.MinimumForwardVoltageMV,
	)

	toleranceFactor := int64(
		100 - request.ResistorTolerancePercent,
	)

	// R = V / I
	//
	// Millivolts divided by milliamps gives ohms.
	//
	// Adjust for the lowest possible resistance
	// permitted by the specified tolerance.

	requiredOhm := ceilDivide(
		dropMV*100,
		int64(request.TargetCurrentMA)*
			toleranceFactor,
	)

	nominalOhm, err := SelectResistance(
		int(requiredOhm),
		request.Series,
	)

	if err != nil {
		return LEDDesign{}, err
	}

	minimumMilliohm, err := MinimumResistance(
		nominalOhm,
		request.ResistorTolerancePercent,
	)

	if err != nil {
		return LEDDesign{}, err
	}

	// I = V / R
	//
	// mV * 1,000,000 / milliohms
	// produces microamps.

	currentMicroamp := ceilDivide(
		dropMV*1000000,
		minimumMilliohm,
	)

	// P = V^2 / R
	//
	// mV^2 * 1000 / milliohms
	// produces microwatts.

	powerMicrowatt := ceilDivide(
		dropMV*dropMV*1000,
		minimumMilliohm,
	)

	// Verify the calculated current independently
	// of the resistance-selection calculation.

	if currentMicroamp >
		int64(request.TargetCurrentMA)*1000 {

		return LEDDesign{}, fmt.Errorf(
			"calculated current exceeds target limit",
		)
	}

	if currentMicroamp >
		int64(request.MaximumLEDCurrentMA)*1000 {

		return LEDDesign{}, fmt.Errorf(
			"calculated current exceeds LED rating",
		)
	}

	if currentMicroamp >
		int64(request.MaximumDriveCurrentMA)*1000 {

		return LEDDesign{}, fmt.Errorf(
			"calculated current exceeds drive rating",
		)
	}

	powerRating, err := RecommendPowerRating(
		powerMicrowatt,
	)

	if err != nil {
		return LEDDesign{}, err
	}

	return LEDDesign{
		MinimumRequiredResistanceOhm: int(requiredOhm),

		NominalResistanceOhm: nominalOhm,

		MinimumResistanceMilliohm: minimumMilliohm,

		MaximumCurrentMicroamp: currentMicroamp,

		MaximumPowerMicrowatt: powerMicrowatt,

		RecommendedPowerRatingMW: powerRating,

		ResistorTolerancePercent: request.ResistorTolerancePercent,

		Series: request.Series,
	}, nil
}
