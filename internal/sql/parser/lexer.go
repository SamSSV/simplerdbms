package parser

import "strings"

type Lexer struct {
	input []rune
	pos   int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: []rune(input)}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.pos >= len(l.input) {
		return Token{Type: TokenEOF}
	}

	ch := l.input[l.pos]

	switch ch {
	case '(':
		l.pos++
		return Token{Type: TokenLParen, Literal: "("}
	case ')':
		l.pos++
		return Token{Type: TokenRParen, Literal: ")"}
	case ',':
		l.pos++
		return Token{Type: TokenComma, Literal: ","}
	case ';':
		l.pos++
		return Token{Type: TokenSemicolon, Literal: ";"}
	default:
		if isLetter(ch) {
			lit := l.readIdentifier()
			upper := strings.ToUpper(lit)

			switch upper {
			case "CREATE":
				return Token{Type: TokenCreate, Literal: lit}
			case "TABLE":
				return Token{Type: TokenTable, Literal: lit}
			case "INT":
				return Token{Type: TokenInt, Literal: lit}
			case "TEXT":
				return Token{Type: TokenText, Literal: lit}
			case "BOOL":
				return Token{Type: TokenBool, Literal: lit}
			case "NOT":
				return Token{Type: TokenNot, Literal: lit}
			case "NULL":
				return Token{Type: TokenNull, Literal: lit}
			default:
				return Token{Type: TokenIdentifier, Literal: lit}
			}
		}

		l.pos++
		return Token{Type: TokenIllegal, Literal: string(ch)}
	}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) {
		switch l.input[l.pos] {
		case ' ', '\n', '\r', '\t':
			l.pos++
		default:
			return
		}
	}
}

func (l *Lexer) readIdentifier() string {
	start := l.pos
	for l.pos < len(l.input) && (isLetter(l.input[l.pos]) || isDigit(l.input[l.pos])) {
		l.pos++
	}
	return string(l.input[start:l.pos])
}

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		r == '_'
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}
