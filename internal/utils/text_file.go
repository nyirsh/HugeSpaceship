package utils

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// maxTextFileSize caps the text files the server reads for players to see, like the announcement
const maxTextFileSize = 64 * 1024

// ReadTextFile reads a small text file, without the blank space around its text. An empty path
// reads as empty text.
func ReadTextFile(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxTextFileSize+1))
	if err != nil {
		return "", err
	}
	if len(b) > maxTextFileSize {
		return "", fmt.Errorf("%s is larger than %d bytes", path, maxTextFileSize)
	}
	return strings.TrimSpace(string(b)), nil
}
