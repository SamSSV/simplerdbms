package cli

import (
	"errors"
	"fmt"
	"simplerdbms/internal/platform/workdir"
)

var ErrEmptyDataDirPath = errors.New("empty data dir path")

func resolveDataDir(path string) (string, error) {
	candidate := path
	if candidate == "" {
		candidate = workdir.ResolveRootFromEnv()
	}
	if candidate == "" {
		return "", ErrEmptyDataDirPath
	}

	abs, err := workdir.ValidateDataDir(candidate)
	if err != nil {
		return "", fmt.Errorf("resolve data dir: %w", err)
	}

	return abs, nil
}
