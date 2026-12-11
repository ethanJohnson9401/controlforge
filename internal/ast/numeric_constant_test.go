package ast

import "testing"

func TestNumericConstantExtraction(t *testing.T) {
	integer := &NumericLiteral{
		Text: "150",
		Kind: NumericInteger,
	}

	real := &NumericLiteral{
		Text: "23.75",
		Kind: NumericReal,
	}

	tests := []struct {
		expression Expression
		text       string
		kind       NumericLiteralKind
		valid      bool
	}{
		{
			integer,
			"150",
			NumericInteger,
			true,
		},
		{
			real,
			"23.75",
			NumericReal,
			true,
		},
		{
			&UnaryExpression{
				Operator: "-",
				Right:    integer,
			},
			"-150",
			NumericInteger,
			true,
		},
		{
			&UnaryExpression{
				Operator: "+",
				Right:    real,
			},
			"+23.75",
			NumericReal,
			true,
		},
		{
			&UnaryExpression{
				Operator: "NOT",
				Right:    integer,
			},
			"",
			"",
			false,
		},
		{
			&UnaryExpression{
				Operator: "-",
				Right: &Identifier{
					Value: "Speed",
				},
			},
			"",
			"",
			false,
		},
		{
			&BooleanLiteral{Value: true},
			"",
			"",
			false,
		},
		{
			nil,
			"",
			"",
			false,
		},
		{
			(*NumericLiteral)(nil),
			"",
			"",
			false,
		},
	}

	for index, test := range tests {
		text, kind, ok := NumericConstant(
			test.expression,
		)

		if text != test.text ||
			kind != test.kind ||
			ok != test.valid {

			t.Errorf(
				"case %d: got %q, %q, %v",
				index,
				text,
				kind,
				ok,
			)
		}
	}
}
