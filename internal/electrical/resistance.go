package electrical

import "fmt"

// ResistanceSeries identifies a supported
// preferred resistor value series.
type ResistanceSeries string

const (
	SeriesE12 ResistanceSeries = "E12"
	SeriesE24 ResistanceSeries = "E24"
)

const (
	MinimumResistanceOhm = 10
	MaximumResistanceOhm = 100000000
)

// preferredValues returns the base values
// for a supported resistance series.
func preferredValues(
	series ResistanceSeries,
) ([]int, error) {
	switch series {
	case SeriesE12:
		return []int{
			10, 12, 15, 18,
			22, 27, 33, 39,
			47, 56, 68, 82,
		}, nil

	case SeriesE24:
		return []int{
			10, 11, 12, 13,
			15, 16, 18, 20,
			22, 24, 27, 30,
			33, 36, 39, 43,
			47, 51, 56, 62,
			68, 75, 82, 91,
		}, nil

	default:
		return nil, fmt.Errorf(
			"unsupported resistance series %q",
			series,
		)
	}
}

// SelectResistance returns the smallest supported
// preferred resistance greater than or equal to
// the requested minimum resistance.
//
// Values are represented in whole ohms.
func SelectResistance(
	minimumOhm int,
	series ResistanceSeries,
) (int, error) {
	if minimumOhm <= 0 {
		return 0, fmt.Errorf(
			"minimum resistance must be positive",
		)
	}

	if minimumOhm > MaximumResistanceOhm {
		return 0, fmt.Errorf(
			"required resistance exceeds supported range",
		)
	}

	values, err := preferredValues(series)

	if err != nil {
		return 0, err
	}

	for multiplier := int64(1); multiplier <= MaximumResistanceOhm/10; multiplier *= 10 {

		for _, base := range values {
			resistance := int64(base) * multiplier

			if resistance > MaximumResistanceOhm {
				break
			}

			if resistance >= int64(minimumOhm) {
				return int(resistance), nil
			}
		}
	}

	return 0, fmt.Errorf(
		"no supported preferred resistance satisfies %d ohm",
		minimumOhm,
	)
}

// MinimumResistance accounts for the negative
// tolerance of a nominal resistor value.
//
// The result is expressed in milliohms so
// fractional resistance values are preserved.
func MinimumResistance(
	nominalOhm int,
	tolerancePercent int,
) (int64, error) {
	if nominalOhm < MinimumResistanceOhm ||
		nominalOhm > MaximumResistanceOhm {
		return 0, fmt.Errorf(
			"nominal resistance outside supported range",
		)
	}

	if tolerancePercent < 0 ||
		tolerancePercent > 20 {
		return 0, fmt.Errorf(
			"resistor tolerance must be between 0 and 20 percent",
		)
	}

	return int64(nominalOhm) *
		int64(100-tolerancePercent) * 10, nil
}

// ceilDivide performs upward-rounded integer
// division for nonnegative values.
//
// Callers must supply a positive denominator.
func ceilDivide(
	numerator int64,
	denominator int64,
) int64 {
	result := numerator / denominator

	if numerator%denominator != 0 {
		result++
	}

	return result
}
