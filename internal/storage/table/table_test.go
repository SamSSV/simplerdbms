// internal/storage/table/table_test.go
package table

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"simplerdbms/internal/catalog"
	"simplerdbms/internal/storage"
	"simplerdbms/internal/storage/meta"
	"simplerdbms/internal/storage/table/heap"
)

func TestCreateTableCreatesCatalogEntryAndHeapFile(t *testing.T) {
	dataDir, dbName := setupTestDB(t)

	req := CreateRequest{
		Name: "users",
		Columns: []storage.ColumnSchema{
			{Name: "id", Type: storage.INT},
			{Name: "name", Type: storage.TEXT},
			{Name: "active", Type: storage.BOOL},
		},
	}

	d, err := CreateTable(dataDir, dbName, req)
	if err != nil {
		t.Fatalf("CreateTable() error = %v", err)
	}

	if d.Schema.ID != "tbl_users" {
		t.Fatalf("schema ID = %q, want %q", d.Schema.ID, "tbl_users")
	}

	if d.Schema.Name != "users" {
		t.Fatalf("schema name = %q, want users", d.Schema.Name)
	}

	if d.Schema.StorageTrack != DefaultStorageTrack {
		t.Fatalf("storage track = %q, want %q", d.Schema.StorageTrack, DefaultStorageTrack)
	}

	if len(d.Schema.Columns) != 3 {
		t.Fatalf("columns count = %d, want 3", len(d.Schema.Columns))
	}

	for i, col := range d.Schema.Columns {
		if col.Ordinal != i {
			t.Fatalf("column %q ordinal = %d, want %d", col.Name, col.Ordinal, i)
		}
	}

	if d.BasePath != filepath.Join(meta.DBDirPath(dataDir, dbName), "tables", "users") {
		t.Fatalf("BasePath = %q", d.BasePath)
	}

	if d.HeapFilePath != filepath.Join(meta.DBDirPath(dataDir, dbName), "tables", "users", heapFileName) {
		t.Fatalf("HeapFilePath = %q", d.HeapFilePath)
	}

	if err := requireRegularFile(d.HeapFilePath); err != nil {
		t.Fatalf("heap file was not created: %v", err)
	}

	hf, err := heap.Open(d.HeapFilePath)
	if err != nil {
		t.Fatalf("heap.Open() error = %v", err)
	}
	defer hf.Close()

	if hf.PageCount() != 0 {
		t.Fatalf("heap PageCount() = %d, want 0", hf.PageCount())
	}
}

func TestCreateTableRejectsDuplicateTable(t *testing.T) {
	dataDir, dbName := setupTestDB(t)

	req := CreateRequest{
		Name: "users",
		Columns: []storage.ColumnSchema{
			{Name: "id", Type: storage.INT},
		},
	}

	if _, err := CreateTable(dataDir, dbName, req); err != nil {
		t.Fatalf("first CreateTable() error = %v", err)
	}

	_, err := CreateTable(dataDir, dbName, req)
	if !errors.Is(err, ErrTableAlreadyExists) {
		t.Fatalf("second CreateTable() error = %v, want %v", err, ErrTableAlreadyExists)
	}
}

func TestOpenTableReturnsDescriptor(t *testing.T) {
	dataDir, dbName := setupTestDB(t)

	req := CreateRequest{
		Name: "users",
		Columns: []storage.ColumnSchema{
			{Name: "id", Type: storage.INT},
		},
	}

	created, err := CreateTable(dataDir, dbName, req)
	if err != nil {
		t.Fatalf("CreateTable() error = %v", err)
	}

	opened, err := OpenTable(dataDir, dbName, "users")
	if err != nil {
		t.Fatalf("OpenTable() error = %v", err)
	}

	if opened.Schema.Name != created.Schema.Name {
		t.Fatalf("opened table name = %q, want %q", opened.Schema.Name, created.Schema.Name)
	}

	if opened.HeapFilePath != created.HeapFilePath {
		t.Fatalf("opened heap path = %q, want %q", opened.HeapFilePath, created.HeapFilePath)
	}
}

func TestOpenTableMissingTable(t *testing.T) {
	dataDir, dbName := setupTestDB(t)

	_, err := OpenTable(dataDir, dbName, "missing")
	if !errors.Is(err, ErrTableNotFound) {
		t.Fatalf("OpenTable() error = %v, want %v", err, ErrTableNotFound)
	}
}

func TestOpenTableMissingHeapFile(t *testing.T) {
	dataDir, dbName := setupTestDB(t)

	d, err := CreateTable(dataDir, dbName, CreateRequest{
		Name: "users",
		Columns: []storage.ColumnSchema{
			{Name: "id", Type: storage.INT},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable() error = %v", err)
	}

	if err := os.Remove(d.HeapFilePath); err != nil {
		t.Fatalf("Remove(heap) error = %v", err)
	}

	_, err = OpenTable(dataDir, dbName, "users")
	if err == nil {
		t.Fatal("OpenTable() error = nil, want error")
	}
}

func TestListTables(t *testing.T) {
	dataDir, dbName := setupTestDB(t)

	_, err := CreateTable(dataDir, dbName, CreateRequest{
		Name: "users",
		Columns: []storage.ColumnSchema{
			{Name: "id", Type: storage.INT},
			{Name: "name", Type: storage.TEXT},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable(users) error = %v", err)
	}

	_, err = CreateTable(dataDir, dbName, CreateRequest{
		Name: "orders",
		Columns: []storage.ColumnSchema{
			{Name: "id", Type: storage.INT},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable(orders) error = %v", err)
	}

	tables, err := ListTables(dataDir, dbName)
	if err != nil {
		t.Fatalf("ListTables() error = %v", err)
	}

	if len(tables) != 2 {
		t.Fatalf("len(tables) = %d, want 2", len(tables))
	}

	byName := make(map[string]Info, len(tables))
	for _, tbl := range tables {
		byName[tbl.Name] = tbl
	}

	users, ok := byName["users"]
	if !ok {
		t.Fatal("users table not found")
	}

	if users.ID != "tbl_users" {
		t.Fatalf("users ID = %q, want tbl_users", users.ID)
	}

	if users.ColumnsCount != 2 {
		t.Fatalf("users ColumnsCount = %d, want 2", users.ColumnsCount)
	}

	orders, ok := byName["orders"]
	if !ok {
		t.Fatal("orders table not found")
	}

	if orders.ColumnsCount != 1 {
		t.Fatalf("orders ColumnsCount = %d, want 1", orders.ColumnsCount)
	}
}

func TestDescribeTable(t *testing.T) {
	dataDir, dbName := setupTestDB(t)

	_, err := CreateTable(dataDir, dbName, CreateRequest{
		Name: "users",
		Columns: []storage.ColumnSchema{
			{Name: "id", Type: storage.INT},
			{Name: "name", Type: storage.TEXT},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable() error = %v", err)
	}

	schema, err := DescribeTable(dataDir, dbName, "users")
	if err != nil {
		t.Fatalf("DescribeTable() error = %v", err)
	}

	if schema.Name != "users" {
		t.Fatalf("schema.Name = %q, want users", schema.Name)
	}

	if len(schema.Columns) != 2 {
		t.Fatalf("len(schema.Columns) = %d, want 2", len(schema.Columns))
	}

	if schema.PhysicalStorage.HeapFile != filepath.Join("tables", "users", heapFileName) {
		t.Fatalf("heap file = %q", schema.PhysicalStorage.HeapFile)
	}
}

func TestDescribeTableMissing(t *testing.T) {
	dataDir, dbName := setupTestDB(t)

	_, err := DescribeTable(dataDir, dbName, "missing")
	if !errors.Is(err, ErrTableNotFound) {
		t.Fatalf("DescribeTable() error = %v, want %v", err, ErrTableNotFound)
	}
}

func TestCreateTableValidation(t *testing.T) {
	tests := []struct {
		name string
		req  CreateRequest
	}{
		{
			name: "invalid table name",
			req: CreateRequest{
				Name: "123bad",
				Columns: []storage.ColumnSchema{
					{Name: "id", Type: storage.INT},
				},
			},
		},
		{
			name: "no columns",
			req: CreateRequest{
				Name:    "users",
				Columns: nil,
			},
		},
		{
			name: "unsupported storage track",
			req: CreateRequest{
				Name:         "users",
				StorageTrack: "column-based",
				Columns: []storage.ColumnSchema{
					{Name: "id", Type: storage.INT},
				},
			},
		},
		{
			name: "invalid column name",
			req: CreateRequest{
				Name: "users",
				Columns: []storage.ColumnSchema{
					{Name: "bad-name", Type: storage.INT},
				},
			},
		},
		{
			name: "duplicate column",
			req: CreateRequest{
				Name: "users",
				Columns: []storage.ColumnSchema{
					{Name: "id", Type: storage.INT},
					{Name: "id", Type: storage.TEXT},
				},
			},
		},
		{
			name: "unsupported column type",
			req: CreateRequest{
				Name: "users",
				Columns: []storage.ColumnSchema{
					{Name: "id", Type: "FLOAT"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dataDir, dbName := setupTestDB(t)

			_, err := CreateTable(dataDir, dbName, tt.req)
			if !errors.Is(err, ErrInvalidSchema) {
				t.Fatalf("CreateTable() error = %v, want %v", err, ErrInvalidSchema)
			}
		})
	}
}

func TestNormalizeCreateRequest(t *testing.T) {
	req := normalizeCreateRequest(CreateRequest{
		Name: "users",
		Columns: []storage.ColumnSchema{
			{Name: "id", Type: storage.INT},
			{Name: "name", Type: storage.TEXT},
		},
	})

	if req.StorageTrack != DefaultStorageTrack {
		t.Fatalf("StorageTrack = %q, want %q", req.StorageTrack, DefaultStorageTrack)
	}

	for i, col := range req.Columns {
		if col.Ordinal != i {
			t.Fatalf("column %q ordinal = %d, want %d", col.Name, col.Ordinal, i)
		}
	}
}

func TestRequireRegularFileRejectsDirectory(t *testing.T) {
	dir := t.TempDir()

	err := requireRegularFile(dir)
	if err == nil {
		t.Fatal("requireRegularFile() error = nil, want error")
	}
}

func setupTestDB(t *testing.T) (string, string) {
	t.Helper()

	dataDir := t.TempDir()
	dbName := "testdb"

	dbRoot := meta.DBDirPath(dataDir, dbName)
	if err := os.MkdirAll(dbRoot, 0o755); err != nil {
		t.Fatalf("MkdirAll(dbRoot) error = %v", err)
	}

	c := catalog.Catalog{
		FormatVersion: 1,
		Tables:        []storage.TableSchema{},
	}

	if err := catalog.Save(catalog.FilePath(dataDir, dbName), c); err != nil {
		t.Fatalf("catalog.Save() error = %v", err)
	}

	return dataDir, dbName
}
