package content_test

import (
	"testing"

	"sutraapp/server/internal/content"
)

func TestSoThanhChuVN(t *testing.T) {
	cases := map[int]string{
		1:   "Một",
		2:   "Hai",
		4:   "Bốn",
		5:   "Năm",
		10:  "Mười",
		11:  "Mười Một",
		14:  "Mười Bốn",
		15:  "Mười Lăm",
		19:  "Mười Chín",
		20:  "Hai Mươi",
		21:  "Hai Mươi Mốt",
		24:  "Hai Mươi Tư",
		25:  "Hai Mươi Lăm",
		29:  "Hai Mươi Chín",
		34:  "Ba Mươi Tư",
		100: "Một Trăm",
		101: "Một Trăm Linh Một",
		105: "Một Trăm Linh Năm",
		110: "Một Trăm Mười",
		111: "Một Trăm Mười Một",
		115: "Một Trăm Mười Lăm",
		121: "Một Trăm Hai Mươi Mốt",
		200: "Hai Trăm",
		255: "Hai Trăm Năm Mươi Lăm",
		500: "Năm Trăm",
	}
	for n, want := range cases {
		if got := content.SoThanhChuVN(n); got != want {
			t.Errorf("SoThanhChuVN(%d) = %q, muốn %q", n, got, want)
		}
	}
	if got := content.SoThanhChuVN(0); got != "" {
		t.Errorf("SoThanhChuVN(0) = %q, muốn rỗng", got)
	}
}

func TestNhanSoPhamVaTungPham(t *testing.T) {
	if got := content.NhanSoPhamMacDinh(1); got != "Phẩm Thứ Nhất" {
		t.Errorf("Phẩm 1 = %q", got)
	}
	if got := content.NhanSoPhamMacDinh(2); got != "Phẩm Thứ Hai" {
		t.Errorf("Phẩm 2 = %q", got)
	}
	if got := content.NhanSoPhamMacDinh(21); got != "Phẩm Thứ Hai Mươi Mốt" {
		t.Errorf("Phẩm 21 = %q", got)
	}
	if got := content.NhanSoPhamMacDinh(500); got != "Phẩm Thứ Năm Trăm" {
		t.Errorf("Phẩm 500 = %q", got)
	}
	if got := content.NhanSoPhamMacDinh(0); got != "" {
		t.Errorf("Phẩm 0 = %q, muốn rỗng", got)
	}

	roman := map[int]string{1: "I", 2: "II", 4: "IV", 9: "IX", 14: "XIV", 40: "XL", 90: "XC", 400: "CD", 500: "D"}
	for n, want := range roman {
		if got := content.LaMa(n); got != want {
			t.Errorf("LaMa(%d) = %q, muốn %q", n, got, want)
		}
		if got := content.NhanTungPhamMacDinh(n); got != "TỤNG PHẨM "+want {
			t.Errorf("Tụng phẩm %d = %q", n, got)
		}
	}
}

func TestBuildKinhLabelsDaiThua(t *testing.T) {
	got := content.BuildKinhLabels(content.LabelInput{
		MauTrinhBay:     content.MauDaiThua,
		TenKinh:         "Kinh Pháp Hoa",
		SoThuTuKinh:     3,
		TenPham:         "Phẩm Phổ Môn",
		SoThuTuMucCon:   2,
		LoaiMucCon:      content.LoaiPham,
		NhanSoKinhGhiDe: "9",
	})
	if got.Mau != content.MauDaiThua {
		t.Fatalf("Mau = %q", got.Mau)
	}
	if got.DongNho != "" {
		t.Errorf("Đại thừa DongNho = %q, muốn rỗng", got.DongNho)
	}
	if got.TenKinh != "Kinh Pháp Hoa" || got.TenPham != "Phẩm Phổ Môn" {
		t.Errorf("TenKinh/TenPham = %q/%q", got.TenKinh, got.TenPham)
	}
	if got.NhanSoPham != "Phẩm Thứ Hai" {
		t.Errorf("NhanSoPham = %q, muốn Phẩm Thứ Hai", got.NhanSoPham)
	}
	if got.NhanSoKinh != "" {
		t.Errorf("Đại thừa không hiển thị NhanSoKinh, được %q", got.NhanSoKinh)
	}

	override := content.BuildKinhLabels(content.LabelInput{
		MauTrinhBay:     content.MauDaiThua,
		TenKinh:         "Kinh Pháp Hoa",
		SoThuTuKinh:     1,
		TenPham:         "Phẩm Phổ Môn",
		SoThuTuMucCon:   1,
		LoaiMucCon:      content.LoaiPham,
		NhanMucConGhiDe: "Phẩm Mở Đầu",
	})
	if override.NhanSoPham != "Phẩm Mở Đầu" {
		t.Errorf("override NhanSoPham = %q", override.NhanSoPham)
	}

	// Đổi thứ tự Phẩm không làm đổi nhãn ghi đè.
	reordered := override
	in := content.LabelInput{
		MauTrinhBay:     content.MauDaiThua,
		TenKinh:         "Kinh Pháp Hoa",
		SoThuTuKinh:     1,
		TenPham:         "Phẩm Phổ Môn",
		SoThuTuMucCon:   7,
		LoaiMucCon:      content.LoaiPham,
		NhanMucConGhiDe: "Phẩm Mở Đầu",
	}
	reordered = content.BuildKinhLabels(in)
	if reordered.NhanSoPham != "Phẩm Mở Đầu" {
		t.Errorf("override phải giữ nguyên khi đổi thứ tự, được %q", reordered.NhanSoPham)
	}
}

func TestBuildKinhLabelsNamTongKinhRoi(t *testing.T) {
	got := content.BuildKinhLabels(content.LabelInput{
		MauTrinhBay:    content.MauNamTongKinhRoi,
		TenKinh:        "Kinh Đại Bát Niết Bàn",
		BoTen:          "Trung Bộ Kinh",
		NhomKinhToTien: []string{"Phần Căn Bản", "Phẩm Pháp Môn Căn Bản"},
		SoThuTuKinh:    10,
		SoThuTuMucCon:  2,
		LoaiMucCon:     content.LoaiTungPham,
		TenPham:        "Tụng phẩm Thứ Hai",
	})
	if got.Mau != content.MauNamTongKinhRoi {
		t.Fatalf("Mau = %q", got.Mau)
	}
	wantDongNho := "TRUNG BỘ KINH • PHẦN CĂN BẢN • PHẨM PHÁP MÔN CĂN BẢN"
	if got.DongNho != wantDongNho {
		t.Errorf("DongNho = %q, muốn %q", got.DongNho, wantDongNho)
	}
	if got.TenKinh != "Kinh Đại Bát Niết Bàn" {
		t.Errorf("TenKinh = %q", got.TenKinh)
	}
	if got.NhanSoKinh != "Kinh số 10" {
		t.Errorf("NhanSoKinh mặc định = %q, muốn Kinh số 10", got.NhanSoKinh)
	}
	if got.LoaiMucCon != content.LoaiTungPham || got.TieuDeMucCon != "TỤNG PHẨM II" {
		t.Errorf("mục con = loai %q tiêu đề %q", got.LoaiMucCon, got.TieuDeMucCon)
	}
	if got.TenPham != "" || got.NhanSoPham != "" {
		t.Errorf("mẫu Kinh rời không dùng TenPham/NhanSoPham: %q/%q", got.TenPham, got.NhanSoPham)
	}

	// Ghi đè Nhãn số kinh.
	overrideKinh := content.BuildKinhLabels(content.LabelInput{
		MauTrinhBay:     content.MauNamTongKinhRoi,
		TenKinh:         "Kinh Đại Bát Niết Bàn",
		BoTen:           "Trường Bộ Kinh",
		SoThuTuKinh:     10,
		NhanSoKinhGhiDe: "I",
		LoaiMucCon:      content.LoaiTungPham,
		SoThuTuMucCon:   1,
		TenPham:         "Tụng phẩm I",
	})
	if overrideKinh.NhanSoKinh != "I" {
		t.Errorf("override NhanSoKinh = %q", overrideKinh.NhanSoKinh)
	}
	if overrideKinh.DongNho != "TRƯỜNG BỘ KINH" {
		t.Errorf("trực tiếp dưới Bộ DongNho = %q", overrideKinh.DongNho)
	}
	if overrideKinh.TieuDeMucCon != "TỤNG PHẨM I" {
		t.Errorf("Tụng phẩm 1 = %q", overrideKinh.TieuDeMucCon)
	}

	// Ghi đè nhãn Tụng phẩm được giữ nguyên.
	overrideTung := content.BuildKinhLabels(content.LabelInput{
		MauTrinhBay:     content.MauNamTongKinhRoi,
		TenKinh:         "Kinh Đại Bát Niết Bàn",
		BoTen:           "Trường Bộ Kinh",
		SoThuTuKinh:     1,
		LoaiMucCon:      content.LoaiTungPham,
		SoThuTuMucCon:   5,
		TenPham:         "Tụng phẩm",
		NhanMucConGhiDe: "TỤNG PHẨM ĐẶC BIỆT",
	})
	if overrideTung.TieuDeMucCon != "TỤNG PHẨM ĐẶC BIỆT" {
		t.Errorf("override Tụng phẩm = %q", overrideTung.TieuDeMucCon)
	}

	// Toàn văn ẩn nhãn/tiêu đề.
	toanVan := content.BuildKinhLabels(content.LabelInput{
		MauTrinhBay: content.MauNamTongKinhRoi,
		TenKinh:     "Kinh Niệm Xứ",
		BoTen:       "Trung Bộ Kinh",
		SoThuTuKinh: 10,
		LoaiMucCon:  content.LoaiToanVan,
		TenPham:     "Toàn văn",
	})
	if toanVan.LoaiMucCon != content.LoaiToanVan || toanVan.TieuDeMucCon != "" || toanVan.TenPham != "" || toanVan.NhanSoPham != "" {
		t.Errorf("Toàn văn phải ẩn tiêu đề/nhãn: %+v", toanVan)
	}
}

func TestBuildKinhLabelsNamTongTieuBo(t *testing.T) {
	got := content.BuildKinhLabels(content.LabelInput{
		MauTrinhBay:   content.MauNamTongTieuBo,
		TenKinh:       "Kinh Pháp Cú",
		BoTen:         "Tiểu Bộ Kinh",
		SoThuTuKinh:   1,
		SoThuTuMucCon: 3,
		LoaiMucCon:    content.LoaiPham,
		TenPham:       "Phẩm Song Yếu",
	})
	if got.Mau != content.MauNamTongTieuBo {
		t.Fatalf("Mau = %q", got.Mau)
	}
	if got.DongNho != "TIỂU BỘ KINH" {
		t.Errorf("DongNho = %q, muốn TIỂU BỘ KINH", got.DongNho)
	}
	if got.TenKinh != "Kinh Pháp Cú" || got.TenPham != "Phẩm Song Yếu" || got.NhanSoPham != "Phẩm Thứ Ba" {
		t.Errorf("Tiểu Bộ labels sai: %+v", got)
	}
	if got.NhanSoKinh != "" {
		t.Errorf("Tiểu Bộ không dùng NhanSoKinh: %q", got.NhanSoKinh)
	}
}

func TestKinhOrderNumberCountsAllNonDeletedStatuses(t *testing.T) {
	entries := []content.KinhNumberEntry{
		{ID: "b", ThuTu: 2, TrangThai: "XuatBan", DaXoa: false},
		{ID: "a", ThuTu: 1, TrangThai: "Nhap", DaXoa: false},
		{ID: "deleted", ThuTu: 3, TrangThai: "XuatBan", DaXoa: true},
		{ID: "c", ThuTu: 4, TrangThai: "LuuTru", DaXoa: false},
		{ID: "d", ThuTu: 5, TrangThai: "Nhap", DaXoa: false},
	}
	if got := content.KinhOrderNumber(entries, "a"); got != 1 {
		t.Errorf("Nháp a = %d, muốn 1", got)
	}
	if got := content.KinhOrderNumber(entries, "b"); got != 2 {
		t.Errorf("Xuất bản b = %d, muốn 2", got)
	}
	if got := content.KinhOrderNumber(entries, "c"); got != 3 {
		t.Errorf("Lưu trữ c phải được đếm (bỏ qua bản xoá) = %d, muốn 3", got)
	}
	if got := content.KinhOrderNumber(entries, "d"); got != 4 {
		t.Errorf("Nháp d = %d, muốn 4", got)
	}
	if got := content.KinhOrderNumber(entries, "deleted"); got != 0 {
		t.Errorf("bản đã xoá = %d, muốn 0", got)
	}
	if got := content.KinhOrderNumber(entries, "missing"); got != 0 {
		t.Errorf("không tìm thấy = %d, muốn 0", got)
	}
}
