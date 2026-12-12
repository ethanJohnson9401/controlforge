package runtime

import _ "embed"

//go:embed arithmetic.hpp
var arithmeticSource string

// ArithmeticSource returns the embedded C++ runtime.
func ArithmeticSource() string {
	return arithmeticSource
}
