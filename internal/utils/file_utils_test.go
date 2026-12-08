package utils

import (
	"bytes"
	"io"
	"testing"
)

func TestGetResourceType(t *testing.T) {
	for _, c := range []struct {
		data   []byte
		want   FileType
		failed bool
	}{
		{[]byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F'}, JPG, false},
		{[]byte{0xFF, 0xD8, 0xFF, 0xDB, 1, 2}, JPG, false},
		{[]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0}, PNG, false},
		{[]byte("PLNb\x00\x00"), Plan, false},
		{[]byte("TEX \x00"), Texture, false},
		{[]byte("XYZ0123456"), Unknown, true},
		{[]byte("PL"), Unknown, true},
	} {
		r, got, err := GetResourceType(bytes.NewReader(c.data))
		if got != c.want || (err != nil) != c.failed {
			t.Errorf("%q: got %s, %v", c.data, got, err)
		}
		if rest, _ := io.ReadAll(r); !bytes.Equal(rest, c.data) {
			t.Errorf("%q: the reader lost bytes: %q", c.data, rest)
		}
	}
}
