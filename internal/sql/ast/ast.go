package ast

type Statement interface {
	isStatement()
}

type CreateTableStmt struct {
	Name    string
	Columns []ColumnSchema
}

func (CreateTableStmt) isStatement() {}

type ColumnSchema struct {
	Name     string
	Type     string
	Nullable bool
}

type InsertStmt struct {
	Table  string
	Values []Literal
}

func (InsertStmt) isStatement() {}

type Literal struct {
	Kind  LiteralKind
	Value any
}

type LiteralKind string

const (
	LiteralInt  LiteralKind = "INT"
	LiteralText LiteralKind = "TEXT"
	LiteralBool LiteralKind = "BOOL"
)
