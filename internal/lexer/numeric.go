package lexer

// readNumericLiteral scans a decimal integer or
// floating-point literal.
//
// Supported forms:
//
//	123
//	12.34
//	1e3
//	1.25E-3
//
// Leading signs are separate tokens so that
// future arithmetic expressions remain unambiguous.
func (l *Lexer) readNumericLiteral() Token {
	start := l.position
	line := l.line
	column := l.column

	tokenType := TokenIntegerLiteral

	consumeDigits := func() bool {
		initial := l.position

		for isDigit(l.current()) {
			l.advance()
		}

		return l.position > initial
	}

	consumeDigits()

	// Optional decimal fraction.
	if l.current() == '.' {
		tokenType = TokenRealLiteral

		l.advance()

		if !consumeDigits() {
			tokenType = TokenIllegal
		}
	}

	// Optional scientific notation.
	if l.current() == 'e' || l.current() == 'E' {
		if tokenType != TokenIllegal {
			tokenType = TokenRealLiteral
		}

		l.advance()

		if l.current() == '+' ||
			l.current() == '-' {
			l.advance()
		}

		if !consumeDigits() {
			tokenType = TokenIllegal
		}
	}

	// Reject malformed literals such as:
	//
	// 123ABC
	// 1.2.3
	// 100_000
	// 16#FF
	//
	// Digit separators and alternate bases
	// will be implemented separately.
	if isIdentifierStart(l.current()) ||
		l.current() == '.' ||
		l.current() == '#' {

		tokenType = TokenIllegal

		for isIdentifierPart(l.current()) ||
			l.current() == '.' ||
			l.current() == '#' {

			l.advance()
		}
	}

	return Token{
		Type:    tokenType,
		Literal: string(l.source[start:l.position]),
		Line:    line,
		Column:  column,
	}
}
