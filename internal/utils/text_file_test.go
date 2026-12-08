package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadTextFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "announcement.txt")
	os.WriteFile(file, []byte("\n  Welcome!\nMaintenance on Friday.\n\n"), 0o644)
	if got, err := ReadTextFile(file); err != nil || got != "Welcome!\nMaintenance on Friday." {
		t.Errorf("got %q, %v", got, err)
	}

	if got, err := ReadTextFile(""); err != nil || got != "" {
		t.Errorf("no path: got %q, %v; want empty, nil", got, err)
	}
	if _, err := ReadTextFile(filepath.Join(dir, "missing.txt")); err == nil {
		t.Error("missing file: got no error")
	}

	big := filepath.Join(dir, "big.txt")
	os.WriteFile(big, []byte(strings.Repeat("a", maxTextFileSize+1)), 0o644)
	if _, err := ReadTextFile(big); err == nil {
		t.Error("oversized file: got no error")
	}
}
