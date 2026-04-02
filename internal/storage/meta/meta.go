package meta

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"simplerdbms/internal/platform/logging"
)

const (
	FileName               = ".mydb-meta.json"
	ExpectedDBMS           = "simplerdbms"
	SupportedFormatVersion = 1
)

type Metadata struct {
	DBMS          string `json:"dbms"`
	FormatVersion int    `json:"format_version"`
	CreatedAt     string `json:"created_at,omitempty"`
}

func Path(dataDir string) string {
	return filepath.Join(dataDir, FileName)
}

func Default() Metadata {
	return Metadata{
		DBMS:          ExpectedDBMS,
		FormatVersion: SupportedFormatVersion,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
	}
}

func Validate(m Metadata) error {
	if m.DBMS != ExpectedDBMS {
		return fmt.Errorf("invalid dbms: got %q, expected %q", m.DBMS, ExpectedDBMS)
	}
	if m.FormatVersion != SupportedFormatVersion {
		return fmt.Errorf("unsupported format version: %d", m.FormatVersion)
	}
	return nil
}

func Exists(dataDir string) (bool, error) {
	_, err := os.Stat(Path(dataDir))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func Init(dataDir string) error {
	log := logging.NewLogger()

	if dataDir == "" {
		return errors.New("empty data dir")
	}

	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}

	exists, err := Exists(dataDir)
	if err != nil {
		return err
	}
	if exists {
		log.Info("metadata already exists", "at path", Path(dataDir))
		return nil
	}

	return Save(dataDir, Default())
}

func Save(dataDir string, m Metadata) error {
	if err := Validate(m); err != nil {
		return err
	}

	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')

	return os.WriteFile(Path(dataDir), b, 0o644)
}

func Load(dataDir string) (Metadata, error) {
	b, err := os.ReadFile(Path(dataDir))
	if err != nil {
		return Metadata{}, err
	}

	var m Metadata
	if err := json.Unmarshal(b, &m); err != nil {
		return Metadata{}, err
	}

	if err := Validate(m); err != nil {
		return Metadata{}, err
	}

	return m, nil
}
