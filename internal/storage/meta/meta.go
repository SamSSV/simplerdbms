package meta

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	defaultDBName   = "simpledb"
	DefaultMetaName = "simplerdbms-meta.json"

	EngineID             = "simplerdbms"
	FormatID             = "simplerdbms.row-based"
	CurrentFormatVersion = 1
)

var (
	ErrAlreadyInitialized = errors.New("database already initialized")
	ErrInvalidMetadata    = errors.New("invalid database metadata")
)

type Metadata struct {
	CreatedAt     time.Time `json:"created_at"`
	Engine        string    `json:"engine"`
	Format        string    `json:"format"`
	Name          string    `json:"name"`
	FormatVersion int       `json:"format_version"`
}

func DBDirPath(dataDir, dbName string) string {
	return filepath.Join(dataDir, dbName)
}

func MetaFilePath(dataDir, dbName string) string {
	return filepath.Join(DBDirPath(dataDir, dbName), DefaultMetaName)
}

func New(dbName string) Metadata {
	if dbName == "" {
		dbName = defaultDBName
	}

	return Metadata{
		Engine:        EngineID,
		Format:        FormatID,
		FormatVersion: CurrentFormatVersion,
		Name:          dbName,
		CreatedAt:     time.Now().UTC(),
	}
}

func Init(dataDir, dbName string) error {
	if dataDir == "" {
		return errors.New("empty database dir path")
	}
	if dbName == "" {
		return errors.New("empty database name")
	}

	dbDir := DBDirPath(dataDir, dbName)
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		return fmt.Errorf("create db dir: %w", err)
	}

	m := New(dbName)
	metaFile := MetaFilePath(dataDir, dbName)

	if err := SaveIfAbsent(metaFile, m); err != nil {
		return err
	}
	return nil
}

func SaveIfAbsent(filePath string, m Metadata) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}
	b = append(b, '\n')

	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return ErrAlreadyInitialized
		}
		return fmt.Errorf("create metadata file: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(b); err != nil {
		return fmt.Errorf("write metadata file: %w", err)
	}

	if err := f.Sync(); err != nil {
		return fmt.Errorf("sync metadata file: %w", err)
	}

	return nil
}

func Fetch(filePath string) (Metadata, error) {
	b, err := os.ReadFile(filePath)
	if err != nil {
		return Metadata{}, err
	}

	var m Metadata
	if err := json.Unmarshal(b, &m); err != nil {
		return Metadata{}, fmt.Errorf("decode metadata: %w", err)
	}

	if m.Engine != EngineID || m.Format != FormatID || m.FormatVersion <= 0 {
		return Metadata{}, ErrInvalidMetadata
	}

	return m, nil
}
