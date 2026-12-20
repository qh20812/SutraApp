package content

import (
	"fmt"
	"sort"
	"strings"
)

// Mẫu trình bày (data-model.md mauTrinhBay, ADR 0006).
const (
	MauDaiThua        = "DaiThua"
	MauNamTongKinhRoi = "NamTongKinhRoi"
	MauNamTongTieuBo  = "NamTongTieuBo"
)

// Loại mục con.
const (
	LoaiPham     = "Pham"
	LoaiTungPham = "TungPham"
	LoaiToanVan  = "ToanVan"
)

// KinhLabels là dữ liệu khối đầu đề cho một mục con của Kinh theo 3 mẫu.
type KinhLabels struct {
	Mau          string `json:"mau"`
	DongNho      string `json:"dongNho,omitempty"`
	TenKinh      string `json:"tenKinh"`
	TenPham      string `json:"tenPham,omitempty"`
	NhanSoPham   string `json:"nhanSoPham,omitempty"`
	NhanSoKinh   string `json:"nhanSoKinh,omitempty"`
	LoaiMucCon   string `json:"loaiMucCon,omitempty"`
	TieuDeMucCon string `json:"tieuDeMucCon,omitempty"`
}

// LabelInput là dữ liệu đầu vào để dựng nhãn hiển thị.
type LabelInput struct {
	MauTrinhBay     string
	TenKinh         string
	BoTen           string
	NhomKinhToTien  []string
	SoThuTuKinh     int
	NhanSoKinhGhiDe string
	LoaiMucCon      string
	TenPham         string
	SoThuTuMucCon   int
	NhanMucConGhiDe string
}

// KinhNumberEntry dùng cho việc đếm Nhãn số kinh mặc định.
type KinhNumberEntry struct {
	ID        string
	ThuTu     int
	TrangThai string
	DaXoa     bool
}

// KinhOrderNumber trả số thứ tự 1-based của Kinh đích trong tập Kinh chưa xoá
// (tính cả Nháp/Xuất bản/Lưu trữ) sắp theo thuTu rồi ID; 0 nếu không tìm thấy/đã xoá.
func KinhOrderNumber(entries []KinhNumberEntry, targetID string) int {
	active := make([]KinhNumberEntry, 0, len(entries))
	for _, e := range entries {
		if !e.DaXoa {
			active = append(active, e)
		}
	}
	sort.SliceStable(active, func(i, j int) bool {
		if active[i].ThuTu != active[j].ThuTu {
			return active[i].ThuTu < active[j].ThuTu
		}
		return active[i].ID < active[j].ID
	})
	for i, e := range active {
		if e.ID == targetID {
			return i + 1
		}
	}
	return 0
}

// BuildKinhLabels dựng khối đầu đề cho mẫu Đại thừa, Nam tông — Kinh rời, Nam tông — Tiểu Bộ.
func BuildKinhLabels(in LabelInput) KinhLabels {
	labels := KinhLabels{
		Mau:     in.MauTrinhBay,
		TenKinh: in.TenKinh,
	}
	override := strings.TrimSpace(in.NhanMucConGhiDe)

	switch in.MauTrinhBay {
	case MauDaiThua:
		labels.TenPham = in.TenPham
		labels.LoaiMucCon = in.LoaiMucCon
		labels.NhanSoPham = nhanMucConMacDinh(in.LoaiMucCon, in.SoThuTuMucCon)
		if in.LoaiMucCon == LoaiToanVan {
			labels.TenPham = ""
			labels.NhanSoPham = ""
		} else if override != "" {
			labels.NhanSoPham = override
		}
	case MauNamTongKinhRoi:
		parts := make([]string, 0, 1+len(in.NhomKinhToTien))
		if bo := strings.TrimSpace(in.BoTen); bo != "" {
			parts = append(parts, strings.ToUpper(bo))
		}
		for _, nhom := range in.NhomKinhToTien {
			if n := strings.TrimSpace(nhom); n != "" {
				parts = append(parts, strings.ToUpper(n))
			}
		}
		labels.DongNho = strings.Join(parts, " • ")

		if overrideKinh := strings.TrimSpace(in.NhanSoKinhGhiDe); overrideKinh != "" {
			labels.NhanSoKinh = overrideKinh
		} else if in.SoThuTuKinh > 0 {
			labels.NhanSoKinh = fmt.Sprintf("Kinh số %d", in.SoThuTuKinh)
		}

		labels.LoaiMucCon = in.LoaiMucCon
		if in.LoaiMucCon == LoaiToanVan {
			labels.TenPham = ""
			labels.NhanSoPham = ""
			labels.TieuDeMucCon = ""
			break
		}
		if override != "" {
			labels.TieuDeMucCon = override
		} else {
			labels.TieuDeMucCon = nhanMucConMacDinh(in.LoaiMucCon, in.SoThuTuMucCon)
		}
	case MauNamTongTieuBo:
		labels.DongNho = "TIỂU BỘ KINH"
		labels.TenPham = in.TenPham
		labels.LoaiMucCon = in.LoaiMucCon
		labels.NhanSoPham = nhanMucConMacDinh(in.LoaiMucCon, in.SoThuTuMucCon)
		if in.LoaiMucCon == LoaiToanVan {
			labels.TenPham = ""
			labels.NhanSoPham = ""
		} else if override != "" {
			labels.NhanSoPham = override
		}
	default:
		labels.TenPham = in.TenPham
		labels.LoaiMucCon = in.LoaiMucCon
		labels.NhanSoPham = nhanMucConMacDinh(in.LoaiMucCon, in.SoThuTuMucCon)
		if override != "" {
			labels.NhanSoPham = override
		}
	}
	return labels
}

func nhanMucConMacDinh(loai string, index int) string {
	if loai == LoaiTungPham {
		return NhanTungPhamMacDinh(index)
	}
	if loai == LoaiToanVan {
		return ""
	}
	return NhanSoPhamMacDinh(index)
}

func chuSo(n int) string {
	units := []string{"", "Một", "Hai", "Ba", "Bốn", "Năm", "Sáu", "Bảy", "Tám", "Chín"}
	if n <= 0 || n > 9 {
		return ""
	}
	return units[n]
}

// SoThanhChuVN đổi số nguyên 1..999 thành chữ tiếng Việt dạng Title Case
// (ví dụ 21 → "Hai Mươi Mốt", 101 → "Một Trăm Linh Một").
func SoThanhChuVN(n int) string {
	if n < 1 || n > 999 {
		return ""
	}
	parts := make([]string, 0, 5)

	hundreds := n / 100
	rem := n % 100
	if hundreds > 0 {
		parts = append(parts, chuSo(hundreds), "Trăm")
	}
	if rem == 0 {
		return strings.Join(parts, " ")
	}
	if hundreds > 0 && rem < 10 {
		parts = append(parts, "Linh", chuSo(rem))
		return strings.Join(parts, " ")
	}

	tens := rem / 10
	units := rem % 10
	switch {
	case tens == 1:
		parts = append(parts, "Mười")
		if units > 0 {
			parts = append(parts, donViSauMuoi(units, true))
		}
	case tens >= 2:
		parts = append(parts, chuSo(tens), "Mươi")
		if units > 0 {
			parts = append(parts, donViSauMuoi(units, false))
		}
	default:
		parts = append(parts, chuSo(units))
	}
	return strings.Join(parts, " ")
}

func donViSauMuoi(units int, sauMuoi10 bool) string {
	switch units {
	case 1:
		if sauMuoi10 {
			return "Một"
		}
		return "Mốt"
	case 4:
		if sauMuoi10 {
			return "Bốn"
		}
		return "Tư"
	case 5:
		return "Lăm"
	default:
		return chuSo(units)
	}
}

// NhanSoPhamMacDinh trả "Phẩm Thứ Nhất", "Phẩm Thứ Hai"… cho thứ tự 1-based.
func NhanSoPhamMacDinh(index int) string {
	words := SoThanhChuVN(index)
	if index == 1 {
		words = "Nhất"
	} else if index == 4 {
		words = "Tư"
	}
	if words == "" {
		return ""
	}
	return "Phẩm Thứ " + words
}

// NhanTungPhamMacDinh trả "TỤNG PHẨM I", "TỤNG PHẨM II"…
func NhanTungPhamMacDinh(index int) string {
	roman := LaMa(index)
	if roman == "" {
		return ""
	}
	return "TỤNG PHẨM " + roman
}

// LaMa đổi số dương sang số La Mã (1..3999).
func LaMa(n int) string {
	if n <= 0 || n >= 4000 {
		return ""
	}
	values := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	symbols := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var b strings.Builder
	for i, v := range values {
		for n >= v {
			b.WriteString(symbols[i])
			n -= v
		}
	}
	return b.String()
}
