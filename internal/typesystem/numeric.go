package typesystem

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var integerLiteralPattern = regexp.MustCompile(
	`^[+-]?[0-9]+$`,
)

var realLiteralPattern = regexp.MustCompile(
	`^[+-]?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?$`,
)

// ResolvedNumericLiteral contains a validated numeric
// constant and its portable C++ representation.
type ResolvedNumericLiteral struct {
	DataType  string
	Canonical string
	CPP       string
}

// ResolveNumericLiteral validates a decimal literal
// against its contextual destination type.
//
// The realLiteral argument identifies whether the
// original AST represents a real-valued literal.
func resolveDecimalNumericLiteral(
	text string,
	realLiteral bool,
	target string,
) (ResolvedNumericLiteral, error) {
	definition, exists := Lookup(target)

	if !exists {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"unsupported destination type %q",
			target,
		)
	}

	if !definition.IsNumeric() {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"cannot assign numeric literal to %s",
			definition.Name,
		)
	}

	pattern := integerLiteralPattern

	if realLiteral {
		pattern = realLiteralPattern
	}

	if !pattern.MatchString(text) {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"invalid numeric literal %q",
			text,
		)
	}

	if realLiteral &&
		!strings.ContainsAny(text, ".eE") {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"invalid real literal %q",
			text,
		)
	}

	if definition.IsInteger() && realLiteral {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"cannot assign real literal %q to %s",
			text,
			definition.Name,
		)
	}

	switch {
	case definition.IsSignedInteger():
		return resolveSignedLiteral(
			text,
			definition,
		)

	case definition.IsUnsignedInteger():
		return resolveUnsignedLiteral(
			text,
			definition,
		)

	case definition.IsReal():
		return resolveRealLiteral(
			text,
			definition,
		)

	default:
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"unsupported numeric type %s",
			definition.Name,
		)
	}
}

func resolveSignedLiteral(
	text string,
	definition Definition,
) (ResolvedNumericLiteral, error) {
	value, err := strconv.ParseInt(
		text,
		10,
		definition.Bits,
	)

	if err != nil {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"integer literal %q is outside the range of %s",
			text,
			definition.Name,
		)
	}

	canonical := strconv.FormatInt(value, 10)

	cppValue := canonical + "LL"

	// C++ cannot represent the positive magnitude
	// of the minimum signed 64-bit integer as a
	// signed long long literal.
	if value == math.MinInt64 {
		cppValue = "(-9223372036854775807LL - 1LL)"
	}

	return ResolvedNumericLiteral{
		DataType:  definition.Name,
		Canonical: canonical,

		CPP: fmt.Sprintf(
			"static_cast<%s>(%s)",
			definition.CPPType,
			cppValue,
		),
	}, nil
}

func resolveUnsignedLiteral(
	text string,
	definition Definition,
) (ResolvedNumericLiteral, error) {
	if strings.HasPrefix(text, "-") {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"negative literal %q cannot be assigned to %s",
			text,
			definition.Name,
		)
	}

	value, err := strconv.ParseUint(
		strings.TrimPrefix(text, "+"),
		10,
		definition.Bits,
	)

	if err != nil {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"integer literal %q is outside the range of %s",
			text,
			definition.Name,
		)
	}

	canonical := strconv.FormatUint(value, 10)

	return ResolvedNumericLiteral{
		DataType:  definition.Name,
		Canonical: canonical,

		CPP: fmt.Sprintf(
			"static_cast<%s>(%sULL)",
			definition.CPPType,
			canonical,
		),
	}, nil
}

func resolveRealLiteral(
	text string,
	definition Definition,
) (ResolvedNumericLiteral, error) {
	value, err := strconv.ParseFloat(
		text,
		definition.Bits,
	)

	if err != nil ||
		math.IsInf(value, 0) ||
		math.IsNaN(value) {

		return ResolvedNumericLiteral{}, fmt.Errorf(
			"real literal %q is outside the range of %s",
			text,
			definition.Name,
		)
	}

	// Reject nonzero values that underflow to zero.
	if value == 0 && hasNonzeroMantissa(text) {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"real literal %q underflows %s",
			text,
			definition.Name,
		)
	}

	canonical := strconv.FormatFloat(
		value,
		'g',
		-1,
		definition.Bits,
	)

	// Ensure the C++ output is a floating-point
	// literal even when its value is a whole number.
	if !strings.ContainsAny(canonical, ".eE") {
		canonical += ".0"
	}

	return ResolvedNumericLiteral{
		DataType:  definition.Name,
		Canonical: canonical,
		CPP:       canonical + "f",
	}, nil
}

func hasNonzeroMantissa(text string) bool {
	if index := strings.IndexAny(text, "eE"); index >= 0 {
		text = text[:index]
	}

	for _, character := range text {
		if character >= '1' && character <= '9' {
			return true
		}
	}

	return false
}

// ResolveNumericLiteral validates an optionally typed
// decimal or based numeric literal against its context.
func ResolveNumericLiteral(
	text string,
	realLiteral bool,
	target string,
) (ResolvedNumericLiteral, error) {
	spelling, err := ParseNumericSpelling(text)

	if err != nil {
		return ResolvedNumericLiteral{}, err
	}

	definition, exists := Lookup(target)

	if !exists {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"unsupported destination type %q",
			target,
		)
	}

	if spelling.ExplicitType != "" &&
		!CanAssign(
			definition.Name,
			spelling.ExplicitType,
		) {

		return ResolvedNumericLiteral{}, fmt.Errorf(
			"cannot assign typed literal %s to %s",
			spelling.ExplicitType,
			definition.Name,
		)
	}

	if spelling.Real != realLiteral {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"inconsistent numeric literal category for %q",
			text,
		)
	}

	if spelling.Base != 10 &&
		!definition.IsInteger() {

		return ResolvedNumericLiteral{}, fmt.Errorf(
			"based literal cannot be assigned to %s",
			definition.Name,
		)
	}

	return resolveDecimalNumericLiteral(
		spelling.Decimal,
		spelling.Real,
		definition.Name,
	)
}
