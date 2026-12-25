package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindFile(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(parent, nil, 0600); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(dir, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(child)
	if path, err := FindeFile("config.yaml"); err != nil || path != parent {
		t.Fatalf("path=%q err=%v", path, err)
	}
	if err := os.Mkdir("config.yaml", 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := FindeFile("config.yaml"); err == nil || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("expected directory error, got %v", err)
	}
}
