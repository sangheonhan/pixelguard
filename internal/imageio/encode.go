package imageio

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
)

var ErrTooLarge = errors.New("원본 용량을 초과해 저장하지 않았습니다. 해상도와 투명도를 유지할 수 있는 범위에서 압축을 시도했습니다.")

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int64
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if int64(b.buf.Len())+int64(len(p)) > b.limit {
		return 0, ErrTooLarge
	}
	return b.buf.Write(p)
}

func encode(img *image.NRGBA, format string, limit int64) ([]byte, string, error) {
	if format == "png" {
		data, err := encodePNG(img, limit)
		if err == nil || !errors.Is(err, ErrTooLarge) || !img.Opaque() {
			return data, ".png", err
		}
	}
	data, err := encodeJPEG(img, limit)
	return data, ".jpg", err
}

func encodePNG(img *image.NRGBA, limit int64) ([]byte, error) {
	b := limitedBuffer{limit: limit}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	err := png.Encode(&b, img)
	if errors.Is(err, ErrTooLarge) {
		b.buf.Reset()
		err = enc.Encode(&b, img)
	}
	if errors.Is(err, ErrTooLarge) {
		// Screenshots and transparent badges often fit in an exact palette.
		if indexed := paletteImage(img); indexed != nil {
			b.buf.Reset()
			err = enc.Encode(&b, indexed)
		}
	}
	if err != nil {
		return nil, err
	}
	return b.buf.Bytes(), nil
}

// paletteImage only changes representation, never quantizes colors.
func paletteImage(img *image.NRGBA) *image.Paletted {
	indices := make(map[color.NRGBA]uint8)
	dst := image.NewPaletted(img.Bounds(), nil)
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			i, ok := indices[c]
			if !ok {
				if len(indices) == 256 {
					return nil
				}
				i = uint8(len(indices))
				indices[c] = i
				dst.Palette = append(dst.Palette, c)
			}
			dst.SetColorIndex(x, y, i)
		}
	}
	return dst
}

func encodeJPEG(img *image.NRGBA, limit int64) ([]byte, error) {
	// Keep the best measured fit. Size is checked for every candidate, even
	// when JPEG quantization makes the quality/size curve non-monotonic.
	// JPEG inputs and the PNG fallback are opaque, so the bytes also form
	// a valid RGBA image. Use the JPEG encoder's optimized RGBA path.
	rgba := (*image.RGBA)(img)
	var best []byte
	b := limitedBuffer{limit: limit}
	for lo, hi := 1, 100; lo <= hi; {
		quality := (lo + hi) / 2
		b.buf.Reset()
		err := jpeg.Encode(&b, rgba, &jpeg.Options{Quality: quality})
		if errors.Is(err, ErrTooLarge) {
			hi = quality - 1
		} else if err != nil {
			return nil, err
		} else {
			best = append(best[:0], b.buf.Bytes()...)
			lo = quality + 1
		}
	}
	if len(best) == 0 {
		return nil, ErrTooLarge
	}
	return best, nil
}
