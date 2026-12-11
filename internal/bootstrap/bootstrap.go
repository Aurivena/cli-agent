package bootstrap

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func findeFile(filename string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		path := filepath.Join(dir, filename)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			errS := fmt.Sprintf("%s not found", filename)
			return "", errors.New(errS)
		}

		dir = parent
	}
}
