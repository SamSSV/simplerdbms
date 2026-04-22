package table

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"simplerdbms/internal/catalog"
	"simplerdbms/internal/storage"
	"simplerdbms/internal/storage/meta"
)

var (
	ErrTableAlreadyExists = errors.New("table already exists")
	ErrTableNotFound      = errors.New("table not found")
	ErrInvalidSchema      = errors.New("invalid table schema")
)

var identRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

const (
	DefaultStorageTrack = "row-based"
	heapFileName        = "heap.dat"
	fsmFileName         = "fsm.dat"
)

type Descriptor struct {
	Schema       storage.TableSchema
	BasePath     string
	HeapFilePath string
	FSMFilePath  string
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
	fsmRel := filepath.Join(baseRel, fsmFileName)

	schema := storage.TableSchema{
		ID:           makeTableID(req.Name),
		Name:         req.Name,
		StorageTrack: req.StorageTrack,
		Columns:      normalizeColumns(req.Columns),
		PhysicalStorage: storage.PhysicalInfo{
			BasePath:     baseRel,
			HeapFile:     heapRel,
			FreeSpaceMap: fsmRel,
		},
	}

	dbRoot := meta.DBDirPath(dataDir, dbName)
	baseAbs := filepath.Join(dbRoot, baseRel)
	heapAbs := filepath.Join(dbRoot, heapRel)
	fsmAbs := filepath.Join(dbRoot, fsmRel)

	if err := createPhysicalObjects(baseAbs, heapAbs, fsmAbs); err != nil {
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
		if d.FSMFilePath != "" {
			if err := requireRegularFile(d.FSMFilePath); err != nil {
				return Descriptor{}, fmt.Errorf("fsm file: %w", err)
			}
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
		FSMFilePath:  filepath.Join(dbRoot, schema.PhysicalStorage.FreeSpaceMap),
	}
}

func createPhysicalObjects(basePath, heapFile, fsmFile string) error {
	if err := os.MkdirAll(basePath, 0o755); err != nil {
		return err
	}

	for _, p := range []string{heapFile, fsmFile} {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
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
	if req.StorageTrack == "" {
		req.StorageTrack = DefaultStorageTrack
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

// func normalizeCreateRequest(req CreateRequest) CreateRequest {
// 	out := make([]storage.ColumnSchema, len(cols))
// 	for i, c := range cols {
// 		c.Ordinal = i
// 		out[i] = c
// 	}
// 	return out
// }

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
