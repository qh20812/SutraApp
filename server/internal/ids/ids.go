package ids

import (
	cryptorand "crypto/rand"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/oklog/ulid/v2"
	"golang.org/x/text/unicode/norm"
)

var (
	ulidMu      sync.Mutex
	ulidEntropy = ulid.Monotonic(cryptorand.Reader, 0)

	ulidPattern = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{26}$`)
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

const MaxSlugLen = 100

// NewULID sinh ULID mới cho _id Đoạn (26 ký tự Crockford base32, uppercase).
func NewULID() (string, error) {
	return NewULIDAt(time.Now())
}

// NewULIDAt sinh ULID gắn timestamp chỉ định; entropy vẫn ngẫu nhiên và monotonic.
func NewULIDAt(t time.Time) (string, error) {
	ulidMu.Lock()
	defer ulidMu.Unlock()
	id, err := ulid.New(ulid.Timestamp(t), ulidEntropy)
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

// IsValidULID kiểm tra chuỗi đúng chuẩn ULID 26 ký tự Crockford uppercase.
func IsValidULID(s string) bool {
	if len(s) != 26 || !ulidPattern.MatchString(s) {
		return false
	}
	_, err := ulid.Parse(s)
	return err == nil
}

// IsValidSlug kiểm tra slug chữ thường không dấu, số và dấu gạch ngang đơn, tối đa 100 ký tự.
func IsValidSlug(s string) bool {
	if s == "" || len(s) > MaxSlugLen {
		return false
	}
	return slugPattern.MatchString(s)
}

// Slugify sinh slug từ tên tiếng Việt: bỏ dấu, đ→d, chữ thường, gạch ngang đơn, tối đa 100 ký tự.
func Slugify(input string) string {
	var b strings.Builder
	pendingDash := false
	flushDash := func() {
		if pendingDash && b.Len() > 0 {
			b.WriteByte('-')
		}
		pendingDash = false
	}

	for _, r := range input {
		if r == 'đ' || r == 'Đ' {
			r = 'd'
		}
		// Tách dấu tiếng Việt thành combining mark rồi bỏ.
		for _, d := range norm.NFD.String(string(r)) {
			if unicode.Is(unicode.Mn, d) {
				continue
			}
			d = unicode.ToLower(d)
			if (d >= 'a' && d <= 'z') || (d >= '0' && d <= '9') {
				flushDash()
				b.WriteRune(d)
			} else {
				pendingDash = true
			}
		}
	}

	out := strings.TrimRight(b.String(), "-")
	if len(out) > MaxSlugLen {
		out = strings.TrimRight(out[:MaxSlugLen], "-")
	}
	return out
}
