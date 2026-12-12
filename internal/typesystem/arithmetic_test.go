package typesystem

import "testing"

func TestArithmeticConstantEvaluation(t *testing.T) {
	tests := []struct {
		dataType string
		operator string
		left     string
		right    string
		want     string
	}{
		{INT, "+", "100", "50", "150"},
		{INT, "-", "100", "50", "50"},
		{INT, "*", "10", "5", "50"},
		{INT, "/", "100", "3", "33"},
		{INT, "MOD", "17", "5", "2"},

		{INT, "/", "-7", "3", "-2"},
		{INT, "/", "7", "-3", "-2"},
		{INT, "MOD", "-7", "3", "-1"},
		{INT, "MOD", "7", "-3", "1"},

		{UINT, "+", "65534", "1", "65535"},

		{
			ULINT,
			"+",
			"18446744073709551614",
			"1",
			"18446744073709551615",
		},

		{REAL, "+", "1.5", "2.5", "4.0"},
		{REAL, "-", "5.0", "2.5", "2.5"},
		{REAL, "*", "2.5", "4.0", "10.0"},
		{REAL, "/", "7.5", "2.5", "3.0"},
	}

	for _, test := range tests {
		t.Run(
			test.dataType+"_"+test.left+
				test.operator+test.right,
			func(t *testing.T) {
				real := test.dataType == REAL

				left, err := ResolveNumericLiteral(
					test.left,
					real,
					test.dataType,
				)

				if err != nil {
					t.Fatal(err)
				}

				right, err := ResolveNumericLiteral(
					test.right,
					real,
					test.dataType,
				)

				if err != nil {
					t.Fatal(err)
				}

				result, err := EvaluateArithmetic(
					test.operator,
					left,
					right,
				)

				if err != nil {
					t.Fatal(err)
				}

				if result.Canonical != test.want {
					t.Errorf(
						"expected %s, got %s",
						test.want,
						result.Canonical,
					)
				}
			},
		)
	}
}

func TestArithmeticConstantFailures(t *testing.T) {
	tests := []struct {
		dataType string
		operator string
		left     string
		right    string
	}{
		{SINT, "+", "127", "1"},
		{SINT, "-", "-128", "1"},

		{INT, "+", "32767", "1"},
		{INT, "*", "20000", "2"},
		{INT, "/", "-32768", "-1"},

		{UINT, "-", "0", "1"},
		{UINT, "+", "65535", "1"},

		{INT, "/", "10", "0"},
		{INT, "MOD", "10", "0"},

		{
			LINT,
			"/",
			"-9223372036854775808",
			"-1",
		},

		{
			ULINT,
			"+",
			"18446744073709551615",
			"1",
		},

		{REAL, "*", "3.0e38", "2.0"},
		{REAL, "/", "10.0", "0.0"},
		{REAL, "MOD", "10.0", "3.0"},
	}

	for _, test := range tests {
		t.Run(
			test.dataType+"_"+test.left+
				test.operator+test.right,
			func(t *testing.T) {
				real := test.dataType == REAL

				left, err := ResolveNumericLiteral(
					test.left,
					real,
					test.dataType,
				)

				if err != nil {
					t.Fatal(err)
				}

				right, err := ResolveNumericLiteral(
					test.right,
					real,
					test.dataType,
				)

				if err != nil {
					t.Fatal(err)
				}

				_, err = EvaluateArithmetic(
					test.operator,
					left,
					right,
				)

				if err == nil {
					t.Fatal(
						"invalid arithmetic accepted",
					)
				}
			},
		)
	}
}

func TestArithmeticMixedTypes(t *testing.T) {
	left, err := ResolveNumericLiteral(
		"100",
		false,
		INT,
	)

	if err != nil {
		t.Fatal(err)
	}

	right, err := ResolveNumericLiteral(
		"100",
		false,
		DINT,
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := EvaluateArithmetic(
		"+",
		left,
		right,
	); err == nil {
		t.Fatal("mixed arithmetic types accepted")
	}
}
