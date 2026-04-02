package datadir

import (
	"os"
	"path/filepath"
)

const (
	EnvVar      = "SIMPLERDBMS_DATA_DIR"
	DefaultBase = "/var/lib/simplerdbms"
	Version     = "1"
)

func Resolve(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}

	if v := os.Getenv(EnvVar); v != "" {
		return v
	}

	return filepath.Join(DefaultBase, Version)
}
