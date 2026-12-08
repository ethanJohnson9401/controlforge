package lexer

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
