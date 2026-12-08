package lexer

import (
	"slices"
	"testing"
)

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

func TestNew(t *testing.T) {
	expected := Lexer{
		source:   []rune("Motor := TRUE;"),
		position: 0,
		line:     1,
		column:   1,
	}

	l := New(`Motor := TRUE;`)

	if !slices.Equal(l.source, expected.source) {
		t.Errorf("source: expected %q, got %q", string(expected.source), string(l.source))
	}

	if l.position != expected.position {
		t.Errorf("position: expected %d, got %d", expected.position, l.position)
	}

	if l.line != expected.line {
		t.Errorf("line: expected %d, got %d", expected.line, l.line)
	}

	if l.column != expected.column {
		t.Errorf("column: expected %d, got %d", expected.column, l.column)
	}

}

func TestCurrent(t *testing.T) {
	l := New("ABC")

	tests := []struct {
		position int
		expected rune
	}{
		{0, 'A'},
		{1, 'B'},
		{2, 'C'},
		{3, eofRune},
		{4, eofRune},
	}

	for _, test := range tests {
		l.position = test.position
		if result := l.current(); result != test.expected {
			t.Errorf(`current(%d): expected %q, got %q`, test.position, test.expected, result)
		}
	}

	emptySource := New("")

	if result := emptySource.current(); result != eofRune {
		t.Errorf(`current(%d): expected %q, got %q`, emptySource.position, eofRune, result)
	}
}

func TestPeek(t *testing.T) {
	l := New("ABC")

	tests := []struct {
		position int
		expected rune
	}{
		{0, 'B'},
		{1, 'C'},
		{2, eofRune},
		{3, eofRune},
	}

	for _, test := range tests {
		l.position = test.position

		if result := l.peek(); result != test.expected {
			t.Errorf(`peek(%d): expected %q, got %q`, test.position, test.expected, result)
		}

		if l.position != test.position {
			t.Errorf("peek() modified position: expected %d, got %d", test.position, l.position)
		}
	}

	emptySource := New("")

	if result := emptySource.peek(); result != eofRune {
		t.Errorf(`peek(%d): expected %q, got %q`, emptySource.position, eofRune, result)
	}
}

func TestAdvance(t *testing.T) {
	l := New("A\nB")

	tests := []struct {
		position int
		line     int
		column   int
		expected rune
	}{
		{0, 1, 1, 'A'},
		{1, 1, 2, '\n'},
		{2, 2, 1, 'B'},
		{3, 2, 2, eofRune},
		{3, 2, 2, eofRune},
	}

	for _, test := range tests {
		if l.position != test.position {
			t.Errorf(`position: expected %d, got %d`, test.position, l.position)
		}

		if l.line != test.line {
			t.Errorf(`line: expected %d, got %d`, test.line, l.line)
		}

		if l.column != test.column {
			t.Errorf(`column: expected %d, got %d`, test.column, l.column)
		}

		if l.current() != test.expected {
			t.Errorf(`current: expected %q, got %q`, test.expected, l.current())
		}

		l.advance()
	}
}

func TestSkipWhitespace(t *testing.T) {
	tests := []struct {
		source   string
		position int
		line     int
		column   int
		expected rune
	}{
		{"Motor", 0, 1, 1, 'M'},
		{"  Motor", 2, 1, 3, 'M'},
		{"\tMotor", 1, 1, 2, 'M'},
		{"\nMotor", 1, 2, 1, 'M'},
		{" \n Motor", 3, 2, 2, 'M'},
		{"\r\nMotor", 2, 2, 1, 'M'},
		{"   ", 3, 1, 4, eofRune},
		{"", 0, 1, 1, eofRune},
	}

	for _, test := range tests {
		l := New(test.source)

		l.skipWhitespace()

		if l.position != test.position {
			t.Errorf(`source %q: position: expected %d, got %d`, test.source, test.position, l.position)
		}

		if l.line != test.line {
			t.Errorf(`source %q: line: expected %d, got %d`, test.source, test.line, l.line)
		}

		if l.column != test.column {
			t.Errorf(`source %q: column: expected %d, got %d`, test.source, test.column, l.column)
		}

		if l.current() != test.expected {
			t.Errorf(`source %q: current: expected %q, got %q`, test.source, test.expected, l.current())
		}
	}
}

func TestReadIdentifier(t *testing.T) {
	tests := []struct {
		source   string
		expected string
		position int
		line     int
		column   int
		current  rune
	}{
		{"Motor", "Motor", 5, 1, 6, eofRune},
		{"Motor_1;", "Motor_1", 7, 1, 8, ';'},
		{"TRUE ", "TRUE", 4, 1, 5, ' '},
		{"END_PROGRAM", "END_PROGRAM", 11, 1, 12, eofRune},
		{"_Button:", "_Button", 7, 1, 8, ':'},
		{"LimitSwitch := ", "LimitSwitch", 11, 1, 12, ' '},
		{"pRoGrAm", "pRoGrAm", 7, 1, 8, eofRune},
		{"A1B2)", "A1B2", 4, 1, 5, ')'},
		{"Motor\n", "Motor", 5, 1, 6, '\n'},
	}

	for _, test := range tests {
		l := New(test.source)

		id := l.readIdentifier()

		if id != test.expected {
			t.Errorf(`source %q: expected %q, got %q`, test.source, test.expected, id)
		}

		if l.position != test.position {
			t.Errorf(`source %q: expected %d, got %d`, test.source, test.position, l.position)
		}

		if l.line != test.line {
			t.Errorf(`source %q: expected %d, got %d`, test.source, test.line, l.line)
		}

		if l.column != test.column {
			t.Errorf(`source %q: expected %d, got %d`, test.source, test.column, l.column)
		}

		if l.current() != test.current {
			t.Errorf(`source %q: expected %q, got %q`, test.source, test.current, l.current())
		}
	}
}

func TestReadSymbol(t *testing.T) {
	tests := []struct {
		source   string
		expected Token
		position int
		current  rune
	}{
		{":=", Token{TokenAssign, ":=", 1, 1}, 2, eofRune},
		{":=;", Token{TokenAssign, ":=", 1, 1}, 2, ';'},
		{":BOOL", Token{TokenColon, ":", 1, 1}, 1, 'B'},
		{":", Token{TokenColon, ":", 1, 1}, 1, eofRune},
		{";", Token{TokenSemicolon, ";", 1, 1}, 1, eofRune},
		{"(", Token{TokenLeftParen, "(", 1, 1}, 1, eofRune},
		{")", Token{TokenRightParen, ")", 1, 1}, 1, eofRune},
		{"@", Token{TokenIllegal, "@", 1, 1}, 1, eofRune},
		{"=", Token{TokenIllegal, "=", 1, 1}, 1, eofRune},
		{"é", Token{TokenIllegal, "é", 1, 1}, 1, eofRune},
		{"", Token{TokenEOF, "", 1, 1}, 0, eofRune},
	}

	for _, test := range tests {
		// Initialize the lexer.
		l := New(test.source)
		// Extract the symbol.
		token := l.readSymbol()
		// Compare the returned token.
		if token != test.expected {
			t.Errorf(`source %q: expected %q, got %q`, test.source, test.expected, token)
		}
		// Verify the resulting position.
		if l.position != test.position {
			t.Errorf(`source %q: expected %d, got %d`, test.source, test.position, l.position)
		}
		// Verify the current rune.
		if l.current() != test.current {
			t.Errorf(`source %q: expected %q, got %q`, test.source, test.current, l.current())
		}
	}
}

func TestNextToken(t *testing.T) {
	tests := []struct {
		source   string
		expected []Token
	}{
		{
			`Motor := TRUE;`,
			[]Token{
				{TokenIdentifier, "Motor", 1, 1},
				{TokenAssign, ":=", 1, 7},
				{TokenTrue, "TRUE", 1, 10},
				{TokenSemicolon, ";", 1, 14},
				{TokenEOF, "", 1, 15},
			},
		},
		{
			`Button: BOOL;`,
			[]Token{
				{TokenIdentifier, "Button", 1, 1},
				{TokenColon, ":", 1, 7},
				{TokenBool, "BOOL", 1, 9},
				{TokenSemicolon, ";", 1, 13},
				{TokenEOF, "", 1, 14},
			},
		},
		{
			"PROGRAM Demo\nEND_PROGRAM",
			[]Token{
				{TokenProgram, "PROGRAM", 1, 1},
				{TokenIdentifier, "Demo", 1, 9},
				{TokenEndProgram, "END_PROGRAM", 2, 1},
				{TokenEOF, "", 2, 12},
			},
		},
		{
			`(A and NOT B)`,
			[]Token{
				{TokenLeftParen, "(", 1, 1},
				{TokenIdentifier, "A", 1, 2},
				{TokenAnd, "and", 1, 4},
				{TokenNot, "NOT", 1, 8},
				{TokenIdentifier, "B", 1, 12},
				{TokenRightParen, ")", 1, 13},
				{TokenEOF, "", 1, 14},
			},
		},
		{
			"@A",
			[]Token{
				{TokenIllegal, "@", 1, 1},
				{TokenIdentifier, "A", 1, 2},
				{TokenEOF, "", 1, 3},
			},
		},
		{
			"",
			[]Token{
				{TokenEOF, "", 1, 1},
			},
		},
		{
			" \n\t",
			[]Token{
				{TokenEOF, "", 2, 2},
			},
		},
	}

	for _, test := range tests {
		// Initialize a new lexer here.
		l := New(test.source)

		for i, expected := range test.expected {
			// Retrieve the next token.
			token := l.NextToken()
			// Compare actual and expected tokens.
			if token != expected {
				t.Errorf("source %q: token %d: expected %v, got %v", test.source, i, expected, token)
			}
		}
	}
}
