package image

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"testing"
)

// testPicture is a small picture with a gradient, so that every pixel differs
func testPicture() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.NRGBA{R: uint8(x * 16), G: uint8(y * 32), B: 128, A: 255})
		}
	}
	return img
}

func encodePNG(t *testing.T, img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func encodeJPEG(t *testing.T, img image.Image) []byte {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// rgba returns the image's pixels as 8-bit RGBA, to compare images whatever their format
func rgba(img image.Image) []byte {
	out := image.NewNRGBA(img.Bounds())
	draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Src)
	return out.Pix
}

// texChunk is one chunk of an LBP texture: its data as stored, and its length once inflated
type texChunk struct {
	stored       []byte
	decompressed uint16
}

func compressedChunk(t *testing.T, data []byte) texChunk {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	w.Write(data)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return texChunk{buf.Bytes(), uint16(len(data))}
}

func storedChunk(data []byte) texChunk {
	return texChunk{data, uint16(len(data))}
}

// buildTex wraps chunks in an LBP texture container: "TEX ", two unknown bytes, the chunk count,
// each chunk's stored and decompressed sizes, then the chunks
func buildTex(chunks ...texChunk) []byte {
	var buf bytes.Buffer
	buf.WriteString("TEX ")
	buf.Write([]byte{0x00, 0x01})
	binary.Write(&buf, binary.BigEndian, uint16(len(chunks)))
	for _, c := range chunks {
		binary.Write(&buf, binary.BigEndian, uint16(len(c.stored)))
		binary.Write(&buf, binary.BigEndian, c.decompressed)
	}
	for _, c := range chunks {
		buf.Write(c.stored)
	}
	return buf.Bytes()
}

func TestDecompressImageFormats(t *testing.T) {
	pngData := encodePNG(t, testPicture())
	jpegData := encodeJPEG(t, testPicture())
	half := len(pngData) / 2

	tests := []struct {
		name    string
		in      []byte
		want    []byte
		wantErr error
	}{
		{"png passes through", pngData, pngData, nil},
		{"jpeg passes through", jpegData, jpegData, nil},
		{"one compressed chunk", buildTex(compressedChunk(t, pngData)), pngData, nil},
		{"compressed and stored chunks", buildTex(compressedChunk(t, pngData[:half]), storedChunk(pngData[half:])), pngData, nil},
		{"no chunks", buildTex(), []byte{}, nil},
		{"unknown format", []byte("GIF89a and the rest of it"), nil, InvalidMagicNumber},
		{"too short to tell", []byte("TEX"), nil, io.EOF},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			r, err := DecompressImage(bytes.NewReader(test.in))
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("got error %v, want %v", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, test.want) {
				t.Errorf("got %d bytes, want %d bytes, the input image", len(got), len(test.want))
			}
		})
	}
}

func TestDecompressImageBrokenTextures(t *testing.T) {
	pngData := encodePNG(t, testPicture())
	good := compressedChunk(t, pngData)

	wrongSize := good
	wrongSize.decompressed = uint16(len(pngData) + 10)

	truncated := buildTex(good)
	truncated = truncated[:len(truncated)-20]

	tests := map[string][]byte{
		"chunk data cut short":    truncated,
		"chunk table cut short":   buildTex(good)[:10],
		"wrong decompressed size": buildTex(wrongSize),
		"chunk isn't zlib":        buildTex(texChunk{[]byte("definitely not zlib"), 100}),
	}
	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := DecompressImage(bytes.NewReader(in)); err == nil {
				t.Error("got no error")
			}
		})
	}
}

func TestIMGToPNGFormats(t *testing.T) {
	picture := testPicture()
	jpegData := encodeJPEG(t, picture)
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegData))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		in   []byte
		want image.Image
	}{
		{"png", encodePNG(t, picture), picture},
		{"jpeg", jpegData, decodedJPEG}, // lossy: the same pixels as decoding the JPEG directly
		{"png in a texture", buildTex(compressedChunk(t, encodePNG(t, picture))), picture},
		{"jpeg in a texture", buildTex(compressedChunk(t, jpegData)), decodedJPEG},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			r, err := DecompressImage(bytes.NewReader(test.in))
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if err := IMGToPNG(r, &out); err != nil {
				t.Fatal(err)
			}
			got, err := png.Decode(&out)
			if err != nil {
				t.Fatalf("not a valid PNG: %v", err)
			}
			if got.Bounds() != test.want.Bounds() || !bytes.Equal(rgba(got), rgba(test.want)) {
				t.Errorf("the PNG's pixels differ from the input's")
			}
		})
	}

	if err := IMGToPNG(bytes.NewReader(encodePNG(t, picture)), nil); err == nil {
		t.Error("nil writer: got no error")
	}
}
