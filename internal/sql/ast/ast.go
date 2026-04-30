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
