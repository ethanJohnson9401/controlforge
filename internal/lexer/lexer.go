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
	if l.position+1 >= len(l.source) {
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

// skipLineComment consumes a comment beginning
// with // until the next newline or EOF.
func (l *Lexer) skipLineComment() {
	l.advance()
	l.advance()

	for l.current() != '\n' &&
		l.current() != eofRune {
		l.advance()
	}
}

// skipBlockComment consumes an IEC-style block
// comment, including nested block comments.
//
// An unterminated comment produces an illegal
// token at the original opening delimiter.
func (l *Lexer) skipBlockComment() *Token {
	startLine := l.line
	startColumn := l.column

	l.advance()
	l.advance()

	depth := 1

	for depth > 0 {
		if l.current() == eofRune {
			return &Token{
				Type:    TokenIllegal,
				Literal: "unterminated block comment",
				Line:    startLine,
				Column:  startColumn,
			}
		}

		if l.current() == '(' &&
			l.peek() == '*' {
			depth++

			l.advance()
			l.advance()

			continue
		}

		if l.current() == '*' &&
			l.peek() == ')' {
			depth--

			l.advance()
			l.advance()

			continue
		}

		l.advance()
	}

	return nil
}

// skipTrivia consumes whitespace and comments
// before the next meaningful language token.
func (l *Lexer) skipTrivia() *Token {
	for {
		l.skipWhitespace()

		switch {
		case l.current() == '/' &&
			l.peek() == '/':

			l.skipLineComment()

		case l.current() == '(' &&
			l.peek() == '*':

			if token := l.skipBlockComment(); token != nil {
				return token
			}

		default:
			return nil
		}
	}
}

func (l *Lexer) readIdentifier() string {
	start := l.position

	for isIdentifierPart(l.current()) {
		l.advance()
	}

	return string(
		l.source[start:l.position],
	)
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

	case '+':
		tokenType = TokenPlus

	case '-':
		tokenType = TokenMinus

	case '*':
		tokenType = TokenMultiply

	case '/':
		tokenType = TokenDivide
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
	if token := l.skipTrivia(); token != nil {
		return *token
	}

	if isIdentifierStart(l.current()) {
		start := l.position

		startLine := l.line
		startColumn := l.column

		literal := l.readIdentifier()

		if l.current() == '#' {
			return l.readTypedNumericLiteral(
				start,
				startLine,
				startColumn,
			)
		}

		return Token{
			Type:    LookupIdentifier(literal),
			Literal: literal,
			Line:    startLine,
			Column:  startColumn,
		}
	}

	if isDigit(l.current()) {
		return l.readNumericLiteral()
	}

	return l.readSymbol()
}

func isLetter(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z')
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

func isWhitespace(ch rune) bool {
	return ch == ' ' ||
		ch == '\t' ||
		ch == '\n' ||
		ch == '\r'
}

func isIdentifierStart(ch rune) bool {
	return isLetter(ch) || ch == '_'
}

func isIdentifierPart(ch rune) bool {
	return isIdentifierStart(ch) ||
		isDigit(ch)
}
