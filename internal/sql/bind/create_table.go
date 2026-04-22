package bind

import (
	"fmt"
	"strings"

	"simplerdbms/internal/sql/ast"
	"simplerdbms/internal/storage"
	"simplerdbms/internal/storage/table"
)

func BuildCreateRequest(stmt ast.CreateTableStmt) (table.CreateRequest, error) {
	cols := make([]storage.ColumnSchema, 0, len(stmt.Columns))

	for i, c := range stmt.Columns {
		ct, err := mapColumnType(c.Type)
		if err != nil {
			return table.CreateRequest{}, fmt.Errorf("column %q: %w", c.Name, err)
		}

		cols = append(cols, storage.ColumnSchema{
			Name:     c.Name,
			Type:     ct,
			Ordinal:  i,
			Nullable: c.Nullable,
		})
	}

	return table.CreateRequest{
		Name:         stmt.Name,
		StorageTrack: table.DefaultStorageTrack,
		Columns:      cols,
	}, nil
}

func mapColumnType(s string) (storage.ColumnType, error) {
	switch strings.ToUpper(s) {
	case "INT":
		return storage.INT, nil
	case "TEXT":
		return storage.TEXT, nil
	case "BOOL":
		return storage.BOOL, nil
	default:
		return "", fmt.Errorf("unsupported column type %q", s)
	}
}
