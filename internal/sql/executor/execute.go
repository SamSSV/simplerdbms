package sql

import (
	"fmt"

	"simplerdbms/internal/sql/ast"
	"simplerdbms/internal/sql/bind"
	"simplerdbms/internal/storage/table"
)

func ExecuteStatement(dataDir, dbName string, stmt ast.Statement) error {
	switch s := stmt.(type) {
	case ast.CreateTableStmt:
		req, err := bind.BuildCreateRequest(s)
		if err != nil {
			return fmt.Errorf("build create request: %w", err)
		}

		_, err = table.CreateTable(dataDir, dbName, req)
		if err != nil {
			return fmt.Errorf("create table: %w", err)
		}
		return nil

	default:
		return fmt.Errorf("unsupported statement type %T", stmt)
	}
}
