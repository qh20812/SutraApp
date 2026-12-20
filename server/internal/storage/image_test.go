package storage_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"

	"sutraapp/server/internal/storage"
)

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode lỗi: %v", err)
	}
	return buf.Bytes()
}

func encodeJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 92}); err != nil {
		t.Fatalf("jpeg.Encode lỗi: %v", err)
	}
	return buf.Bytes()
}

// injectEXIFOrientation chèn APP1 EXIF với tag Orientation (0x0112) ngay sau SOI của JPEG.
func injectEXIFOrientation(t *testing.T, jpg []byte, orientation uint16) []byte {
	t.Helper()
	if len(jpg) < 2 || jpg[0] != 0xFF || jpg[1] != 0xD8 {
		t.Fatal("JPEG fixture không bắt đầu bằng SOI")
	}
	tiff := make([]byte, 0, 26)
	tiff = append(tiff, 'I', 'I', 0x2A, 0x00)                  // little-endian, magic 42
	tiff = binary.LittleEndian.AppendUint32(tiff, 8)           // IFD0 offset
	tiff = binary.LittleEndian.AppendUint16(tiff, 1)           // 1 entry
	tiff = binary.LittleEndian.AppendUint16(tiff, 0x0112)      // Orientation
	tiff = binary.LittleEndian.AppendUint16(tiff, 3)           // SHORT
	tiff = binary.LittleEndian.AppendUint32(tiff, 1)           // count
	tiff = binary.LittleEndian.AppendUint16(tiff, orientation) // value
	tiff = binary.LittleEndian.AppendUint16(tiff, 0)           // padding value field
	tiff = binary.LittleEndian.AppendUint32(tiff, 0)           // next IFD

	payload := append([]byte("Exif\x00\x00"), tiff...)
	if len(payload)+2 > 0xFFFF {
		t.Fatal("EXIF quá lớn")
	}
	segment := make([]byte, 0, 4+len(payload))
	segment = append(segment, 0xFF, 0xE1)
	segment = binary.BigEndian.AppendUint16(segment, uint16(len(payload)+2))
	segment = append(segment, payload...)

	out := make([]byte, 0, len(jpg)+len(segment))
	out = append(out, jpg[:2]...)
	out = append(out, segment...)
	out = append(out, jpg[2:]...)
	return out
}

func decodeJPEG(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("output không phải JPEG hợp lệ: %v", err)
	}
	return img
}

func TestProcessCoverImageCenterCrop16x9(t *testing.T) {
	// 500x200 (rộng hơn 16:9): cắt giữa còn 355x200; dải đỏ/lam hai bên phải bị cắt hết.
	img := image.NewNRGBA(image.Rect(0, 0, 500, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 500; x++ {
			var c color.NRGBA
			switch {
			case x < 70:
				c = color.NRGBA{255, 0, 0, 255}
			case x >= 430:
				c = color.NRGBA{0, 0, 255, 255}
			default:
				c = color.NRGBA{0, 180, 0, 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	out, err := storage.ProcessCoverImage(bytes.NewReader(encodePNG(t, img)), storage.MaxCoverBytes)
	if err != nil {
		t.Fatalf("ProcessCoverImage lỗi: %v", err)
	}
	if out.Width != 355 || out.Height != 200 {
		t.Fatalf("kích thước crop = %dx%d, muốn 355x200", out.Width, out.Height)
	}
	decoded := decodeJPEG(t, out.Data)
	if decoded.Bounds().Dx() != 355 || decoded.Bounds().Dy() != 200 {
		t.Fatalf("JPEG decode kích thước = %v", decoded.Bounds())
	}
	// Hai góc trái/phải phải là màu xanh lá (vùng giữa), không còn đỏ/lam.
	for _, pt := range []image.Point{{5, 100}, {349, 100}} {
		r, g, b, _ := decoded.At(pt.X, pt.Y).RGBA()
		if r>>8 > 80 || b>>8 > 80 || g>>8 < 120 {
			t.Fatalf("pixel (%d,%d) = (%d,%d,%d), muốn xanh lá vùng giữa", pt.X, pt.Y, r>>8, g>>8, b>>8)
		}
	}
}

func TestProcessCoverImageNoUpscaleAndDownscale(t *testing.T) {
	small := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	for i := range small.Pix {
		small.Pix[i] = 200
	}
	out, err := storage.ProcessCoverImage(bytes.NewReader(encodePNG(t, small)), storage.MaxCoverBytes)
	if err != nil {
		t.Fatalf("ProcessCoverImage 320x180 lỗi: %v", err)
	}
	if out.Width != 320 || out.Height != 180 {
		t.Fatalf("ảnh 320x180 bị đổi kích thước thành %dx%d (không được phóng to)", out.Width, out.Height)
	}

	big := image.NewNRGBA(image.Rect(0, 0, 1600, 900))
	draw.Draw(big, big.Bounds(), image.NewUniform(color.NRGBA{40, 120, 200, 255}), image.Point{}, draw.Src)
	outBig, err := storage.ProcessCoverImage(bytes.NewReader(encodePNG(t, big)), storage.MaxCoverBytes)
	if err != nil {
		t.Fatalf("ProcessCoverImage 1600x900 lỗi: %v", err)
	}
	if outBig.Width != 1200 || outBig.Height != 675 {
		t.Fatalf("ảnh lớn phải resize tối đa 1200x675, được %dx%d", outBig.Width, outBig.Height)
	}
}

func TestProcessCoverImageAppliesEXIFOrientation(t *testing.T) {
	base := image.NewNRGBA(image.Rect(0, 0, 160, 100))
	draw.Draw(base, base.Bounds(), image.NewUniform(color.NRGBA{30, 90, 160, 255}), image.Point{}, draw.Src)
	jpg := encodeJPEG(t, base)
	rotated := injectEXIFOrientation(t, jpg, 6) // xoay 90° CW → 100x160

	out, err := storage.ProcessCoverImage(bytes.NewReader(rotated), storage.MaxCoverBytes)
	if err != nil {
		t.Fatalf("ProcessCoverImage EXIF lỗi: %v", err)
	}
	// Sau xoay 100x160, cắt 16:9 còn 100x56.
	if out.Width != 100 || out.Height != 56 {
		t.Fatalf("EXIF orientation chưa áp dụng: kích thước %dx%d, muốn 100x56", out.Width, out.Height)
	}
}

func TestProcessCoverImageFlattensAlphaOntoWhite(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	// Nửa trái trong suốt hoàn toàn; nửa phải xanh dương đục.
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			if x < 160 {
				img.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 0})
			} else {
				img.SetNRGBA(x, y, color.NRGBA{0, 0, 255, 255})
			}
		}
	}
	out, err := storage.ProcessCoverImage(bytes.NewReader(encodePNG(t, img)), storage.MaxCoverBytes)
	if err != nil {
		t.Fatalf("ProcessCoverImage alpha lỗi: %v", err)
	}
	decoded := decodeJPEG(t, out.Data)
	r, g, b, _ := decoded.At(30, 90).RGBA()
	if r>>8 < 235 || g>>8 < 235 || b>>8 < 235 {
		t.Fatalf("vùng trong suốt phải thành nền trắng, được (%d,%d,%d)", r>>8, g>>8, b>>8)
	}
	r, g, b, _ = decoded.At(290, 90).RGBA()
	if r>>8 > 40 || g>>8 > 40 || b>>8 < 200 {
		t.Fatalf("vùng đục phải giữ màu xanh, được (%d,%d,%d)", r>>8, g>>8, b>>8)
	}
}

func TestProcessCoverImageEncodesJPEGQuality85(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			src.SetNRGBA(x, y, color.NRGBA{uint8(x % 256), uint8(y % 256), uint8((x + y) % 256), 255})
		}
	}
	pngBytes := encodePNG(t, src)
	out, err := storage.ProcessCoverImage(bytes.NewReader(pngBytes), storage.MaxCoverBytes)
	if err != nil {
		t.Fatalf("ProcessCoverImage lỗi: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("decode fixture lỗi: %v", err)
	}
	flat := image.NewRGBA(decoded.Bounds())
	draw.Draw(flat, flat.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), decoded, decoded.Bounds().Min, draw.Over)

	var q85, q50 bytes.Buffer
	if err := jpeg.Encode(&q85, flat, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatalf("encode q85 lỗi: %v", err)
	}
	if err := jpeg.Encode(&q50, flat, &jpeg.Options{Quality: 50}); err != nil {
		t.Fatalf("encode q50 lỗi: %v", err)
	}
	if !bytes.Equal(out.Data, q85.Bytes()) {
		t.Fatalf("output không khớp JPEG quality 85 (len out=%d q85=%d q50=%d)", len(out.Data), q85.Len(), q50.Len())
	}
	if bytes.Equal(out.Data, q50.Bytes()) {
		t.Fatal("output trùng JPEG quality 50")
	}
}

func TestProcessCoverImageRejectsBadInput(t *testing.T) {
	ctx := context.Background()

	if _, err := storage.ProcessCoverImage(bytes.NewReader([]byte("không phải ảnh")), storage.MaxCoverBytes); !errors.Is(err, storage.ErrImageUnsupported) {
		t.Errorf("bytes rác err = %v, muốn ErrImageUnsupported", err)
	}

	small := image.NewNRGBA(image.Rect(0, 0, 63, 100))
	for i := range small.Pix {
		small.Pix[i] = 128
	}
	if _, err := storage.ProcessCoverImage(bytes.NewReader(encodePNG(t, small)), storage.MaxCoverBytes); !errors.Is(err, storage.ErrImageTooSmall) {
		t.Errorf("ảnh 63x100 err = %v, muốn ErrImageTooSmall", err)
	}
	if _, err := storage.ProcessCoverImage(bytes.NewReader(encodePNG(t, image.NewNRGBA(image.Rect(0, 0, 64, 63)))), storage.MaxCoverBytes); !errors.Is(err, storage.ErrImageTooSmall) {
		t.Errorf("ảnh 64x63 err = %v, muốn ErrImageTooSmall", err)
	}

	valid := encodePNG(t, image.NewNRGBA(image.Rect(0, 0, 100, 100)))
	if _, err := storage.ProcessCoverImage(bytes.NewReader(valid), 50); !errors.Is(err, storage.ErrImageTooLarge) {
		t.Errorf("vượt maxBytes err = %v, muốn ErrImageTooLarge", err)
	}

	// GIF không được hỗ trợ (chỉ JPEG/PNG/WebP).
	gifBytes := []byte("GIF89a\x01\x00\x01\x00\x80\x00\x00\x00\x00\x00\xff\xff\xff!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;")
	if _, err := storage.ProcessCoverImage(bytes.NewReader(gifBytes), storage.MaxCoverBytes); !errors.Is(err, storage.ErrImageUnsupported) {
		t.Errorf("GIF err = %v, muốn ErrImageUnsupported", err)
	}

	// SaveCover lưu file JPEG qua Storage và trả key/url/kích thước.
	st, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStorage lỗi: %v", err)
	}
	upload, err := storage.SaveCover(ctx, st, bytes.NewReader(valid), storage.MaxCoverBytes)
	if err != nil {
		t.Fatalf("SaveCover lỗi: %v", err)
	}
	if upload.Width != 100 || upload.Height != 56 || upload.URL == "" || upload.Key == "" {
		t.Fatalf("SaveCover kết quả sai: %+v", upload)
	}
	if got := st.PublicURL(upload.Key); got != upload.URL {
		t.Fatalf("URL SaveCover = %q, PublicURL = %q", upload.URL, got)
	}
}
