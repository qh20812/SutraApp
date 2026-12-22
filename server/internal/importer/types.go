package importer

// Định dạng tệp import.
const (
	DinhDangJSON     = "json"
	DinhDangMarkdown = "markdown"
)

// Loại nội dung trong tệp import (snake_case thân thiện với người nhập).
const (
	LoaiKinh    = "kinh"
	LoaiTruyen  = "truyen"
	LoaiThanChu = "than_chu"
)

// Hành động xử lý xung đột slug.
const (
	HanhDongTaoMoi  = "tao_moi"
	HanhDongCapNhat = "cap_nhat"
	HanhDongBoQua   = "bo_qua"
)

// Mã lỗi theo field/dòng trong tệp import (contracts/import-format.md).
const (
	MaRequiredField       = "REQUIRED_FIELD"
	MaInvalidType         = "INVALID_TYPE"
	MaInvalidEnum         = "INVALID_ENUM"
	MaInvalidSlug         = "INVALID_SLUG"
	MaInvalidULID         = "INVALID_ULID"
	MaUnknownBo           = "UNKNOWN_BO"
	MaUnknownChuDe        = "UNKNOWN_CHU_DE"
	MaUnknownKinh         = "UNKNOWN_KINH"
	MaInvalidMucCon       = "INVALID_MUC_CON"
	MaLimitExceeded       = "LIMIT_EXCEEDED"
	MaDuplicateSlugInFile = "DUPLICATE_SLUG_IN_FILE"
	MaHTMLNotAllowed      = "HTML_NOT_ALLOWED"
	MaValidationError     = "VALIDATION_ERROR"
	MaImportStalePreview  = "IMPORT_STALE_PREVIEW"
	MaImportValidation    = "IMPORT_VALIDATION_FAILED"
	MaImportConflict      = "IMPORT_CONFLICT_UNRESOLVED"
	MaImportPartial       = "IMPORT_PARTIAL_FAILURE"
)

// Giới hạn import (contracts/import-format.md).
const (
	MaxFileBytes         = 5 * 1024 * 1024
	MaxItemsJSON         = 1000
	MaxMucConPerKinh     = 500
	MaxDoanPerMucCon     = 5000
	MaxDoanPerTruyen     = 500
	MaxDoanChars         = 20000
	MaxTruyenChars       = 200000
	MaxThanChuFieldChars = 20000
	MaxSoLanGoiY         = 100000
)

// ParseError là một lỗi theo bản ghi/dòng trong tệp import.
type ParseError struct {
	ThuTu     int    `json:"thuTu"`
	Line      int    `json:"line,omitempty"`
	DuongDan  string `json:"duongDan"`
	Ma        string `json:"ma"`
	ThongDiep string `json:"thongDiep"`
}

// NhomKinhInput là một cấp Nhóm kinh (chỉ Bộ Nam tông — Kinh rời).
type NhomKinhInput struct {
	Ten  string `json:"ten"`
	Slug string `json:"slug,omitempty"`
}

// DoanInput là một Đoạn trong tệp import.
type DoanInput struct {
	ID      string `json:"id,omitempty"`
	NoiDung string `json:"noiDung"`
}

// MucConInput là một Phẩm/Tụng phẩm/Toàn văn trong tệp import.
type MucConInput struct {
	ID        string      `json:"id,omitempty"`
	Loai      string      `json:"loai"`
	Ten       string      `json:"ten"`
	NhanGhiDe string      `json:"nhanGhiDe,omitempty"`
	Slug      string      `json:"slug,omitempty"`
	ThuTu     int         `json:"thuTu"`
	Doan      []DoanInput `json:"doan"`
}

// Item là một bản ghi đã chuẩn hoá (enum nội bộ), chưa kiểm tra DB.
type Item struct {
	ThuTu          int
	Line           int
	ID             string
	Slug           string
	Ten            string
	Bo             string
	NhomKinh       []NhomKinhInput
	NhanSoKinh     string
	MucCons        []MucConInput
	NguonTrichDan  string
	ChuDe          []string
	LoaiChu        string
	LoiChu         string
	YNghiaCongDung string
	CachTung       string
	SoLanGoiY      int
	Nguon          string
	KinhLienQuan   string
	Tag            []string
	AnhBia         string
	TrangThai      string
	Doan           []DoanInput
}

// Document là kết quả phân tích cú pháp tệp import (không chạm DB).
type Document struct {
	DinhDang    string
	LoaiNoiDung string
	Items       []Item
	Loi         []ParseError
}

func (d *Document) add(thuTu, line int, path, ma, msg string) {
	d.Loi = append(d.Loi, ParseError{
		ThuTu:     thuTu,
		Line:      line,
		DuongDan:  path,
		Ma:        ma,
		ThongDiep: msg,
	})
}
