package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"simplerdbms/internal/storage"
	"simplerdbms/internal/storage/meta"
)

const (
	CurrentCatalogVersion  = 1
	defaultCatalogFileName = "catalog.json"
)

var ErrInvalidCatalog = errors.New("invalid catalog")

type Catalog struct {
	Tables        []storage.TableSchema `json:"tables"`
	FormatVersion int                   `json:"format_version"`
}

func FilePath(dataDir, dbName string) string {
	return filepath.Join(meta.DBDirPath(dataDir, dbName), defaultCatalogFileName)
}

func New() Catalog {
	return Catalog{
		FormatVersion: CurrentCatalogVersion,
		Tables:        []storage.TableSchema{},
	}
}

func InitIfAbsent(dataDir, dbName string) error {
	filePath := FilePath(dataDir, dbName)
	c := New()
	return SaveIfAbsent(filePath, c)
}

func SaveIfAbsent(filePath string, c Catalog) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal catalog: %w", err)
	}
	b = append(b, '\n')

	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return nil
		}
		return fmt.Errorf("create catalog file: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(b); err != nil {
		return fmt.Errorf("write catalog file: %w", err)
	}

	if err := f.Sync(); err != nil {
		return fmt.Errorf("sync catalog file: %w", err)
	}

	return nil
}

func Save(filePath string, c Catalog) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal catalog: %w", err)
	}
	b = append(b, '\n')

	if err := os.WriteFile(filePath, b, 0o644); err != nil {
		return fmt.Errorf("write catalog file: %w", err)
	}

	return nil
}

func Fetch(filePath string) (Catalog, error) {
	b, err := os.ReadFile(filePath)
	if err != nil {
		return Catalog{}, err
	}

	var c Catalog
	if err := json.Unmarshal(b, &c); err != nil {
		return Catalog{}, fmt.Errorf("decode catalog: %w", err)
	}

	if c.FormatVersion <= 0 {
		return Catalog{}, ErrInvalidCatalog
	}

	for _, t := range c.Tables {
		if t.ID == "" || t.Name == "" {
			return Catalog{}, ErrInvalidCatalog
		}

		for i, col := range t.Columns {
			if col.Name == "" {
				return Catalog{}, ErrInvalidCatalog
			}
			if col.Ordinal != i {
				return Catalog{}, ErrInvalidCatalog
			}
		}
	}

	return c, nil
}
