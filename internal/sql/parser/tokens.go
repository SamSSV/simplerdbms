package parser

type TokenType string

const (
	TokenIllegal    TokenType = "ILLEGAL"
	TokenEOF        TokenType = "EOF"
	TokenIdentifier TokenType = "IDENT"
	TokenLParen     TokenType = "("
	TokenRParen     TokenType = ")"
	TokenComma      TokenType = ","
	TokenSemicolon  TokenType = ";"

	TokenCreate TokenType = "CREATE"
	TokenTable  TokenType = "TABLE"
	TokenInt    TokenType = "INT"
	TokenText   TokenType = "TEXT"
	TokenBool   TokenType = "BOOL"
	TokenNot    TokenType = "NOT"
	TokenNull   TokenType = "NULL"
)

type Token struct {
	Type    TokenType
	Literal string
}
