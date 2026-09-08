package parser

import (
	"fmt"
	"simplerdbms/internal/sql/ast"
)

type Parser struct {
	lexer *Lexer
	cur   Token
	peek  Token
}

func NewParser(input string) *Parser {
	l := NewLexer(input)
	p := &Parser{lexer: l}
	p.cur = l.NextToken()
	p.peek = l.NextToken()
	return p
}

func (p *Parser) nextToken() {
	p.cur = p.peek
	p.peek = p.lexer.NextToken()
}

func (p *Parser) ParseStatement() (ast.Statement, error) {
	switch p.cur.Type {
	case TokenCreate:
		return p.parseCreateTable()
	case TokenInsert:
		return p.parseInsert()
	default:
		return nil, fmt.Errorf("unsupported statement starting with %q", p.cur.Literal)
	}
}

func (p *Parser) parseCreateTable() (ast.Statement, error) {
	if err := p.expectCurrent(TokenCreate); err != nil {
		return nil, err
	}
	p.nextToken()

	if err := p.expectCurrent(TokenTable); err != nil {
		return nil, err
	}
	p.nextToken()

	if err := p.expectCurrent(TokenIdentifier); err != nil {
		return nil, fmt.Errorf("expected table name: %w", err)
	}
	tableName := p.cur.Literal
	p.nextToken()

	if err := p.expectCurrent(TokenLParen); err != nil {
		return nil, err
	}
	p.nextToken()

	cols, err := p.parseColumns()
	if err != nil {
		return nil, err
	}

	if err := p.expectCurrent(TokenRParen); err != nil {
		return nil, err
	}
	p.nextToken()

	if p.cur.Type == TokenSemicolon {
		p.nextToken()
	}

	if p.cur.Type != TokenEOF {
		return nil, fmt.Errorf("unexpected token after statement: %q", p.cur.Literal)
	}

	return ast.CreateTableStmt{
		Name:    tableName,
		Columns: cols,
	}, nil
}

func (p *Parser) parseColumns() ([]ast.ColumnSchema, error) {
	var cols []ast.ColumnSchema

	for {
		col, err := p.parseColumnSchema()
		if err != nil {
			return nil, err
		}
		cols = append(cols, col)

		if p.cur.Type == TokenComma {
			p.nextToken()
			continue
		}

		if p.cur.Type == TokenRParen {
			break
		}

		return nil, fmt.Errorf("expected ',' or ')', got %q", p.cur.Literal)
	}

	return cols, nil
}

func (p *Parser) parseColumnSchema() (ast.ColumnSchema, error) {
	if err := p.expectCurrent(TokenIdentifier); err != nil {
		return ast.ColumnSchema{}, fmt.Errorf("expected column name: %w", err)
	}
	name := p.cur.Literal
	p.nextToken()

	colType, err := p.parseColumnType()
	if err != nil {
		return ast.ColumnSchema{}, err
	}

	nullable, err := p.parseNullability()
	if err != nil {
		return ast.ColumnSchema{}, err
	}

	return ast.ColumnSchema{
		Name:     name,
		Type:     colType,
		Nullable: nullable,
	}, nil
}

func (p *Parser) parseColumnType() (string, error) {
	switch p.cur.Type {
	case TokenInt:
		p.nextToken()
		return "INT", nil
	case TokenText:
		p.nextToken()
		return "TEXT", nil
	case TokenBool:
		p.nextToken()
		return "BOOL", nil
	default:
		return "", fmt.Errorf("expected column type one of [%s, %s,%s], got %q", TokenInt, TokenText, TokenBool, p.cur.Literal)
	}
}

func (p *Parser) parseNullability() (bool, error) {
	switch p.cur.Type {
	case TokenNull:
		p.nextToken()
		return true, nil
	case TokenNot:
		p.nextToken()
		if err := p.expectCurrent(TokenNull); err != nil {
			return false, fmt.Errorf("expected NULL after NOT: %w", err)
		}
		p.nextToken()
		return false, nil
	default:
		return false, fmt.Errorf("expected NULL or NOT NULL, got %q", p.cur.Literal)
	}
}

func (p *Parser) expectCurrent(tt TokenType) error {
	if p.cur.Type != tt {
		return fmt.Errorf("expected %s, got %s", tt, p.cur.Type)
	}
	return nil
}

func (p *Parser) parseInsert() (ast.Statement, error) {
	if err := p.expectCurrent(TokenInsert); err != nil {
		return nil, err
	}
	p.nextToken()

	if err := p.expectCurrent(TokenInto); err != nil {
		return nil, err
	}
	p.nextToken()

	if err := p.expectCurrent(TokenIdentifier); err != nil {
		return nil, fmt.Errorf("expected table name: %w", err)
	}
	tableName := p.cur.Literal
	p.nextToken()

	if err := p.expectCurrent(TokenValues); err != nil {
		return nil, err
	}
	p.nextToken()

	if err := p.expectCurrent(TokenLParen); err != nil {
		return nil, err
	}
	p.nextToken()

	values, err := p.parseValues()
	if err != nil {
		return nil, err
	}

	if err := p.expectCurrent(TokenRParen); err != nil {
		return nil, err
	}
	p.nextToken()

	if p.cur.Type == TokenSemicolon {
		p.nextToken()
	}

	if p.cur.Type != TokenEOF {
		return nil, fmt.Errorf("unexpected token after statement: %q", p.cur.Literal)
	}

	return ast.InsertStmt{
		Table:  tableName,
		Values: values,
	}, nil
}

func (p *Parser) parseValues() ([]ast.Literal, error) {
	var values []ast.Literal

	for {
		v, err := p.parseLiteral()
		if err != nil {
			return nil, err
		}

		values = append(values, v)

		if p.cur.Type == TokenComma {
			p.nextToken()
			continue
		}

		if p.cur.Type == TokenRParen {
			break
		}

		return nil, fmt.Errorf("expected ',' or ')', got %q", p.cur.Literal)
	}

	return values, nil
}

func (p *Parser) parseLiteral() (ast.Literal, error) {
	switch p.cur.Type {
	case TokenNumber:
		var n int64
		for _, r := range p.cur.Literal {
			n = n*10 + int64(r-'0')
		}
		p.nextToken()
		return ast.Literal{Kind: ast.LiteralInt, Value: n}, nil

	case TokenString:
		v := p.cur.Literal
		p.nextToken()
		return ast.Literal{Kind: ast.LiteralText, Value: v}, nil

	case TokenTrue:
		p.nextToken()
		return ast.Literal{Kind: ast.LiteralBool, Value: true}, nil

	case TokenFalse:
		p.nextToken()
		return ast.Literal{Kind: ast.LiteralBool, Value: false}, nil

	default:
		return ast.Literal{}, fmt.Errorf("expected literal, got %q", p.cur.Literal)
	}
}
