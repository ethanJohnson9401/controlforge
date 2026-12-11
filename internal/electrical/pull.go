package electrical

import "fmt"

// PullDirection identifies the type of
// external input bias network.
type PullDirection string

const (
	PullUp   PullDirection = "pull_up"
	PullDown PullDirection = "pull_down"
)

// PullRequest describes the constraints for an
// external input pull resistor.
//
// MaximumResistanceOhm must be established from
// applicable input leakage, logic thresholds,
// noise and response-time requirements.
//
// The engine does not guess those properties.
type PullRequest struct {
	Direction PullDirection `json:"direction"`

	MaximumSupplyVoltageMV int `json:"maximumSupplyVoltageMv"`

	MaximumClosedCurrentMA int `json:"maximumClosedCurrentMa"`

	MaximumResistanceOhm int `json:"maximumResistanceOhm"`

	ResistorTolerancePercent int `json:"resistorTolerancePercent"`

	Series ResistanceSeries `json:"series"`
}

// PullDesign describes a proposed external
// pull resistor under the supplied constraints.
type PullDesign struct {
	Direction PullDirection `json:"direction"`

	NominalResistanceOhm int `json:"nominalResistanceOhm"`

	MinimumResistanceMilliohm int64 `json:"minimumResistanceMilliohm"`

	MaximumResistanceMilliohm int64 `json:"maximumResistanceMilliohm"`

	MaximumCurrentMicroamp int64 `json:"maximumCurrentMicroamp"`

	MaximumPowerMicrowatt int64 `json:"maximumPowerMicrowatt"`

	RecommendedPowerRatingMW int `json:"recommendedPowerRatingMw"`

	ResistorTolerancePercent int `json:"resistorTolerancePercent"`
}

// Validate checks an external pull-resistor request.
func (r PullRequest) Validate() error {
	switch r.Direction {
	case PullUp, PullDown:
	default:
		return fmt.Errorf(
			"unsupported pull direction %q",
			r.Direction,
		)
	}

	if r.MaximumSupplyVoltageMV <= 0 ||
		r.MaximumSupplyVoltageMV > 60000 {
		return fmt.Errorf(
			"invalid maximum supply voltage",
		)
	}

	if r.MaximumClosedCurrentMA <= 0 ||
		r.MaximumClosedCurrentMA > 1000 {
		return fmt.Errorf(
			"invalid maximum closed-contact current",
		)
	}

	if r.MaximumResistanceOhm < MinimumResistanceOhm ||
		r.MaximumResistanceOhm > MaximumResistanceOhm {
		return fmt.Errorf(
			"invalid maximum pull resistance",
		)
	}

	if r.ResistorTolerancePercent < 0 ||
		r.ResistorTolerancePercent > 20 {
		return fmt.Errorf(
			"invalid resistor tolerance",
		)
	}

	if _, err := preferredValues(r.Series); err != nil {
		return err
	}

	return nil
}

// DesignPull selects a resistor satisfying both
// maximum closed-contact current and maximum
// permitted resistance constraints.
func DesignPull(
	request PullRequest,
) (PullDesign, error) {
	if err := request.Validate(); err != nil {
		return PullDesign{}, err
	}

	supplyMV := int64(
		request.MaximumSupplyVoltageMV,
	)

	tolerance := int64(
		request.ResistorTolerancePercent,
	)

	requiredOhm := ceilDivide(
		supplyMV*100,
		int64(request.MaximumClosedCurrentMA)*
			(100-tolerance),
	)

	nominalOhm, err := SelectResistance(
		int(requiredOhm),
		request.Series,
	)

	if err != nil {
		return PullDesign{}, err
	}

	minimumMilliohm, err := MinimumResistance(
		nominalOhm,
		request.ResistorTolerancePercent,
	)

	if err != nil {
		return PullDesign{}, err
	}

	maximumMilliohm :=
		int64(nominalOhm) *
			(100 + tolerance) * 10

	// Check the positive resistance tolerance
	// against the maximum allowable resistance.

	if maximumMilliohm >
		int64(request.MaximumResistanceOhm)*1000 {

		return PullDesign{}, fmt.Errorf(
			"no preferred resistor satisfies both current and maximum resistance constraints",
		)
	}

	currentMicroamp := ceilDivide(
		supplyMV*1000000,
		minimumMilliohm,
	)

	if currentMicroamp >
		int64(request.MaximumClosedCurrentMA)*1000 {

		return PullDesign{}, fmt.Errorf(
			"closed-contact current exceeds requested limit",
		)
	}

	powerMicrowatt := ceilDivide(
		supplyMV*supplyMV*1000,
		minimumMilliohm,
	)

	powerRating, err := RecommendPowerRating(
		powerMicrowatt,
	)

	if err != nil {
		return PullDesign{}, err
	}

	return PullDesign{
		Direction: request.Direction,

		NominalResistanceOhm: nominalOhm,

		MinimumResistanceMilliohm: minimumMilliohm,

		MaximumResistanceMilliohm: maximumMilliohm,

		MaximumCurrentMicroamp: currentMicroamp,

		MaximumPowerMicrowatt: powerMicrowatt,

		RecommendedPowerRatingMW: powerRating,

		ResistorTolerancePercent: request.ResistorTolerancePercent,
	}, nil
}
