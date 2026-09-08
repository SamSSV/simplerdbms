package table

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"simplerdbms/internal/storage"
	"simplerdbms/internal/storage/table/heap"
)

func TestTable_InsertRowAndGetRow(t *testing.T) {
	tbl := newTestTable(t)

	in := map[string]any{
		"id":     int64(42),
		"active": true,
		"name":   "alice",
	}

	rid, err := tbl.InsertRow(in)
	if err != nil {
		t.Fatalf("InsertRow() error = %v", err)
	}

	got, err := tbl.GetRow(rid)
	if err != nil {
		t.Fatalf("GetRow() error = %v", err)
	}

	if !reflect.DeepEqual(got, in) {
		t.Fatalf("GetRow() = %#v, want %#v", got, in)
	}
}

func TestTable_InsertRow_MissingColumn(t *testing.T) {
	tbl := newTestTable(t)

	_, err := tbl.InsertRow(map[string]any{
		"id":     int64(1),
		"active": true,
		// missing "name"
	})

	if !errors.Is(err, ErrInvalidRow) {
		t.Fatalf("InsertRow() error = %v, want ErrInvalidRow", err)
	}
}

func TestTable_InsertRow_WrongType(t *testing.T) {
	tbl := newTestTable(t)

	_, err := tbl.InsertRow(map[string]any{
		"id":     "not-int64",
		"active": true,
		"name":   "alice",
	})

	if !errors.Is(err, ErrInvalidRow) {
		t.Fatalf("InsertRow() error = %v, want ErrInvalidRow", err)
	}
}

func TestTable_GetRow_InvalidRID(t *testing.T) {
	tbl := newTestTable(t)

	_, err := tbl.GetRow(heap.RID{
		PageID: 999,
		SlotID: 0,
	})

	if err == nil {
		t.Fatal("GetRow() error = nil, want error")
	}
}

func TestTable_InsertRow_TableNotOpen(t *testing.T) {
	var tbl *Table

	_, err := tbl.InsertRow(map[string]any{})
	if !errors.Is(err, ErrTableNotOpen) {
		t.Fatalf("InsertRow() error = %v, want ErrTableNotOpen", err)
	}
}

func TestTable_GetRow_TableNotOpen(t *testing.T) {
	var tbl *Table

	_, err := tbl.GetRow(heap.RID{})
	if !errors.Is(err, ErrTableNotOpen) {
		t.Fatalf("GetRow() error = %v, want ErrTableNotOpen", err)
	}
}

func TestTable_ScanRows(t *testing.T) {
	tbl := newTestTable(t)

	rows := []map[string]any{
		{"id": int64(1), "active": true, "name": "alice"},
		{"id": int64(2), "active": false, "name": "bob"},
		{"id": int64(3), "active": true, "name": "carol"},
	}

	for _, row := range rows {
		if _, err := tbl.InsertRow(row); err != nil {
			t.Fatalf("InsertRow() error = %v", err)
		}
	}

	got, err := tbl.ScanRows()
	if err != nil {
		t.Fatalf("ScanRows() error = %v", err)
	}

	if !reflect.DeepEqual(got, rows) {
		t.Fatalf("ScanRows() = %#v, want %#v", got, rows)
	}
}

func TestTable_ScanRows_Empty(t *testing.T) {
	tbl := newTestTable(t)

	got, err := tbl.ScanRows()
	if err != nil {
		t.Fatalf("ScanRows() error = %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("len(ScanRows()) = %d, want 0", len(got))
	}
}

func TestTable_ScanRows_TableNotOpen(t *testing.T) {
	var tbl *Table

	_, err := tbl.ScanRows()
	if !errors.Is(err, ErrTableNotOpen) {
		t.Fatalf("ScanRows() error = %v, want ErrTableNotOpen", err)
	}
}

func newTestTable(t *testing.T) *Table {
	t.Helper()

	hf, err := heap.Open(filepath.Join(t.TempDir(), "test.heap"))
	if err != nil {
		t.Fatalf("heap.Open() error = %v", err)
	}
	t.Cleanup(func() {
		_ = hf.Close()
	})

	return &Table{
		heap: hf,
		desc: Descriptor{
			Schema: storage.TableSchema{
				Columns: []storage.ColumnSchema{
					{Name: "id", Type: storage.INT, Ordinal: 0, Nullable: false},
					{Name: "active", Type: storage.BOOL, Ordinal: 1, Nullable: false},
					{Name: "name", Type: storage.TEXT, Ordinal: 2, Nullable: false},
				},
			},
		},
	}
}
