package table

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"simplerdbms/internal/catalog"
	"simplerdbms/internal/storage"
	"simplerdbms/internal/storage/meta"
	"simplerdbms/internal/storage/table/heap"
)

var identRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,255}$`)

const (
	DefaultStorageTrack = "row-based"
	heapFileName        = "heap.dat"
	// fsmFileName         = "fsm.dat"
)

type Descriptor struct {
	Schema       storage.TableSchema
	BasePath     string
	HeapFilePath string
}

type Info struct {
	ID           string
	Name         string
	StorageTrack string
	ColumnsCount int
}

type CreateRequest struct {
	Name         string
	StorageTrack string
	Columns      []storage.ColumnSchema
}

func CreateTable(dataDir, dbName string, req CreateRequest) (Descriptor, error) {
	req = normalizeCreateRequest(req)

	if err := validateCreateRequest(req); err != nil {
		return Descriptor{}, err
	}

	catalogFile := catalog.FilePath(dataDir, dbName)
	c, err := catalog.Fetch(catalogFile)
	if err != nil {
		return Descriptor{}, fmt.Errorf("load catalog: %w", err)
	}

	for _, t := range c.Tables {
		if t.Name == req.Name {
			return Descriptor{}, ErrTableAlreadyExists
		}
	}

	baseRel := filepath.Join("tables", req.Name)
	heapRel := filepath.Join(baseRel, heapFileName)

	schema := storage.TableSchema{
		ID:           makeTableID(req.Name),
		Name:         req.Name,
		StorageTrack: req.StorageTrack,
		Columns:      req.Columns,
		PhysicalStorage: storage.PhysicalInfo{
			BasePath: baseRel,
			HeapFile: heapRel,
		},
	}

	dbRoot := meta.DBDirPath(dataDir, dbName)
	baseAbs := filepath.Join(dbRoot, baseRel)
	heapAbs := filepath.Join(dbRoot, heapRel)

	if err := createPhysicalObject(baseAbs, heapAbs); err != nil {
		_ = os.RemoveAll(baseAbs)
		return Descriptor{}, fmt.Errorf("create table storage: %w", err)
	}

	c.Tables = append(c.Tables, schema)
	if err := catalog.Save(catalogFile, c); err != nil {
		_ = os.RemoveAll(baseAbs)
		return Descriptor{}, fmt.Errorf("save catalog: %w", err)
	}

	return newDescriptor(dbRoot, schema), nil
}

func OpenTable(dataDir, dbName, tableName string) (Descriptor, error) {
	catalogFile := catalog.FilePath(dataDir, dbName)
	c, err := catalog.Fetch(catalogFile)
	if err != nil {
		return Descriptor{}, fmt.Errorf("load catalog: %w", err)
	}

	dbRoot := meta.DBDirPath(dataDir, dbName)

	for _, t := range c.Tables {
		if t.Name != tableName {
			continue
		}

		d := newDescriptor(dbRoot, t)

		if err := requireRegularFile(d.HeapFilePath); err != nil {
			return Descriptor{}, fmt.Errorf("heap file: %w", err)
		}

		return d, nil
	}

	return Descriptor{}, ErrTableNotFound
}

func ListTables(dataDir, dbName string) ([]Info, error) {
	catalogFile := catalog.FilePath(dataDir, dbName)
	c, err := catalog.Fetch(catalogFile)
	if err != nil {
		return nil, fmt.Errorf("load catalog: %w", err)
	}

	out := make([]Info, 0, len(c.Tables))
	for _, t := range c.Tables {
		out = append(out, Info{
			ID:           t.ID,
			Name:         t.Name,
			StorageTrack: t.StorageTrack,
			ColumnsCount: len(t.Columns),
		})
	}
	return out, nil
}

func DescribeTable(dataDir, dbName, tableName string) (storage.TableSchema, error) {
	catalogFile := catalog.FilePath(dataDir, dbName)
	c, err := catalog.Fetch(catalogFile)
	if err != nil {
		return storage.TableSchema{}, fmt.Errorf("load catalog: %w", err)
	}

	for _, t := range c.Tables {
		if t.Name == tableName {
			return t, nil
		}
	}

	return storage.TableSchema{}, ErrTableNotFound
}

func newDescriptor(dbRoot string, schema storage.TableSchema) Descriptor {
	return Descriptor{
		Schema:       schema,
		BasePath:     filepath.Join(dbRoot, schema.PhysicalStorage.BasePath),
		HeapFilePath: filepath.Join(dbRoot, schema.PhysicalStorage.HeapFile),
	}
}

func createPhysicalObject(basePath, objectPath string) error {
	if err := os.MkdirAll(basePath, 0o755); err != nil {
		return err
	}

	hf, err := heap.Open(objectPath)
	if err != nil {
		return fmt.Errorf("create heap file: %w", err)
	}

	if err := hf.Close(); err != nil {
		return fmt.Errorf("close heap file: %w", err)
	}

	return nil
}

func requireRegularFile(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", path)
	}
	return nil
}

func validateCreateRequest(req CreateRequest) error {
	if !identRE.MatchString(req.Name) {
		return fmt.Errorf("%w: invalid table name %q", ErrInvalidSchema, req.Name)
	}
	if len(req.Columns) == 0 {
		return fmt.Errorf("%w: no columns", ErrInvalidSchema)
	}
	if req.StorageTrack != DefaultStorageTrack {
		return fmt.Errorf("%w: unsupported storage track %q", ErrInvalidSchema, req.StorageTrack)
	}

	seen := make(map[string]struct{}, len(req.Columns))
	for i, c := range req.Columns {
		if !identRE.MatchString(c.Name) {
			return fmt.Errorf("%w: invalid column name %q", ErrInvalidSchema, c.Name)
		}
		if _, ok := seen[c.Name]; ok {
			return fmt.Errorf("%w: duplicate column %q", ErrInvalidSchema, c.Name)
		}
		seen[c.Name] = struct{}{}

		switch c.Type {
		case storage.INT, storage.BOOL, storage.TEXT:
		default:
			return fmt.Errorf("%w: unsupported column type %q", ErrInvalidSchema, c.Type)
		}

		if c.Ordinal != 0 && c.Ordinal != i {
			return fmt.Errorf("%w: invalid ordinal for column %q", ErrInvalidSchema, c.Name)
		}
	}
	return nil
}

func normalizeCreateRequest(req CreateRequest) CreateRequest {
	if req.StorageTrack == "" {
		req.StorageTrack = DefaultStorageTrack
	}
	req.Columns = normalizeColumns(req.Columns)
	return req
}

func normalizeColumns(cols []storage.ColumnSchema) []storage.ColumnSchema {
	out := make([]storage.ColumnSchema, len(cols))
	for i, c := range cols {
		c.Ordinal = i
		out[i] = c
	}
	return out
}

func makeTableID(name string) string {
	return "tbl_" + name
}
