package search

import (
	"fmt"
	"strconv"
)

// Loại nội dung trên index tìm kiếm.
const (
	TypeKinh    = "kinh"
	TypeTruyen  = "truyen"
	TypeThanChu = "thanchu"
)

// Document là hợp đồng tài liệu tìm kiếm trên Meilisearch (ADR 0002/0008, research R-01).
// Một Đoạn Kinh/Truyện là một document; một Thần chú là một document.
type Document struct {
	ID           string   `json:"id"`
	Type         string   `json:"type"`
	ParentID     string   `json:"parentId"`
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	Context      string   `json:"context,omitempty"`
	Href         string   `json:"href"`
	HePhai       string   `json:"hePhai,omitempty"`
	BoID         string   `json:"boId,omitempty"`
	NhomKinhID   string   `json:"nhomKinhId,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	ChuDe        []string `json:"chuDe,omitempty"`
	LoaiChu      string   `json:"loaiChu,omitempty"`
	Slug         string   `json:"slug,omitempty"`
	Bo           string   `json:"bo,omitempty"`
	NhomKinh     []string `json:"nhomKinh,omitempty"`
	NhanSoKinh   string   `json:"nhanSoKinh,omitempty"`
	NhanSoPham   string   `json:"nhanSoPham,omitempty"`
	MucSlug      string   `json:"mucSlug,omitempty"`
	DoanID       string   `json:"doanId,omitempty"`
	DoanIndex    int      `json:"doanIndex"`
	SectionTitle string   `json:"sectionTitle,omitempty"`
	SectionKind  string   `json:"sectionKind,omitempty"`
	AnhBia       string   `json:"anhBia,omitempty"`
	Nguon        string   `json:"nguon,omitempty"`
}

// DocumentIDKinhDoan sinh id tài liệu cho một Đoạn của Kinh (ULID).
func DocumentIDKinhDoan(doanID string) string { return TypeKinh + "_" + doanID }

// DocumentIDTruyenDoan sinh id tài liệu cho một Đoạn của Truyện (ULID).
func DocumentIDTruyenDoan(doanID string) string { return TypeTruyen + "_" + doanID }

// ParentIDFor sinh parentId ổn định theo loại nội dung: kinh_<id>, truyen_<id>, thanchu_<id>.
func ParentIDFor(loaiNoiDung, noiDungID string) string {
	if noiDungID == "" {
		return ""
	}
	var prefix string
	switch loaiNoiDung {
	case "Kinh":
		prefix = TypeKinh
	case "Truyen":
		prefix = TypeTruyen
	case "ThanChu":
		prefix = TypeThanChu
	default:
		return ""
	}
	return prefix + "_" + noiDungID
}

// ParentFilter tạo biểu thức filter Meilisearch theo parentId.
func ParentFilter(parentID string) string {
	return "parentId = " + strconv.Quote(parentID)
}

// DocumentIDDoan sinh id tài liệu cho một Đoạn (ULID).
func DocumentIDDoan(doanID string) string { return "doan_" + doanID }

// DocumentIDThanChu sinh id tài liệu cho một Thần chú (ObjectId hex).
func DocumentIDThanChu(idHex string) string { return TypeThanChu + "_" + idHex }

// Validate kiểm tra tối thiểu hợp đồng document trước khi index.
func (d Document) Validate() error {
	if d.ID == "" || d.ParentID == "" || d.Type == "" || d.Title == "" {
		return fmt.Errorf("search: document thiếu trường bắt buộc (id/parentId/type/title)")
	}
	switch d.Type {
	case TypeKinh, TypeTruyen, TypeThanChu:
	default:
		return fmt.Errorf("search: type document không hợp lệ %q", d.Type)
	}
	return nil
}
