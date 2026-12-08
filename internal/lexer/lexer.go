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
