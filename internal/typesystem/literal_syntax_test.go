package typesystem

import "testing"

func TestExtendedNumericSpelling(t *testing.T) {
	tests := []struct {
		text     string
		explicit string
		decimal  string
		real     bool
		base     int
	}{
		{"150", "", "150", false, 10},
		{"INT#150", INT, "150", false, 10},
		{"int#-150", INT, "-150", false, 10},
		{"INT#+150", INT, "+150", false, 10},

		{"100_000", "", "100000", false, 10},
		{"DINT#100_000", DINT, "100000", false, 10},

		{"2#1010", "", "10", false, 2},
		{"8#377", "", "255", false, 8},
		{"16#FF", "", "255", false, 16},

		{"UINT#16#FF_FF", UINT, "65535", false, 16},
		{"UINT#2#1111_0000", UINT, "240", false, 2},
		{"UINT#8#377", UINT, "255", false, 8},

		{"INT#-16#80", INT, "-128", false, 16},

		{
			"ULINT#16#FFFF_FFFF_FFFF_FFFF",
			ULINT,
			"18446744073709551615",
			false,
			16,
		},

		{"REAL#23.75", REAL, "23.75", true, 10},
		{"REAL#150", REAL, "150", false, 10},
		{"REAL#-1.5E-3", REAL, "-1.5E-3", true, 10},

		{
			"1_000.25_5e+0_2",
			"",
			"1000.255e+02",
			true,
			10,
		},
	}

	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			got, err := ParseNumericSpelling(
				test.text,
			)

			if err != nil {
				t.Fatal(err)
			}

			want := NumericSpelling{
				ExplicitType: test.explicit,
				Decimal:      test.decimal,
				Real:         test.real,
				Base:         test.base,
			}

			if got != want {
				t.Errorf(
					"expected %+v, got %+v",
					want,
					got,
				)
			}
		})
	}
}

func TestExtendedNumericInvalidSpelling(t *testing.T) {
	for _, text := range []string{
		"",
		"INT#",
		"INT#-",
		"INT##150",
		"INT#--150",
		"UNKNOWN#150",
		"BOOL#1",
		"LREAL#1.0",

		"1__000",
		"_100",
		"100_",
		"1_.5",
		"1._5",
		"1e_3",
		"1e+_3",

		"2#102",
		"8#378",
		"16#FG",
		"16#",
		"16#_FF",
		"16#FF_",
		"16#F__F",

		"3#100",
		"10#100",
		"0xFF",

		"INT#23.75",
		"REAL#16#FF",
		"-INT#150",
	} {
		t.Run(text, func(t *testing.T) {
			if _, err := ParseNumericSpelling(text); err == nil {
				t.Error("invalid literal accepted")
			}
		})
	}
}

func TestExtendedNumericResolution(t *testing.T) {
	tests := []struct {
		text   string
		target string
		real   bool
		cpp    string
	}{
		{
			"INT#150",
			INT,
			false,
			"static_cast<int16_t>(150LL)",
		},
		{
			"INT#-150",
			INT,
			false,
			"static_cast<int16_t>(-150LL)",
		},
		{
			"DINT#100_000",
			DINT,
			false,
			"static_cast<int32_t>(100000LL)",
		},
		{
			"UINT#16#FF_FF",
			UINT,
			false,
			"static_cast<uint16_t>(65535ULL)",
		},
		{
			"2#1010",
			INT,
			false,
			"static_cast<int16_t>(10LL)",
		},
		{
			"ULINT#16#FFFF_FFFF_FFFF_FFFF",
			ULINT,
			false,
			"static_cast<uint64_t>(18446744073709551615ULL)",
		},
		{
			"LINT#-16#8000_0000_0000_0000",
			LINT,
			false,
			"static_cast<int64_t>((-9223372036854775807LL - 1LL))",
		},
		{
			"REAL#23.75",
			REAL,
			true,
			"23.75f",
		},
		{
			"REAL#150",
			REAL,
			false,
			"150.0f",
		},
	}

	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			result, err := ResolveNumericLiteral(
				test.text,
				test.real,
				test.target,
			)

			if err != nil {
				t.Fatal(err)
			}

			if result.CPP != test.cpp {
				t.Errorf(
					"expected %q, got %q",
					test.cpp,
					result.CPP,
				)
			}
		})
	}
}

func TestExtendedNumericInvalidResolution(t *testing.T) {
	tests := []struct {
		text   string
		target string
		real   bool
	}{
		{"INT#150", DINT, false},
		{"DINT#150", INT, false},
		{"UINT#150", INT, false},
		{"REAL#150", INT, false},

		{"INT#32768", INT, false},
		{"USINT#16#100", USINT, false},
		{"UINT#-1", UINT, false},

		{
			"ULINT#16#1_0000_0000_0000_0000",
			ULINT,
			false,
		},

		{"16#FF", REAL, false},
		{"REAL#1e999", REAL, true},
		{"REAL#1e-999", REAL, true},
	}

	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			_, err := ResolveNumericLiteral(
				test.text,
				test.real,
				test.target,
			)

			if err == nil {
				t.Error("invalid literal resolved")
			}
		})
	}
}
