package sql

import (
	"fmt"

	"simplerdbms/internal/sql/ast"
	"simplerdbms/internal/sql/bind"
	"simplerdbms/internal/storage"
	"simplerdbms/internal/storage/table"
	"simplerdbms/internal/storage/table/heap"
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
	case ast.InsertStmt:
		rid, err := executeInsert(dataDir, dbName, s)
		if err != nil {
			return err
		}

		fmt.Printf("inserted: page_id=%d slot_id=%d\n", rid.PageID, rid.SlotID)
		return nil

	default:
		return fmt.Errorf("unsupported statement type %T", stmt)
	}
}

func executeInsert(dataDir, dbName string, stmt ast.InsertStmt) (heap.RID, error) {
	tbl, err := table.Open(dataDir, dbName, stmt.Table)
	if err != nil {
		return heap.RID{}, fmt.Errorf("open table: %w", err)
	}
	defer tbl.Close()

	cols := tbl.Descriptor().Schema.Columns

	if len(stmt.Values) != len(cols) {
		return heap.RID{}, fmt.Errorf(
			"column/value count mismatch: got %d values, want %d",
			len(stmt.Values),
			len(cols),
		)
	}

	row := make(map[string]any, len(cols))

	for i, col := range cols {
		v, err := coerceLiteral(stmt.Values[i], col.Type)
		if err != nil {
			return heap.RID{}, fmt.Errorf("column %q: %w", col.Name, err)
		}

		row[col.Name] = v
	}

	return tbl.InsertRow(row)
}

func coerceLiteral(l ast.Literal, typ storage.ColumnType) (any, error) {
	switch typ {
	case storage.INT:
		if l.Kind != ast.LiteralInt {
			return nil, fmt.Errorf("expected INT, got %s", l.Kind)
		}
		return l.Value.(int64), nil

	case storage.TEXT:
		if l.Kind != ast.LiteralText {
			return nil, fmt.Errorf("expected TEXT, got %s", l.Kind)
		}
		return l.Value.(string), nil

	case storage.BOOL:
		if l.Kind != ast.LiteralBool {
			return nil, fmt.Errorf("expected BOOL, got %s", l.Kind)
		}
		return l.Value.(bool), nil

	default:
		return nil, fmt.Errorf("unsupported column type %q", typ)
	}
}
