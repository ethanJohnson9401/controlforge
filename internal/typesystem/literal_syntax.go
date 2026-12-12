package typesystem

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

type NumericSpelling struct {
	ExplicitType string
	Decimal      string
	Real         bool
	Base         int
}

var decimalDigitsPattern = regexp.MustCompile(
	`^[0-9]+(_[0-9]+)*$`,
)

var extendedDecimalPattern = regexp.MustCompile(
	`^[+-]?[0-9]+(_[0-9]+)*(\.[0-9]+(_[0-9]+)*)?([eE][+-]?[0-9]+(_[0-9]+)*)?$`,
)

var basedDigitPatterns = map[int]*regexp.Regexp{
	2: regexp.MustCompile(
		`^[01]+(_[01]+)*$`,
	),

	8: regexp.MustCompile(
		`^[0-7]+(_[0-7]+)*$`,
	),

	16: regexp.MustCompile(
		`^[0-9a-fA-F]+(_[0-9a-fA-F]+)*$`,
	),
}

// ParseNumericSpelling validates the syntax of a numeric
// literal and normalizes its magnitude to decimal.
//
// Range validation is performed separately by
// ResolveNumericLiteral.
func ParseNumericSpelling(
	text string,
) (NumericSpelling, error) {
	result := NumericSpelling{
		Base: 10,
	}

	remaining := text

	// Extract an optional explicit type prefix.
	if index := strings.IndexByte(remaining, '#'); index >= 0 {
		prefix := remaining[:index]

		if definition, exists := Lookup(prefix); exists {
			if !definition.IsNumeric() {
				return NumericSpelling{}, fmt.Errorf(
					"type %s is not a numeric literal type",
					definition.Name,
				)
			}

			result.ExplicitType = definition.Name

			remaining = remaining[index+1:]
		}
	}

	sign := ""

	if strings.HasPrefix(remaining, "+") ||
		strings.HasPrefix(remaining, "-") {

		sign = remaining[:1]

		remaining = remaining[1:]
	}

	if remaining == "" {
		return NumericSpelling{}, fmt.Errorf(
			"missing numeric literal value",
		)
	}

	// Handle binary, octal and hexadecimal literals.
	if index := strings.IndexByte(remaining, '#'); index >= 0 {
		baseText := remaining[:index]

		digits := remaining[index+1:]

		switch baseText {
		case "2":
			result.Base = 2

		case "8":
			result.Base = 8

		case "16":
			result.Base = 16

		default:
			return NumericSpelling{}, fmt.Errorf(
				"unsupported number base %q",
				baseText,
			)
		}

		pattern := basedDigitPatterns[result.Base]

		if !pattern.MatchString(digits) {
			return NumericSpelling{}, fmt.Errorf(
				"invalid base-%d digits %q",
				result.Base,
				digits,
			)
		}

		if result.ExplicitType == REAL {
			return NumericSpelling{}, fmt.Errorf(
				"based literals require an integer type",
			)
		}

		digits = strings.ReplaceAll(
			digits,
			"_",
			"",
		)

		value, exists := new(big.Int).SetString(
			digits,
			result.Base,
		)

		if !exists {
			return NumericSpelling{}, fmt.Errorf(
				"invalid based numeric literal",
			)
		}

		result.Decimal = sign + value.String()

		return result, nil
	}

	// Handle ordinary decimal integers and real values.
	if !extendedDecimalPattern.MatchString(
		sign + remaining,
	) {
		return NumericSpelling{}, fmt.Errorf(
			"invalid numeric literal %q",
			text,
		)
	}

	result.Real = strings.ContainsAny(
		remaining,
		".eE",
	)

	if !result.Real &&
		!decimalDigitsPattern.MatchString(remaining) {

		return NumericSpelling{}, fmt.Errorf(
			"invalid decimal digits %q",
			remaining,
		)
	}

	result.Decimal = sign + strings.ReplaceAll(
		remaining,
		"_",
		"",
	)

	if result.ExplicitType != "" {
		definition, _ := Lookup(
			result.ExplicitType,
		)

		if definition.IsInteger() && result.Real {
			return NumericSpelling{}, fmt.Errorf(
				"real literal cannot have integer type %s",
				definition.Name,
			)
		}
	}

	return result, nil
}
