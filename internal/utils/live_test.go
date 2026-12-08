package utils

import "testing"

func TestLive(t *testing.T) {
	var empty Live[string]
	if got := empty.Load(); got != "" {
		t.Errorf("zero Live: got %q, want empty", got)
	}
	l := NewLive("first")
	if got := l.Load(); got != "first" {
		t.Errorf("got %q, want first", got)
	}
	l.Store("second")
	if got := l.Load(); got != "second" {
		t.Errorf("got %q, want second", got)
	}
}
