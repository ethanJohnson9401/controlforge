package typesystem

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
)

func IsArithmeticOperator(operator string) bool {
	switch operator {
	case "+", "-", "*", "/", "MOD":
		return true

	default:
		return false
	}
}

// EvaluateArithmetic evaluates two previously resolved
// constants of the same numeric type.
//
// Every intermediate result is checked against the
// original type's representable range.
func EvaluateArithmetic(
	operator string,
	left ResolvedNumericLiteral,
	right ResolvedNumericLiteral,
) (ResolvedNumericLiteral, error) {
	if !IsArithmeticOperator(operator) {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"unsupported arithmetic operator %q",
			operator,
		)
	}

	if !CanAssign(left.DataType, right.DataType) {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"arithmetic operands must have matching types",
		)
	}

	definition, exists := Lookup(left.DataType)

	if !exists || !definition.IsNumeric() {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"arithmetic requires numeric operands",
		)
	}

	if definition.IsInteger() {
		return evaluateIntegerArithmetic(
			operator,
			left,
			right,
			definition,
		)
	}

	return evaluateRealArithmetic(
		operator,
		left,
		right,
		definition,
	)
}

func evaluateIntegerArithmetic(
	operator string,
	left ResolvedNumericLiteral,
	right ResolvedNumericLiteral,
	definition Definition,
) (ResolvedNumericLiteral, error) {
	a, ok := new(big.Int).SetString(
		left.Canonical,
		10,
	)

	if !ok {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"invalid left integer operand",
		)
	}

	b, ok := new(big.Int).SetString(
		right.Canonical,
		10,
	)

	if !ok {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"invalid right integer operand",
		)
	}

	result := new(big.Int)

	switch operator {
	case "+":
		result.Add(a, b)

	case "-":
		result.Sub(a, b)

	case "*":
		result.Mul(a, b)

	case "/":
		if b.Sign() == 0 {
			return ResolvedNumericLiteral{}, fmt.Errorf(
				"division by zero",
			)
		}

		result.Quo(a, b)

	case "MOD":
		if b.Sign() == 0 {
			return ResolvedNumericLiteral{}, fmt.Errorf(
				"remainder by zero",
			)
		}

		result.Rem(a, b)

	default:
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"unsupported integer operator %q",
			operator,
		)
	}

	resolved, err := ResolveNumericLiteral(
		result.String(),
		false,
		definition.Name,
	)

	if err != nil {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"arithmetic overflow for %s: %w",
			definition.Name,
			err,
		)
	}

	return resolved, nil
}

func evaluateRealArithmetic(
	operator string,
	left ResolvedNumericLiteral,
	right ResolvedNumericLiteral,
	definition Definition,
) (ResolvedNumericLiteral, error) {
	if operator == "MOD" {
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"MOD requires integer operands",
		)
	}

	leftValue, err := strconv.ParseFloat(
		left.Canonical,
		32,
	)

	if err != nil {
		return ResolvedNumericLiteral{}, err
	}

	rightValue, err := strconv.ParseFloat(
		right.Canonical,
		32,
	)

	if err != nil {
		return ResolvedNumericLiteral{}, err
	}

	a := float32(leftValue)
	b := float32(rightValue)

	var result float32

	switch operator {
	case "+":
		result = a + b

	case "-":
		result = a - b

	case "*":
		result = a * b

	case "/":
		if b == 0 {
			return ResolvedNumericLiteral{}, fmt.Errorf(
				"division by zero",
			)
		}

		result = a / b

	default:
		return ResolvedNumericLiteral{}, fmt.Errorf(
			"unsupported REAL operator %q",
			operator,
		)
	}

	if math.IsInf(float64(result), 0) ||
		math.IsNaN(float64(result)) {

		return ResolvedNumericLiteral{}, fmt.Errorf(
			"non-finite REAL arithmetic result",
		)
	}

	canonical := strconv.FormatFloat(
		float64(result),
		'e',
		-1,
		32,
	)

	return ResolveNumericLiteral(
		canonical,
		true,
		definition.Name,
	)
}
