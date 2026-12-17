package imageio

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"pixelguard/internal/editor"
)

func noise(alpha bool) *image.NRGBA {
	rng := rand.New(rand.NewPCG(1, 2))
	img := image.NewNRGBA(image.Rect(0, 0, 160, 90))
	for i := range img.Pix {
		img.Pix[i] = uint8(rng.Uint32())
		if !alpha && i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	return img
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSaveCopy(t *testing.T) {
	for _, ext := range []string{".png", ".jpg"} {
		t.Run(ext, func(t *testing.T) {
			img := noise(ext == ".png")
			var original bytes.Buffer
			var err error
			if ext == ".png" {
				err = png.Encode(&original, img)
			} else {
				err = jpeg.Encode(&original, img, &jpeg.Options{Quality: 77})
			}
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			path := filepath.Join(dir, "개인 사진"+ext)
			if err = os.WriteFile(path, original.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			src, pixels, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			e := editor.New(pixels)
			e.Apply(image.Rect(51, 15, 145, 82))
			var first []byte
			for _, suffix := range []string{"", "_2", "_3"} {
				result, err := src.Save(e.Image())
				if err != nil {
					t.Fatal(err)
				}
				if result.Path != filepath.Join(dir, "개인 사진_pixelated"+suffix+ext) {
					t.Fatalf("bad name %s", result.Path)
				}
				data := read(t, result.Path)
				if len(data) > original.Len() || int64(len(data)) != result.Size {
					t.Fatal("bad output size")
				}
				_, decoded, err := Open(result.Path)
				if err != nil || decoded.Bounds() != pixels.Bounds() {
					t.Fatalf("bad dimensions or decode error %v", err)
				}
				if ext == ".png" && !bytes.Equal(e.Image().Pix, decoded.Pix) {
					t.Fatal("PNG pixels changed")
				}
				if suffix == "" {
					first = data
					e.Apply(image.Rect(2, 10, 44, 58))
				}
			}
			if !bytes.Equal(original.Bytes(), read(t, path)) || !bytes.Equal(first, read(t, filepath.Join(dir, "개인 사진_pixelated"+ext))) {
				t.Fatal("previous file overwritten")
			}
		})
	}
}

func TestSaveOmitsHiddenPixelsAndHistory(t *testing.T) {
	for _, format := range []string{"png", "jpeg"} {
		t.Run(format, func(t *testing.T) {
			src := Source{Path: filepath.Join(t.TempDir(), "sample."+format), Size: 64000, Format: format}
			area := image.Rect(28, 12, 132, 78)
			save := func(extraEdit bool) []byte {
				img := noise(format == "png")
				if extraEdit {
					draw.Draw(img, area, image.Black, image.Point{}, draw.Src)
				}
				e := editor.New(img)
				if extraEdit {
					e.Apply(area.Inset(8))
				}
				e.Apply(area)
				result, err := src.Save(e.Image())
				if err != nil {
					t.Fatal(err)
				}
				return read(t, result.Path)
			}
			if !bytes.Equal(save(false), save(true)) {
				t.Fatal("hidden pixels or prior edits changed the saved copy")
			}
		})
	}
}

func TestOutputLimit(t *testing.T) {
	img := noise(false)
	const limit = 3000
	data, ext, err := encode(img, "png", limit)
	if err != nil || len(data) > limit || ext != ".jpg" {
		t.Fatalf("fallback %s %d %v", ext, len(data), err)
	}
	if _, err = jpeg.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	img.SetNRGBA(0, 0, color.NRGBA{})
	_, _, err = encode(img, "png", limit)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatal("transparent PNG converted to JPEG")
	}
	dir := t.TempDir()
	src := Source{filepath.Join(dir, "tiny.jpg"), 10, "jpeg"}
	if _, err := src.Save(noise(false)); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatal("failed save left a file")
	}
}

func TestOrientationAndStripping(t *testing.T) {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, noise(false), nil); err != nil {
		t.Fatal(err)
	}
	// APP1 contains a little-endian TIFF with orientation 6, followed by a marker.
	exif := []byte("Exif\x00\x00II\x2a\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x06\x00\x00\x00\x00\x00\x00\x00PRIVATE")
	content := append([]byte{255, 216, 255, 225, 0, byte(len(exif) + 2)}, exif...)
	content = append(content, b.Bytes()[2:]...)
	name := filepath.Join(t.TempDir(), "test.jpeg")
	if err := os.WriteFile(name, content, 0600); err != nil {
		t.Fatal(err)
	}
	src, img, err := Open(name)
	if err != nil || img.Bounds().Size() != image.Pt(90, 160) {
		t.Fatalf("orientation failed %v", err)
	}
	res, err := src.Save(img)
	if err != nil {
		t.Fatal(err)
	}
	data := read(t, res.Path)
	if bytes.Contains(data, []byte("Exif")) || bytes.Contains(data, []byte("PRIVATE")) {
		t.Fatal("metadata leaked")
	}
}
