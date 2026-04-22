package workdir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"simplerdbms/internal/storage/meta"
)

const (
	EnvVar      = "SIMPLERDBMS_DATA_DIR"
	DefaultPath = "/var/lib/simplerdbms"
)

func ResolveRootFromEnv() string {
	return os.Getenv(EnvVar)
}

func ListDatabases(path string) ([]string, error) {
	var dbs []string

	entries, err := os.ReadDir(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return dbs, nil
		}
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		metaPath := filepath.Join(path, entry.Name(), meta.DefaultMetaName)
		info, err := os.Stat(metaPath)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, err
		}

		if info.Mode().IsRegular() {
			dbs = append(dbs, entry.Name())
		}
	}

	return dbs, nil
}

func ValidateDataDir(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("data dir is empty")
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to resolve absolute path: %w", err)
	}

	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("invalid data dir %q: %w", abs, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("data dir is not a directory: %s", abs)
	}

	return abs, nil
}
