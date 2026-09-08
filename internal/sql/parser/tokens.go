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
	TokenInsert TokenType = "INSERT"
	TokenInto   TokenType = "INTO"
	TokenTable  TokenType = "TABLE"
	TokenValues TokenType = "VALUES"

	TokenInt  TokenType = "INT"
	TokenText TokenType = "TEXT"
	TokenBool TokenType = "BOOL"
	TokenNot  TokenType = "NOT"
	TokenNull TokenType = "NULL"

	TokenNumber TokenType = "NUMBER"
	TokenString TokenType = "STRING"
	TokenTrue   TokenType = "TRUE"
	TokenFalse  TokenType = "FALSE"
)

type Token struct {
	Type    TokenType
	Literal string
}
