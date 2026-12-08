package utils

import "sync/atomic"

// Live holds a value that can be swapped while requests are reading it
type Live[T any] struct {
	current atomic.Pointer[T]
}

// NewLive makes a Live that starts with v
func NewLive[T any](v T) *Live[T] {
	l := new(Live[T])
	l.Store(v)
	return l
}

// Load returns the value stored last, or T's zero value if none was
func (l *Live[T]) Load() T {
	if v := l.current.Load(); v != nil {
		return *v
	}
	var zero T
	return zero
}

// Store makes v the value returned from now on
func (l *Live[T]) Store(v T) {
	l.current.Store(&v)
}
