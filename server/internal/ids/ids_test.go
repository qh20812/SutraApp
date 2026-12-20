package ids_test

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"sutraapp/server/internal/ids"
)

func TestNewULID(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{26}$`)
	seen := make(map[string]struct{}, 500)
	for i := 0; i < 500; i++ {
		got, err := ids.NewULID()
		if err != nil {
			t.Fatalf("NewULID() lỗi: %v", err)
		}
		if !pattern.MatchString(got) {
			t.Fatalf("NewULID() = %q, không đúng Crockford base32 26 ký tự", got)
		}
		if _, dup := seen[got]; dup {
			t.Fatalf("NewULID() trùng lặp: %q", got)
		}
		seen[got] = struct{}{}
		if !ids.IsValidULID(got) {
			t.Fatalf("IsValidULID(%q) = false, muốn true", got)
		}
	}
}

func TestNewULIDAt(t *testing.T) {
	at := time.Date(2026, 12, 20, 10, 30, 0, 0, time.UTC)
	first, err := ids.NewULIDAt(at)
	if err != nil {
		t.Fatalf("NewULIDAt lỗi: %v", err)
	}
	second, err := ids.NewULIDAt(at)
	if err != nil {
		t.Fatalf("NewULIDAt lỗi: %v", err)
	}
	if first[:10] != second[:10] {
		t.Fatalf("timestamp prefix khác nhau cho cùng thời điểm: %q vs %q", first[:10], second[:10])
	}
	if first == second {
		t.Fatalf("hai ULID cùng thời điểm không được trùng nhau")
	}
}

func TestIsValidULIDRejectsInvalid(t *testing.T) {
	for _, s := range []string{"", "123", "01ARZ3NDEKTSV4RRFFQ69G5FA", "01ARZ3NDEKTSV4RRFFQ69G5FAV!", "01ARZ3NDEKTSV4RRFFQ69G5FAU", "01arz3ndektsv4rrffq69g5fav"} {
		if ids.IsValidULID(s) {
			t.Errorf("IsValidULID(%q) = true, muốn false", s)
		}
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Kinh Pháp Hoa":                "kinh-phap-hoa",
		"Đại Bát Niết Bàn":             "dai-bat-niet-ban",
		"  Tăng Chi Bộ -- Kinh  ":      "tang-chi-bo-kinh",
		"Lời chú: Om Ah Hum!":          "loi-chu-om-ah-hum",
		"Phẩm Phổ Môn (Quán Thế Âm)":   "pham-pho-mon-quan-the-am",
		"Đường đến an lạc — số 2":      "duong-den-an-lac-so-2",
		"ba-la-mật-đa":                 "ba-la-mat-da",
		"!!!":                          "",
		"   ":                          "",
		"Kinh  Pháp   Hoa":             "kinh-phap-hoa",
		"ơ ư ơ ư đ Đ":                  "o-u-o-u-d-d",
		"Lời Phật dạy trong Kinh Pháp": "loi-phat-day-trong-kinh-phap",
	}
	for in, want := range cases {
		if got := ids.Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, muốn %q", in, got, want)
		}
	}
}

func TestSlugifyMax100AndNoTrailingHyphen(t *testing.T) {
	input := strings.Repeat("Kinh Pháp Hoa ", 20)
	got := ids.Slugify(input)
	if len(got) > 100 {
		t.Fatalf("Slugify dài %d > 100: %q", len(got), got)
	}
	if strings.HasSuffix(got, "-") || strings.HasPrefix(got, "-") {
		t.Fatalf("Slugify không được bắt đầu/kết thúc bằng '-': %q", got)
	}
	if !ids.IsValidSlug(got) {
		t.Fatalf("Slugify tạo slug không hợp lệ: %q", got)
	}
	// Khi vị trí cắt rơi vào giữa "kinh-phap" không được để lại '-'.
	trimmed := ids.Slugify(strings.Repeat("a", 99) + " b")
	if len(trimmed) != 99 || strings.HasSuffix(trimmed, "-") {
		t.Fatalf("cắt 100 ký tự sai: len=%d %q", len(trimmed), trimmed)
	}
}

func TestIsValidSlug(t *testing.T) {
	valid := []string{"a", "kinh-phap-hoa", "kinh-2", "ba-la-mat-da", strings.Repeat("a", 100)}
	for _, s := range valid {
		if !ids.IsValidSlug(s) {
			t.Errorf("IsValidSlug(%q) = false, muốn true", s)
		}
	}
	invalid := []string{"", "Kinh-Phap-Hoa", "kinh_phap", "kinh--phap", "-kinh", "kinh-", "kinh phap", "kinh/abc", strings.Repeat("a", 101), "kinh-pháp"}
	for _, s := range invalid {
		if ids.IsValidSlug(s) {
			t.Errorf("IsValidSlug(%q) = true, muốn false", s)
		}
	}
}
