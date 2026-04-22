package ast

type Statement interface {
	isStatement()
}

type CreateTableStmt struct {
	Name    string
	Columns []ColumnDef
}

func (CreateTableStmt) isStatement() {}

type ColumnDef struct {
	Name     string
	Type     string
	Nullable bool
}
