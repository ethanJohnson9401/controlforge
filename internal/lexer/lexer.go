package lexer

const eofRune rune = -1

type Lexer struct {
	source   []rune
	position int
	line     int
	column   int
}

func New(source string) *Lexer {
	return &Lexer{
		source:   []rune(source),
		position: 0,
		line:     1,
		column:   1,
	}
}

func (l *Lexer) current() rune {
	if l.position >= len(l.source) {
		return eofRune
	}
	return l.source[l.position]
}

func (l *Lexer) peek() rune {
	if (l.position + 1) >= len(l.source) {
		return eofRune
	}
	return l.source[l.position+1]
}

func (l *Lexer) advance() {
	if l.position >= len(l.source) {
		return
	}

	if l.current() == '\n' {
		l.line++
		l.column = 1
	} else {
		l.column++
	}

	l.position++
}

func (l *Lexer) skipWhitespace() {
	for isWhitespace(l.current()) {
		l.advance()
	}
}

func (l *Lexer) readIdentifier() string {
	start := l.position

	for isIdentifierPart(l.current()) {
		l.advance()
	}

	return string(l.source[start:l.position])
}

func (l *Lexer) readSymbol() Token {
	startLine := l.line
	startColumn := l.column

	literal := string(l.current())
	tokenType := TokenIllegal

	switch l.current() {
	case ':':
		if l.peek() == '=' {
			tokenType = TokenAssign
			literal = ":="
		} else {
			tokenType = TokenColon
		}

	case ';':
		tokenType = TokenSemicolon

	case '(':
		tokenType = TokenLeftParen

	case ')':
		tokenType = TokenRightParen

	case eofRune:
		tokenType = TokenEOF
		literal = ""
	}

	if tokenType == TokenAssign {
		l.advance()
		l.advance()
	} else if tokenType != TokenEOF {
		l.advance()
	}

	return Token{
		Type:    tokenType,
		Literal: literal,
		Line:    startLine,
		Column:  startColumn,
	}

}

func (l *Lexer) NextToken() Token {
	// Skip whitespace.
	l.skipWhitespace()
	// Check whether the current rune starts an identifier.
	if isIdentifierStart(l.current()) {
		// If so, capture its starting location,
		// extract its literal, classify it and return a token.
		startLine := l.line
		startColumn := l.column

		literal := l.readIdentifier()

		tokenType := LookupIdentifier(literal)

		return Token{
			Type:    tokenType,
			Literal: literal,
			Line:    startLine,
			Column:  startColumn,
		}
	}
	// Otherwise, delegate to readSymbol().

	return l.readSymbol()
}

func isLetter(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

func isWhitespace(ch rune) bool {
	return (ch == ' ') || (ch == '\t') || (ch == '\n') || (ch == '\r')
}

func isIdentifierStart(ch rune) bool {
	return isLetter(ch) || ch == '_'
}

func isIdentifierPart(ch rune) bool {
	return isIdentifierStart(ch) || isDigit(ch)
}
