package image

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"github.com/HugeSpaceship/HugeSpaceship/testdata"
	"image"
	"image/draw"
	"image/png"
	"io"
	"os"
	"reflect"
	"testing"
)

// SHA1 Sum of the expected image
var ddsSum = []byte{0x44, 0x32, 0xc6, 0xa6, 0xe1, 0x18, 0x06, 0x2b, 0x6b, 0xd0, 0xa0, 0xb8, 0x1e, 0xa4, 0xd7, 0xb8, 0x0f, 0xc1, 0xfe, 0x72}
var ddsSize = int64(4736)

func mustReader(r io.Reader, err error) io.Reader {
	if err != nil {
		panic(err)
	}
	return r
}

func mustBytes(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func TestDecompressImage(t *testing.T) {
	decompressedImage, err := DecompressImage(bytes.NewReader(testdata.TestDDSCompressed))
	if err != nil {
		t.Error(err)
	}
	shaSum := sha1.New()
	numCopied, err := io.Copy(shaSum, decompressedImage)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(shaSum.Sum(nil), ddsSum) {
		t.Error("sum does not match expected value")
	}
	if numCopied != ddsSize {
		t.Error("image is not the expected size")
	}

}

// pixelHash is the SHA-256 of a PNG's pixels as 8-bit RGBA, which, unlike the PNG's bytes, doesn't
// change when Go's PNG encoder compresses differently
func pixelHash(t *testing.T, pngData []byte) string {
	img, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		t.Fatalf("IMGToPNG() wrote an invalid PNG: %v", err)
	}
	pixels := image.NewNRGBA(img.Bounds())
	draw.Draw(pixels, pixels.Bounds(), img, img.Bounds().Min, draw.Src)
	sum := sha256.Sum256(pixels.Pix)
	return hex.EncodeToString(sum[:])
}

func TestIMGToPNG(t *testing.T) {
	type args struct {
		r io.Reader
	}
	tests := []struct {
		name     string
		args     args
		wantHash string
		wantErr  bool
	}{
		{
			name: "valid image",
			args: args{
				r: bytes.NewBuffer(mustBytes(os.ReadFile("../../testdata/image/test.dds"))),
			},
			wantHash: "50764b5005cda7edef89733ae2835338fa50e0b03375e9a4431dd5b9c2928a2c",
			wantErr:  false,
		},
		{
			name: "png image",
			args: args{
				r: bytes.NewBuffer(mustBytes(os.ReadFile("../../testdata/image/test.png"))),
			},
			wantHash: "50764b5005cda7edef89733ae2835338fa50e0b03375e9a4431dd5b9c2928a2c", // the same picture as test.dds
			wantErr:  false,
		},
		{
			name: "decompressed texture",
			args: args{
				r: mustReader(DecompressImage(bytes.NewReader(testdata.TestDDSCompressed))),
			},
			wantHash: "50764b5005cda7edef89733ae2835338fa50e0b03375e9a4431dd5b9c2928a2c", // the same image as test.dds
			wantErr:  false,
		},
		{
			name: "not an image",
			args: args{
				r: bytes.NewBufferString("this is not an image, just some text that goes on for a while"),
			},
			wantErr: true,
		},
		{
			name: "truncated png",
			args: args{
				r: bytes.NewBuffer(mustBytes(os.ReadFile("../../testdata/image/test.png"))[:100]),
			},
			wantErr: true,
		},
		{
			name: "nil reader",
			args: args{
				r: nil,
			},
			wantErr: true,
		},
		{
			name: "empty image",
			args: args{
				r: new(bytes.Buffer),
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := IMGToPNG(tt.args.r, &out)
			if (err != nil) != tt.wantErr {
				t.Errorf("IMGToPNG() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				gotHash := pixelHash(t, out.Bytes())
				if gotHash != tt.wantHash {
					t.Errorf("IMGToPNG() pixels' hash = %s, want %s", gotHash, tt.wantHash)
				}
			}
		})
	}
}
