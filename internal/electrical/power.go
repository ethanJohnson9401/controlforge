package electrical

import "fmt"

// MaximumPowerRatingMW defines the upper limit
// of the currently supported rating catalog.
const MaximumPowerRatingMW = 10000

// RecommendPowerRating selects a preferred
// resistor rating with at least 2x calculated
// steady-state power dissipation.
//
// This does not account for ambient temperature,
// enclosure conditions, mounting or pulse loads.
//
// Input: microwatts.
// Output: milliwatts.
func RecommendPowerRating(
	dissipationMicrowatt int64,
) (int, error) {
	if dissipationMicrowatt <= 0 {
		return 0, fmt.Errorf(
			"power dissipation must be positive",
		)
	}

	maximumSupportedMicrowatt :=
		int64(MaximumPowerRatingMW) * 1000 / 2

	if dissipationMicrowatt > maximumSupportedMicrowatt {
		return 0, fmt.Errorf(
			"required power rating exceeds supported range",
		)
	}

	ratingsMW := []int{
		125,
		250,
		500,
		1000,
		2000,
		3000,
		5000,
		10000,
	}

	for _, rating := range ratingsMW {
		ratingMicrowatt := int64(rating) * 1000

		if dissipationMicrowatt*2 <= ratingMicrowatt {
			return rating, nil
		}
	}

	return 0, fmt.Errorf(
		"no suitable resistor power rating",
	)
}
