package utils

import (
	"bufio"
	"bytes"
	"io"
)

// Images aren't LBP resources and start with their own signatures, as Refresh checks for
var (
	jpegMagic = []byte{0xFF, 0xD8, 0xFF}
	pngMagic  = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}
)

// GetResourceType reads what kind of file an upload is from its first bytes: a JPEG or PNG image
// (the game's photos), or an LBP resource, which starts with its three-letter type. It returns a
// reader that still has those bytes.
func GetResourceType(r io.Reader) (io.Reader, FileType, error) {
	br := bufio.NewReader(r)
	magic, _ := br.Peek(len(pngMagic))
	switch {
	case bytes.HasPrefix(magic, jpegMagic):
		return br, JPG, nil
	case bytes.HasPrefix(magic, pngMagic):
		return br, PNG, nil
	}
	if len(magic) < 3 {
		_, err := br.Peek(3)
		return br, Unknown, err
	}

	ft := Unknown
	err := ft.Scan(magic[:3])
	return br, ft, err
}
