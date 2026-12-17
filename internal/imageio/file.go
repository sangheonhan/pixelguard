// Package imageio loads local photos and exports flattened, size-limited copies.
package imageio

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

type Source struct {
	Path   string
	Size   int64
	Format string
}

func Open(path string) (Source, *image.NRGBA, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return Source{}, nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return Source{}, nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return Source{}, nil, err
	}
	cfg, format, err := image.DecodeConfig(file)
	if err != nil || (format != "jpeg" && format != "png") {
		return Source{}, nil, errors.New("올바른 JPEG 또는 PNG 파일을 선택하세요.")
	}
	// Bound decoded memory before allocating the image and undo buffer.
	if int64(cfg.Width)*int64(cfg.Height) > 100_000_000 {
		return Source{}, nil, errors.New("1억 픽셀 이하의 사진을 선택하세요.")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return Source{}, nil, err
	}
	img, err := imaging.Decode(file, imaging.AutoOrientation(format == "jpeg"))
	if err != nil {
		return Source{}, nil, err
	}
	pixels, ok := img.(*image.NRGBA)
	if !ok {
		pixels = imaging.Clone(img)
	}
	return Source{Path: path, Size: info.Size(), Format: format}, pixels, nil
}

type Result struct {
	Path string
	Size int64
}

func (src Source) Save(img *image.NRGBA) (Result, error) {
	data, ext, err := encode(img, src.Format, src.Size)
	if err != nil {
		return Result{}, err
	}
	if int64(len(data)) > src.Size {
		return Result{}, ErrTooLarge
	}

	base := strings.TrimSuffix(src.Path, filepath.Ext(src.Path)) + "_pixelated"
	for n := 1; ; n++ {
		name := base
		if n > 1 {
			name += fmt.Sprintf("_%d", n)
		}
		path := name + ext
		// Exclusive creation also handles simultaneous saves and existing symlinks.
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return Result{}, err
		}
		_, writeErr := f.Write(data)
		if err := errors.Join(writeErr, f.Close()); err != nil {
			return Result{}, errors.Join(err, os.Remove(path))
		}
		return Result{path, int64(len(data))}, nil
	}
}
