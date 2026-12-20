package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp"

	"sutraapp/server/internal/ids"
)

const (
	MaxCoverBytes  int64 = 5 * 1024 * 1024
	CoverMaxWidth        = 1200
	CoverMaxHeight       = 675
	CoverMinSide         = 64
	coverJPEGQual        = 85
)

var (
	ErrImageUnsupported = errors.New("ảnh: định dạng không được hỗ trợ hoặc ảnh hỏng")
	ErrImageCorrupt     = errors.New("ảnh: dữ liệu hỏng")
	ErrImageTooSmall    = errors.New("ảnh: kích thước nhỏ hơn 64x64")
	ErrImageTooLarge    = errors.New("ảnh: vượt dung lượng cho phép")
)

type CoverImage struct {
	Data   []byte
	Width  int
	Height int
}

type CoverUpload struct {
	Key    string
	URL    string
	Width  int
	Height int
	Size   int64
}

// ProcessCoverImage chuẩn hoá ảnh bìa: chỉ JPEG/PNG/WebP thật, tối thiểu 64x64,
// áp EXIF orientation, làm phẳng alpha lên trắng, cắt giữa 16:9, không phóng to,
// resize tối đa 1200x675, mã hoá lại JPEG Q85.
func ProcessCoverImage(r io.Reader, maxBytes int64) (CoverImage, error) {
	if r == nil {
		return CoverImage{}, ErrImageUnsupported
	}
	if maxBytes <= 0 {
		maxBytes = MaxCoverBytes
	}
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return CoverImage{}, fmt.Errorf("đọc ảnh: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return CoverImage{}, ErrImageTooLarge
	}
	if !looksLikeAllowedImage(data) {
		return CoverImage{}, ErrImageUnsupported
	}

	decoded, err := imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
	if err != nil {
		return CoverImage{}, fmt.Errorf("%w: %w: %v", ErrImageUnsupported, ErrImageCorrupt, err)
	}
	b := decoded.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < CoverMinSide || h < CoverMinSide {
		return CoverImage{}, ErrImageTooSmall
	}

	// Làm phẳng kênh alpha lên nền trắng #FFFFFF.
	flat := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(flat, flat.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), decoded, b.Min, draw.Over)

	// Cắt giữa tỉ lệ 16:9.
	curW, curH := w, h
	if curW*9 > curH*16 {
		curW = curH * 16 / 9
	} else if curW*9 < curH*16 {
		curH = curW * 9 / 16
	}
	var out image.Image = flat
	if curW <= 0 || curH <= 0 {
		return CoverImage{}, ErrImageUnsupported
	}
	if curW != flat.Bounds().Dx() || curH != flat.Bounds().Dy() {
		out = imaging.CropCenter(flat, curW, curH)
	}

	// Chỉ resize khi lớn hơn 1200x675; không phóng to ảnh nhỏ.
	if out.Bounds().Dx() > CoverMaxWidth || out.Bounds().Dy() > CoverMaxHeight {
		out = imaging.Fit(out, CoverMaxWidth, CoverMaxHeight, imaging.Lanczos)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: coverJPEGQual}); err != nil {
		return CoverImage{}, fmt.Errorf("mã hoá JPEG: %w", err)
	}
	return CoverImage{
		Data:   buf.Bytes(),
		Width:  out.Bounds().Dx(),
		Height: out.Bounds().Dy(),
	}, nil
}

func looksLikeAllowedImage(data []byte) bool {
	if len(data) < 12 {
		return false
	}
	// PNG
	if bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}) {
		return true
	}
	// JPEG
	if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return true
	}
	// WebP: RIFF....WEBP
	return bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP"))
}

// SaveCover xử lý ảnh và lưu vào Storage với key anh-bia/<ULID>.jpg.
func SaveCover(ctx context.Context, st Storage, r io.Reader, maxBytes int64) (CoverUpload, error) {
	if st == nil {
		return CoverUpload{}, fmt.Errorf("storage rỗng")
	}
	processed, err := ProcessCoverImage(r, maxBytes)
	if err != nil {
		return CoverUpload{}, err
	}
	ulid, err := ids.NewULID()
	if err != nil {
		return CoverUpload{}, fmt.Errorf("sinh ULID ảnh bìa: %w", err)
	}
	key := "anh-bia/" + ulid + ".jpg"
	stored, err := st.Save(ctx, key, bytes.NewReader(processed.Data), "image/jpeg", int64(len(processed.Data)))
	if err != nil {
		return CoverUpload{}, err
	}
	return CoverUpload{
		Key:    stored.Key,
		URL:    stored.URL,
		Width:  processed.Width,
		Height: processed.Height,
		Size:   stored.Size,
	}, nil
}
