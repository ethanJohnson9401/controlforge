package lexer

import "testing"

func TestLookupIdentifier(t *testing.T) {
	// Define test cases.

	tests := []struct {
		input    string
		expected TokenType
	}{
		{"PROGRAM", TokenProgram},
		{"END_PROGRAM", TokenEndProgram},
		{"VAR", TokenVar},
		{"VAR_INPUT", TokenVarInput},
		{"VAR_OUTPUT", TokenVarOutput},
		{"END_VAR", TokenEndVar},
		{"BOOL", TokenBool},
		{"TRUE", TokenTrue},
		{"FALSE", TokenFalse},
		{"AND", TokenAnd},
		{"OR", TokenOr},
		{"NOT", TokenNot},
		{"XOR", TokenXor},
		{"program", TokenProgram},
		{"Program", TokenProgram},
		{"var_input", TokenVarInput},
		{"aNd", TokenAnd},
		{"TrUe", TokenTrue},
		{"false", TokenFalse},
		{"Motor", TokenIdentifier},
		{"Button", TokenIdentifier},
		{"LimitSwitch", TokenIdentifier},
		{"AND_GATE", TokenIdentifier},
		{"PROGRAM1", TokenIdentifier},
		{"TRUE_VALUE", TokenIdentifier},
		{"", TokenIdentifier},
	}

	// Iterate through test cases.

	for _, test := range tests {
		result := LookupIdentifier(test.input)

		if result != test.expected {
			t.Errorf("LookupIdentifier(%q): expected %q, got %q", test.input, test.expected, result)
		}
	}

}
