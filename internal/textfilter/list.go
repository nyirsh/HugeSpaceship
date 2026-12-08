package textfilter

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
)

// ParseList reads a word list: one word or phrase per line. Blank lines and lines starting with #
// are skipped, and spaces around each entry are trimmed.
func ParseList(r io.Reader) ([]string, error) {
	var entries []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		entries = append(entries, line)
	}
	return entries, scanner.Err()
}

// Load makes a filter from the given entries plus, when file isn't empty, the entries in that
// word list file
func Load(entries []string, file string) (*Filter, error) {
	if file == "" {
		return New(entries), nil
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("open word list: %w", err)
	}
	defer f.Close()
	fromFile, err := ParseList(f)
	if err != nil {
		return nil, fmt.Errorf("read word list %s: %w", file, err)
	}
	return New(append(append([]string(nil), entries...), fromFile...)), nil
}

// Live is a filter that can be swapped for a new one while requests are using it. Its zero value
// filters nothing until a filter is stored.
type Live struct {
	current atomic.Pointer[Filter]
}

// NewLive makes a Live filter that starts with f
func NewLive(f *Filter) *Live {
	l := new(Live)
	l.Store(f)
	return l
}

// Store makes f the filter used from now on
func (l *Live) Store(f *Filter) {
	l.current.Store(f)
}

// Filter filters text with the filter stored last
func (l *Live) Filter(text string) string {
	return l.current.Load().Filter(text)
}
