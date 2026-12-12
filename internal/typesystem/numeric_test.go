package typesystem

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"testing"
)

func TestNumericIntegerBoundaries(t *testing.T) {
	for _, definition := range List() {
		if !definition.IsInteger() {
			continue
		}

		t.Run(definition.Name, func(t *testing.T) {
			one := big.NewInt(1)

			bits := definition.Bits

			if definition.IsSignedInteger() {
				bits--
			}

			limit := new(big.Int).Lsh(
				big.NewInt(1),
				uint(bits),
			)

			maximum := new(big.Int).Sub(
				limit,
				one,
			)

			minimum := big.NewInt(0)

			if definition.IsSignedInteger() {
				minimum.Neg(limit)
			}

			below := new(big.Int).Sub(
				minimum,
				one,
			)

			above := new(big.Int).Add(
				maximum,
				one,
			)

			tests := []struct {
				value string
				valid bool
			}{
				{minimum.String(), true},
				{maximum.String(), true},
				{below.String(), false},
				{above.String(), false},
				{"0", true},
				{"+1", true},
			}

			for _, test := range tests {
				resolved, err :=
					ResolveNumericLiteral(
						test.value,
						false,
						definition.Name,
					)

				if (err == nil) != test.valid {
					t.Errorf(
						"value %s: expected valid=%v, error=%v",
						test.value,
						test.valid,
						err,
					)

					continue
				}

				if test.valid &&
					resolved.CPP == "" {

					t.Error("missing C++ literal")
				}
			}
		})
	}
}

func TestNumericCanonicalIntegers(t *testing.T) {
	tests := []struct {
		text      string
		target    string
		canonical string
		cpp       string
	}{
		{
			"00123", INT, "123",
			"static_cast<int16_t>(123LL)",
		},
		{
			"+150", INT, "150",
			"static_cast<int16_t>(150LL)",
		},
		{
			"-150", INT, "-150",
			"static_cast<int16_t>(-150LL)",
		},
		{
			"-9223372036854775808",
			LINT,
			"-9223372036854775808",
			"static_cast<int64_t>((-9223372036854775807LL - 1LL))",
		},
		{
			"18446744073709551615",
			ULINT,
			"18446744073709551615",
			"static_cast<uint64_t>(18446744073709551615ULL)",
		},
	}

	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			result, err :=
				ResolveNumericLiteral(
					test.text,
					false,
					test.target,
				)

			if err != nil {
				t.Fatal(err)
			}

			if result.Canonical != test.canonical {
				t.Errorf(
					"unexpected canonical value %q",
					result.Canonical,
				)
			}

			if result.CPP != test.cpp {
				t.Errorf(
					"unexpected C++ value %q",
					result.CPP,
				)
			}
		})
	}
}

func TestNumericRealValues(t *testing.T) {
	tests := []struct {
		text string
		real bool
		want float32
	}{
		{"23.75", true, 23.75},
		{"-23.75", true, -23.75},
		{"1e3", true, 1000},
		{"1.5E-3", true, 0.0015},
		{"150", false, 150},
		{"0.0", true, 0},
		{"3.4028235e38", true, math.MaxFloat32},
		{"1.40129846e-45", true, math.SmallestNonzeroFloat32},
	}

	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			result, err :=
				ResolveNumericLiteral(
					test.text,
					test.real,
					REAL,
				)

			if err != nil {
				t.Fatal(err)
			}

			value, err := strconv.ParseFloat(
				result.Canonical,
				32,
			)

			if err != nil {
				t.Fatal(err)
			}

			if float32(value) != test.want {
				t.Errorf(
					"expected %v, got %v",
					test.want,
					value,
				)
			}

			if !strings.HasSuffix(result.CPP, "f") {
				t.Error("missing float suffix")
			}
		})
	}
}

func TestNumericNegativeZero(t *testing.T) {
	result, err := ResolveNumericLiteral(
		"-0.0",
		true,
		REAL,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.CPP != "-0.0f" {
		t.Errorf(
			"negative zero lost: %s",
			result.CPP,
		)
	}
}

func TestNumericInvalidValues(t *testing.T) {
	tests := []struct {
		text   string
		real   bool
		target string
	}{
		{"1", false, BOOL},
		{"1", false, "UNKNOWN"},
		{"1.0", true, INT},
		{"1e3", true, DINT},
		{"-1", false, UINT},
		{"-0", false, UINT},
		{"256", false, USINT},
		{"32768", false, INT},
		{"-32769", false, INT},
		{"9223372036854775808", false, LINT},
		{"18446744073709551616", false, ULINT},

		{"1e999", true, REAL},
		{"1e-999", true, REAL},
		{"-1e-999", true, REAL},

		{"NaN", true, REAL},
		{"Inf", true, REAL},
		{"0xFF", false, INT},
		{"100__000", false, DINT},
		{"", false, INT},
		{"--1", false, INT},
		{"1.2", false, REAL},
		{"123", true, REAL},
		{"1.", true, REAL},
		{".5", true, REAL},
	}

	for _, test := range tests {
		t.Run(test.target+"_"+test.text, func(t *testing.T) {
			result, err :=
				ResolveNumericLiteral(
					test.text,
					test.real,
					test.target,
				)

			if err == nil {
				t.Fatal("invalid literal accepted")
			}

			if result.CPP != "" {
				t.Error("invalid literal produced C++")
			}
		})
	}
}

func TestNumericRealWholeNumber(t *testing.T) {
	result, err := ResolveNumericLiteral(
		"150",
		false,
		REAL,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.CPP != "150.0f" {
		t.Errorf(
			"unexpected C++ literal %q",
			result.CPP,
		)
	}
}
