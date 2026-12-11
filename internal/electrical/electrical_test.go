package electrical

import "testing"

func exampleLEDRequest() LEDRequest {
	return LEDRequest{
		MaximumDriveVoltageMV:    5000,
		MinimumForwardVoltageMV:  2000,
		TargetCurrentMA:          5,
		MaximumLEDCurrentMA:      20,
		MaximumDriveCurrentMA:    8,
		ResistorTolerancePercent: 5,
		Series:                   SeriesE24,
	}
}

func examplePullRequest() PullRequest {
	return PullRequest{
		Direction:                PullUp,
		MaximumSupplyVoltageMV:   5000,
		MaximumClosedCurrentMA:   1,
		MaximumResistanceOhm:     10000,
		ResistorTolerancePercent: 5,
		Series:                   SeriesE24,
	}
}

func TestSelectResistance(t *testing.T) {
	tests := []struct {
		minimum  int
		series   ResistanceSeries
		expected int
	}{
		{1, SeriesE24, 10},
		{10, SeriesE24, 10},
		{11, SeriesE24, 11},
		{11, SeriesE12, 12},
		{220, SeriesE24, 220},
		{221, SeriesE24, 240},
		{221, SeriesE12, 270},
		{632, SeriesE24, 680},
		{632, SeriesE12, 680},
		{900, SeriesE24, 910},
		{911, SeriesE24, 1000},
		{1000, SeriesE24, 1000},
		{100000000, SeriesE24, 100000000},
	}

	for _, test := range tests {
		result, err := SelectResistance(
			test.minimum,
			test.series,
		)

		if err != nil {
			t.Fatal(err)
		}

		if result != test.expected {
			t.Errorf(
				"%s minimum %d: expected %d, got %d",
				test.series,
				test.minimum,
				test.expected,
				result,
			)
		}
	}
}

func TestSelectResistanceInvalid(t *testing.T) {
	for _, minimum := range []int{
		-1,
		0,
		100000001,
	} {
		if _, err := SelectResistance(
			minimum,
			SeriesE24,
		); err == nil {
			t.Errorf(
				"accepted invalid minimum %d",
				minimum,
			)
		}
	}

	if _, err := SelectResistance(
		100,
		"unknown",
	); err == nil {
		t.Error("unsupported series accepted")
	}
}

func TestMinimumResistance(t *testing.T) {
	result, err := MinimumResistance(
		680,
		5,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result != 646000 {
		t.Errorf(
			"expected 646000 milliohm, got %d",
			result,
		)
	}
}

func TestMinimumResistanceInvalid(t *testing.T) {
	tests := []struct {
		resistance int
		tolerance  int
	}{
		{0, 5},
		{9, 5},
		{100000001, 5},
		{680, -1},
		{680, 21},
	}

	for _, test := range tests {
		if _, err := MinimumResistance(
			test.resistance,
			test.tolerance,
		); err == nil {
			t.Error("invalid resistance accepted")
		}
	}
}

func TestPowerRating(t *testing.T) {
	tests := []struct {
		dissipation int64
		expected    int
	}{
		{1, 125},
		{62500, 125},
		{62501, 250},
		{125000, 250},
		{125001, 500},
		{250001, 1000},
		{5000000, 10000},
	}

	for _, test := range tests {
		rating, err := RecommendPowerRating(
			test.dissipation,
		)

		if err != nil {
			t.Fatal(err)
		}

		if rating != test.expected {
			t.Errorf(
				"expected %d mW, got %d",
				test.expected,
				rating,
			)
		}
	}
}

func TestPowerRatingInvalid(t *testing.T) {
	for _, dissipation := range []int64{
		-1,
		0,
		5000001,
	} {
		if _, err := RecommendPowerRating(
			dissipation,
		); err == nil {
			t.Error("invalid dissipation accepted")
		}
	}
}

func TestLEDDesign(t *testing.T) {
	result, err := DesignLED(
		exampleLEDRequest(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.MinimumRequiredResistanceOhm != 632 {
		t.Errorf(
			"expected 632 ohm, got %d",
			result.MinimumRequiredResistanceOhm,
		)
	}

	if result.NominalResistanceOhm != 680 {
		t.Errorf(
			"expected 680 ohm, got %d",
			result.NominalResistanceOhm,
		)
	}

	if result.MinimumResistanceMilliohm != 646000 {
		t.Error("incorrect minimum resistance")
	}

	if result.MaximumCurrentMicroamp != 4644 {
		t.Errorf(
			"expected 4644 uA, got %d",
			result.MaximumCurrentMicroamp,
		)
	}

	if result.MaximumPowerMicrowatt != 13932 {
		t.Errorf(
			"expected 13932 uW, got %d",
			result.MaximumPowerMicrowatt,
		)
	}

	if result.RecommendedPowerRatingMW != 125 {
		t.Error("incorrect recommended power rating")
	}
}

func TestLEDDesignBoardCurrentDifference(t *testing.T) {
	request := exampleLEDRequest()

	request.TargetCurrentMA = 10

	if _, err := DesignLED(request); err == nil {
		t.Error("8 mA GPIO accepted a 10 mA design")
	}

	request.MaximumDriveCurrentMA = 20

	result, err := DesignLED(request)

	if err != nil {
		t.Fatal(err)
	}

	if result.NominalResistanceOhm != 330 {
		t.Errorf(
			"expected 330 ohm, got %d",
			result.NominalResistanceOhm,
		)
	}

	if result.MaximumCurrentMicroamp > 10000 {
		t.Error("calculated current exceeded target")
	}
}

func TestLEDDesignZeroTolerance(t *testing.T) {
	request := exampleLEDRequest()

	request.ResistorTolerancePercent = 0

	result, err := DesignLED(request)

	if err != nil {
		t.Fatal(err)
	}

	if result.MinimumRequiredResistanceOhm != 600 {
		t.Error("incorrect zero-tolerance resistance")
	}

	if result.NominalResistanceOhm != 620 {
		t.Error("incorrect preferred resistance")
	}
}

func TestLEDDesignHigherVoltage(t *testing.T) {
	request := exampleLEDRequest()

	request.MaximumDriveVoltageMV = 5250

	result, err := DesignLED(request)

	if err != nil {
		t.Fatal(err)
	}

	if result.NominalResistanceOhm != 750 {
		t.Errorf(
			"expected 750 ohm, got %d",
			result.NominalResistanceOhm,
		)
	}
}

func TestLEDDesignInvalidRequests(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*LEDRequest)
	}{
		{
			"zero drive voltage",
			func(r *LEDRequest) {
				r.MaximumDriveVoltageMV = 0
			},
		},
		{
			"excessive drive voltage",
			func(r *LEDRequest) {
				r.MaximumDriveVoltageMV = 60001
			},
		},
		{
			"zero forward voltage",
			func(r *LEDRequest) {
				r.MinimumForwardVoltageMV = 0
			},
		},
		{
			"no voltage headroom",
			func(r *LEDRequest) {
				r.MinimumForwardVoltageMV = 5000
			},
		},
		{
			"zero target current",
			func(r *LEDRequest) {
				r.TargetCurrentMA = 0
			},
		},
		{
			"invalid LED rating",
			func(r *LEDRequest) {
				r.MaximumLEDCurrentMA = 0
			},
		},
		{
			"invalid drive rating",
			func(r *LEDRequest) {
				r.MaximumDriveCurrentMA = 0
			},
		},
		{
			"LED current exceeded",
			func(r *LEDRequest) {
				r.TargetCurrentMA = 6
				r.MaximumLEDCurrentMA = 5
			},
		},
		{
			"GPIO current exceeded",
			func(r *LEDRequest) {
				r.TargetCurrentMA = 9
			},
		},
		{
			"invalid tolerance",
			func(r *LEDRequest) {
				r.ResistorTolerancePercent = 21
			},
		},
		{
			"invalid series",
			func(r *LEDRequest) {
				r.Series = "unknown"
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := exampleLEDRequest()

			test.modify(&request)

			if _, err := DesignLED(
				request,
			); err == nil {
				t.Error("invalid LED design accepted")
			}
		})
	}
}

// Test a broad collection of valid calculation
// inputs to detect rounding and selection errors.
func TestLEDDesignCurrentInvariant(t *testing.T) {
	for _, voltage := range []int{
		3300, 5000, 5250, 5500,
	} {
		for _, forward := range []int{
			1500, 1800, 2000, 2500, 3000,
		} {
			for _, tolerance := range []int{
				0, 1, 5, 10, 20,
			} {
				for current := 1; current <= 20; current++ {
					request := LEDRequest{
						MaximumDriveVoltageMV:    voltage,
						MinimumForwardVoltageMV:  forward,
						TargetCurrentMA:          current,
						MaximumLEDCurrentMA:      20,
						MaximumDriveCurrentMA:    20,
						ResistorTolerancePercent: tolerance,
						Series:                   SeriesE24,
					}

					result, err := DesignLED(
						request,
					)

					if err != nil {
						t.Fatal(err)
					}

					if result.MaximumCurrentMicroamp >
						int64(current)*1000 {

						t.Fatalf(
							"current invariant violated: %+v",
							request,
						)
					}

					if int64(result.RecommendedPowerRatingMW)*1000 <
						result.MaximumPowerMicrowatt*2 {

						t.Fatal("power rating invariant violated")
					}
				}
			}
		}
	}
}

func TestPullDesign(t *testing.T) {
	result, err := DesignPull(
		examplePullRequest(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.NominalResistanceOhm != 5600 {
		t.Errorf(
			"expected 5600 ohm, got %d",
			result.NominalResistanceOhm,
		)
	}

	if result.MinimumResistanceMilliohm != 5320000 {
		t.Error("incorrect minimum pull resistance")
	}

	if result.MaximumResistanceMilliohm != 5880000 {
		t.Error("incorrect maximum pull resistance")
	}

	if result.MaximumCurrentMicroamp != 940 {
		t.Errorf(
			"expected 940 uA, got %d",
			result.MaximumCurrentMicroamp,
		)
	}

	if result.MaximumPowerMicrowatt != 4700 {
		t.Errorf(
			"expected 4700 uW, got %d",
			result.MaximumPowerMicrowatt,
		)
	}

	if result.RecommendedPowerRatingMW != 125 {
		t.Error("incorrect pull resistor power rating")
	}
}

func TestPullDownDesign(t *testing.T) {
	request := examplePullRequest()

	request.Direction = PullDown

	result, err := DesignPull(request)

	if err != nil {
		t.Fatal(err)
	}

	if result.Direction != PullDown {
		t.Error("incorrect pull direction")
	}

	if result.NominalResistanceOhm != 5600 {
		t.Error("incorrect pull-down resistance")
	}
}

func TestPullDesignConflictingConstraints(t *testing.T) {
	request := examplePullRequest()

	request.MaximumResistanceOhm = 5500

	if _, err := DesignPull(request); err == nil {
		t.Error("conflicting pull constraints accepted")
	}
}

func TestPullDesignPositiveTolerance(t *testing.T) {
	request := examplePullRequest()

	request.MaximumResistanceOhm = 5600

	if _, err := DesignPull(request); err == nil {
		t.Error("positive tolerance exceeded allowed resistance")
	}
}

func TestPullDesignInvalidRequests(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*PullRequest)
	}{
		{
			"invalid direction",
			func(r *PullRequest) {
				r.Direction = "unknown"
			},
		},
		{
			"invalid supply",
			func(r *PullRequest) {
				r.MaximumSupplyVoltageMV = 0
			},
		},
		{
			"invalid current",
			func(r *PullRequest) {
				r.MaximumClosedCurrentMA = 0
			},
		},
		{
			"invalid resistance",
			func(r *PullRequest) {
				r.MaximumResistanceOhm = 0
			},
		},
		{
			"invalid tolerance",
			func(r *PullRequest) {
				r.ResistorTolerancePercent = -1
			},
		},
		{
			"invalid series",
			func(r *PullRequest) {
				r.Series = "unknown"
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := examplePullRequest()

			test.modify(&request)

			if _, err := DesignPull(
				request,
			); err == nil {
				t.Error("invalid pull design accepted")
			}
		})
	}
}

func TestCeilDivide(t *testing.T) {
	tests := []struct {
		numerator   int64
		denominator int64
		expected    int64
	}{
		{0, 5, 0},
		{10, 5, 2},
		{11, 5, 3},
		{1, 100, 1},
	}

	for _, test := range tests {
		if ceilDivide(
			test.numerator,
			test.denominator,
		) != test.expected {
			t.Error("incorrect upward rounding")
		}
	}
}

func TestLEDDesignDeterministic(t *testing.T) {
	request := exampleLEDRequest()

	first, err := DesignLED(request)

	if err != nil {
		t.Fatal(err)
	}

	for range 10 {
		next, err := DesignLED(request)

		if err != nil {
			t.Fatal(err)
		}

		if first != next {
			t.Error("nondeterministic design result")
		}
	}
}
