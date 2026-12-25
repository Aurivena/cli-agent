package tools

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func FindeFile(filename string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		path := filepath.Join(dir, filename)
		info, err := os.Stat(path)
		if err == nil {
			if info.IsDir() {
				return "", fmt.Errorf("%s is a directory", path)
			}
			return path, nil
		}

		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("%s: %w", filename, os.ErrNotExist)
		}

		dir = parent
	}
}
