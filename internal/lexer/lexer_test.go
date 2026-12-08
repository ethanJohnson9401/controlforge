package lexer

import "testing"

func TestCharacterClassification(t *testing.T) {
	tests := []struct {
		input           rune
		letter          bool
		digit           bool
		whitespace      bool
		identifierStart bool
		identifierPart  bool
	}{
		{'A', true, false, false, true, true},
		{'Z', true, false, false, true, true},
		{'a', true, false, false, true, true},
		{'z', true, false, false, true, true},
		{'0', false, true, false, false, true},
		{'5', false, true, false, false, true},
		{'9', false, true, false, false, true},
		{'_', false, false, false, true, true},
		{' ', false, false, true, false, false},
		{'\t', false, false, true, false, false},
		{'\n', false, false, true, false, false},
		{'\r', false, false, true, false, false},
		{';', false, false, false, false, false},
		{'@', false, false, false, false, false},
		{'é', false, false, false, false, false},
		{'中', false, false, false, false, false},
		{'\x00', false, false, false, false, false},
	}

	for _, test := range tests {
		if result := isLetter(test.input); result != test.letter {
			t.Errorf(`isLetter(%q): expected %t, got %t`, test.input, test.letter, result)
		}
		if result := isDigit(test.input); result != test.digit {
			t.Errorf(`isDigit(%q): expected %t, got %t`, test.input, test.digit, result)
		}
		if result := isWhitespace(test.input); result != test.whitespace {
			t.Errorf(`isWhitespace(%q): expected %t, got %t`, test.input, test.whitespace, result)
		}
		if result := isIdentifierStart(test.input); result != test.identifierStart {
			t.Errorf(`isIdentifierStart(%q): expected %t, got %t`, test.input, test.identifierStart, result)
		}
		if result := isIdentifierPart(test.input); result != test.identifierPart {
			t.Errorf(`isIdentifierPart(%q): expected %t, got %t`, test.input, test.identifierPart, result)
		}
	}
}
