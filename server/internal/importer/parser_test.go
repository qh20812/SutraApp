package importer

import (
	"encoding/json"
	"strings"
	"testing"
)

func hasLoi(doc Document, ma, duongDan string) bool {
	for _, l := range doc.Loi {
		if l.Ma == ma && (duongDan == "" || l.DuongDan == duongDan) {
			return true
		}
	}
	return false
}

func loaiCodes(doc Document) []string {
	out := make([]string, 0, len(doc.Loi))
	for _, l := range doc.Loi {
		out = append(out, l.Ma)
	}
	return out
}

const sampleKinhJSON = `{
  "schemaVersion": 1,
  "loaiNoiDung": "kinh",
  "items": [
    {
      "slug": "kinh-dia-tang",
      "ten": "Kinh Địa Tạng Bồ Tát Bổn Nguyện",
      "bo": "kinh-dai-thua",
      "nhanSoKinh": "Kinh số 10",
      "tag": ["bat-nha", "tung-hang-ngay"],
      "anhBia": "/media/anh-bia/mau-01.jpg",
      "trangThai": "nhap",
      "thuTu": 1,
      "mucCons": [
        {
          "loai": "pham",
          "ten": "Thần Thông Trên Cung Trời Đao Lợi",
          "nhanGhiDe": "Phẩm Thứ Nhất",
          "slug": "than-thong-tren-cung-troi-dao-loi",
          "thuTu": 1,
          "doan": [
            {"id": "01JQ8Z3K4M5N6P7Q8R9S0T1V2W", "noiDung": "Đoạn mở đầu **quan trọng**."},
            {"noiDung": "Đoạn mới, server sinh ULID."}
          ]
        }
      ]
    }
  ]
}`

func TestParseJSONKinhValid(t *testing.T) {
	doc := Parse([]byte(sampleKinhJSON), "")
	if len(doc.Loi) != 0 {
		t.Fatalf("không mong đợi lỗi, got %+v", doc.Loi)
	}
	if doc.DinhDang != DinhDangJSON || doc.LoaiNoiDung != LoaiKinh {
		t.Fatalf("dinhDang/loaiNoiDung sai: %+v", doc)
	}
	if len(doc.Items) != 1 {
		t.Fatalf("mong đợi 1 item, got %d", len(doc.Items))
	}
	it := doc.Items[0]
	if it.Slug != "kinh-dia-tang" || it.Ten != "Kinh Địa Tạng Bồ Tát Bổn Nguyện" || it.Bo != "kinh-dai-thua" {
		t.Fatalf("item parse sai: %+v", it)
	}
	if it.TrangThai != "Nhap" || it.ThuTu != 1 || it.NhanSoKinh != "Kinh số 10" {
		t.Fatalf("common field sai: %+v", it)
	}
	if len(it.Tag) != 2 || it.Tag[0] != "bat-nha" {
		t.Fatalf("tag sai: %+v", it.Tag)
	}
	if len(it.MucCons) != 1 {
		t.Fatalf("mucCons sai: %+v", it.MucCons)
	}
	mc := it.MucCons[0]
	if mc.Loai != "Pham" || mc.Ten != "Thần Thông Trên Cung Trời Đao Lợi" || mc.NhanGhiDe != "Phẩm Thứ Nhất" {
		t.Fatalf("mucCon sai: %+v", mc)
	}
	if len(mc.Doan) != 2 || mc.Doan[0].ID != "01JQ8Z3K4M5N6P7Q8R9S0T1V2W" || mc.Doan[1].ID != "" {
		t.Fatalf("doan sai: %+v", mc.Doan)
	}
}

func TestParseJSONFormLoaiFallback(t *testing.T) {
	body := strings.Replace(sampleKinhJSON, `"loaiNoiDung": "kinh",`, "", 1)
	doc := Parse([]byte(body), "kinh")
	if len(doc.Loi) != 0 {
		t.Fatalf("form loaiNoiDung phải bù được: %+v", doc.Loi)
	}
	if doc.LoaiNoiDung != LoaiKinh {
		t.Fatalf("loaiNoiDung = %q", doc.LoaiNoiDung)
	}
	// Khác loại giữa form và tệp → lỗi.
	doc2 := Parse([]byte(sampleKinhJSON), "truyen")
	if !hasLoi(doc2, "VALIDATION_ERROR", "loaiNoiDung") {
		t.Fatalf("mong đợi lỗi loaiNoiDung khác form, got %+v", doc2.Loi)
	}
}

func TestParseJSONSchemaAndLimits(t *testing.T) {
	cases := []struct {
		name string
		body string
		ma   string
		path string
	}{
		{
			name: "thiếu schemaVersion",
			body: `{"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P"}]}]}`,
			ma:   "REQUIRED_FIELD", path: "schemaVersion",
		},
		{
			name: "schemaVersion sai kiểu",
			body: `{"schemaVersion":"1","loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P"}]}]}`,
			ma:   "INVALID_TYPE", path: "schemaVersion",
		},
		{
			name: "schemaVersion không hỗ trợ",
			body: `{"schemaVersion":2,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P"}]}]}`,
			ma:   "INVALID_ENUM", path: "schemaVersion",
		},
		{
			name: "thiếu loaiNoiDung",
			body: `{"schemaVersion":1,"items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P"}]}]}`,
			ma:   "REQUIRED_FIELD", path: "loaiNoiDung",
		},
		{
			name: "loaiNoiDung lạ",
			body: `{"schemaVersion":1,"loaiNoiDung":"phap","items":[{"ten":"A"}]}`,
			ma:   "INVALID_ENUM", path: "loaiNoiDung",
		},
		{
			name: "items không phải mảng",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":{"ten":"A"}}`,
			ma:   "INVALID_TYPE", path: "items",
		},
		{
			name: "items rỗng",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[]}`,
			ma:   "VALIDATION_ERROR", path: "items",
		},
		{
			name: "thiếu ten",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"bo":"b","mucCons":[{"loai":"pham","ten":"P"}]}]}`,
			ma:   "REQUIRED_FIELD", path: "items[0].ten",
		},
		{
			name: "slug sai",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","slug":"Kinh Sai","bo":"b","mucCons":[{"loai":"pham","ten":"P"}]}]}`,
			ma:   "INVALID_SLUG", path: "items[0].slug",
		},
		{
			name: "thuTu sai kiểu",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","thuTu":"1","mucCons":[{"loai":"pham","ten":"P"}]}]}`,
			ma:   "INVALID_TYPE", path: "items[0].thuTu",
		},
		{
			name: "trangThai lạ",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","trangThai":"xong","mucCons":[{"loai":"pham","ten":"P"}]}]}`,
			ma:   "INVALID_ENUM", path: "items[0].trangThai",
		},
		{
			name: "mucCon loai lạ",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"chuong","ten":"P"}]}]}`,
			ma:   "INVALID_ENUM", path: "items[0].mucCons[0].loai",
		},
		{
			name: "mucCon thiếu ten",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham"}]}]}`,
			ma:   "REQUIRED_FIELD", path: "items[0].mucCons[0].ten",
		},
		{
			name: "trộn pham và tung_pham",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P"},{"loai":"tung_pham","ten":"T"}]}]}`,
			ma:   "INVALID_MUC_CON", path: "items[0].mucCons",
		},
		{
			name: "toan_van đi cùng tung_pham",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"toan_van","ten":"Toàn văn"},{"loai":"tung_pham","ten":"T"}]}]}`,
			ma:   "INVALID_MUC_CON", path: "items[0].mucCons",
		},
		{
			name: "toan_van có slug",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"toan_van","ten":"Toàn văn","slug":"toan-van"}]}]}`,
			ma:   "INVALID_MUC_CON", path: "items[0].mucCons[0].slug",
		},
		{
			name: "mucCon thiếu id đúng hex",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"id":"xyz","loai":"pham","ten":"P"}]}]}`,
			ma:   "VALIDATION_ERROR", path: "items[0].mucCons[0].id",
		},
		{
			name: "doan id không phải ULID",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P","doan":[{"id":"abc","noiDung":"x"}]}]}]}`,
			ma:   "INVALID_ULID", path: "items[0].mucCons[0].doan[0].id",
		},
		{
			name: "doan thiếu noiDung",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P","doan":[{}]}]}]}`,
			ma:   "REQUIRED_FIELD", path: "items[0].mucCons[0].doan[0].noiDung",
		},
		{
			name: "trùng slug trong tệp",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","slug":"trung","bo":"b","mucCons":[{"loai":"pham","ten":"P"}]},{"ten":"B","slug":"trung","bo":"b","mucCons":[{"loai":"pham","ten":"Q"}]}]}`,
			ma:   "DUPLICATE_SLUG_IN_FILE", path: "items[1].slug",
		},
		{
			name: "trùng slug mục con trong Kinh",
			body: `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P","slug":"trung"},{"loai":"pham","ten":"Q","slug":"trung"}]}]}`,
			ma:   "INVALID_MUC_CON", path: "items[0].mucCons[1].slug",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := Parse([]byte(tc.body), "")
			if !hasLoi(doc, tc.ma, tc.path) {
				t.Fatalf("mong đợi lỗi %s tại %s, got %+v", tc.ma, tc.path, doc.Loi)
			}
		})
	}
}

func TestParseJSONItemLimits(t *testing.T) {
	items := make([]map[string]any, 0, 1001)
	for i := 0; i < 1001; i++ {
		items = append(items, map[string]any{
			"ten": "A", "slug": "kinh-" + strings.Repeat("a", 1) + "-" + jsonNumber(i),
			"bo": "b", "mucCons": []map[string]any{{"loai": "pham", "ten": "P"}},
		})
	}
	body, _ := json.Marshal(map[string]any{"schemaVersion": 1, "loaiNoiDung": "kinh", "items": items})
	doc := Parse(body, "")
	if !hasLoi(doc, "LIMIT_EXCEEDED", "items") {
		t.Fatalf("mong đợi LIMIT_EXCEEDED items, got %v", loaiCodes(doc))
	}

	long := strings.Repeat("a", 20001)
	body2, _ := json.Marshal(map[string]any{
		"schemaVersion": 1, "loaiNoiDung": "kinh",
		"items": []map[string]any{{
			"ten": "A", "bo": "b",
			"mucCons": []map[string]any{{"loai": "pham", "ten": "P", "doan": []map[string]any{{"noiDung": long}}}},
		}},
	})
	doc2 := Parse(body2, "")
	if !hasLoi(doc2, "LIMIT_EXCEEDED", "items[0].mucCons[0].doan[0].noiDung") {
		t.Fatalf("mong đợi LIMIT_EXCEEDED Đoạn, got %+v", doc2.Loi)
	}

	mucs := make([]map[string]any, 0, 501)
	for i := 0; i < 501; i++ {
		mucs = append(mucs, map[string]any{"loai": "pham", "ten": "P"})
	}
	body3, _ := json.Marshal(map[string]any{
		"schemaVersion": 1, "loaiNoiDung": "kinh",
		"items": []map[string]any{{"ten": "A", "bo": "b", "mucCons": mucs}},
	})
	doc3 := Parse(body3, "")
	if !hasLoi(doc3, "LIMIT_EXCEEDED", "items[0].mucCons") {
		t.Fatalf("mong đợi LIMIT_EXCEEDED mucCons, got %+v", doc3.Loi)
	}
}

func jsonNumber(i int) string {
	if i == 0 {
		return "0"
	}
	var digits []byte
	for n := i; n > 0; n /= 10 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
	}
	return string(digits)
}

func TestParseJSONHTMLEscapeAndTypes(t *testing.T) {
	body := `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P","doan":[{"noiDung":"Chữ <b>đậm</b> trái phép"}]}]}]}`
	doc := Parse([]byte(body), "")
	if !hasLoi(doc, "HTML_NOT_ALLOWED", "items[0].mucCons[0].doan[0].noiDung") {
		t.Fatalf("mong đợi HTML_NOT_ALLOWED, got %+v", doc.Loi)
	}
	if doc.Loi[0].ThuTu != 0 {
		t.Fatalf("ThuTu lỗi = %d, muốn 0", doc.Loi[0].ThuTu)
	}

	// Dấu < đơn thuần không phải thẻ HTML thì được phép.
	okBody := `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"ten":"A","bo":"b","mucCons":[{"loai":"pham","ten":"P","doan":[{"noiDung":"1 < 2 và 3 > 2"}]}]}]}`
	if doc2 := Parse([]byte(okBody), ""); len(doc2.Loi) != 0 {
		t.Fatalf("không nên báo HTML cho phép so sánh: %+v", doc2.Loi)
	}

	badJSON := `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[}`
	if doc3 := Parse([]byte(badJSON), ""); !hasLoi(doc3, "VALIDATION_ERROR", "") {
		t.Fatalf("mong đợi VALIDATION_ERROR JSON hỏng, got %+v", doc3.Loi)
	}
}

const sampleTruyenJSON = `{
  "schemaVersion": 1,
  "loaiNoiDung": "truyen",
  "items": [
    {
      "slug": "chuyen-nguoi-an-thit-cho",
      "ten": "Chuyện người ăn thịt chó",
      "nguonTrichDan": "Nguồn: nội dung mẫu tự soạn",
      "chuDe": ["nhan-qua"],
      "anhBia": "/media/anh-bia/mau-truyen.jpg",
      "trangThai": "nhap",
      "thuTu": 1,
      "doan": [
        {"noiDung": "Đoạn mở đầu..."},
        {"noiDung": "Đoạn tiếp theo..."}
      ]
    }
  ]
}`

func TestParseJSONTruyenValidAndRules(t *testing.T) {
	doc := Parse([]byte(sampleTruyenJSON), "")
	if len(doc.Loi) != 0 {
		t.Fatalf("truyện hợp lệ báo lỗi: %+v", doc.Loi)
	}
	it := doc.Items[0]
	if len(it.Doan) != 2 || len(it.ChuDe) != 1 || it.ChuDe[0] != "nhan-qua" || it.NguonTrichDan == "" {
		t.Fatalf("truyện parse sai: %+v", it)
	}

	for _, field := range []string{`"tag":["a"]`, `"bo":"b"`, `"hePhai":"DaiThua"`, `"mucCons":[]`} {
		body := strings.Replace(sampleTruyenJSON, `"nguonTrichDan"`, field+`,"nguonTrichDan"`, 1)
		d := Parse([]byte(body), "")
		if len(d.Loi) == 0 {
			t.Fatalf("trường %s phải bị từ chối với Truyện", field)
		}
		for _, l := range d.Loi {
			if l.Ma != "VALIDATION_ERROR" && l.Ma != "INVALID_TYPE" && l.Ma != "REQUIRED_FIELD" {
				t.Fatalf("mã lỗi không phù hợp cho %s: %+v", field, l)
			}
		}
	}

	noDoan := strings.Replace(sampleTruyenJSON, `"doan": [
        {"noiDung": "Đoạn mở đầu..."},
        {"noiDung": "Đoạn tiếp theo..."}
      ]`, `"doan": []`, 1)
	if d := Parse([]byte(noDoan), ""); !hasLoi(d, "REQUIRED_FIELD", "items[0].doan") {
		t.Fatalf("mong đợi REQUIRED_FIELD doan, got %+v", d.Loi)
	}

	// Đoạn > 20000 ký tự.
	long := strings.Repeat("b", 20001)
	over, _ := json.Marshal(map[string]any{
		"schemaVersion": 1, "loaiNoiDung": "truyen",
		"items": []map[string]any{{
			"ten": "T", "doan": []map[string]any{{"noiDung": long}},
		}},
	})
	if d := Parse(over, ""); !hasLoi(d, "LIMIT_EXCEEDED", "items[0].doan[0].noiDung") {
		t.Fatalf("mong đợi LIMIT_EXCEEDED Đoạn truyện, got %+v", d.Loi)
	}

	// Tổng ký tự vượt 200.000 với 11 Đoạn x 20.000.
	doans := make([]map[string]any, 0, 11)
	for i := 0; i < 11; i++ {
		doans = append(doans, map[string]any{"noiDung": long[:20000]})
	}
	overTotal, _ := json.Marshal(map[string]any{
		"schemaVersion": 1, "loaiNoiDung": "truyen",
		"items": []map[string]any{{"ten": "T", "doan": doans}},
	})
	if d := Parse(overTotal, ""); !hasLoi(d, "LIMIT_EXCEEDED", "items[0].doan") {
		t.Fatalf("mong đợi LIMIT_EXCEEDED tổng Đoạn truyện, got %+v", d.Loi)
	}
}

const sampleThanChuJSON = `{
  "schemaVersion": 1,
  "loaiNoiDung": "than_chu",
  "items": [
    {
      "slug": "chu-dai-bi",
      "ten": "Chú Đại Bi",
      "loaiChu": "than_chu",
      "loiChu": "Nam mô a di đa bà dạ...\nNam mô a di đa bà dạ...",
      "yNghiaCongDung": "Nội dung mẫu về ý nghĩa...",
      "cachTung": "Tụng 21 lần hoặc 108 lần mỗi ngày...",
      "soLanGoiY": 21,
      "nguon": "Nội dung mẫu tự soạn",
      "kinhLienQuan": "kinh-dai-thua-mau",
      "tag": ["tri-tung-hang-ngay"],
      "anhBia": "/media/anh-bia/mau-than-chu.jpg",
      "trangThai": "nhap",
      "thuTu": 1
    }
  ]
}`

func TestParseJSONThanChuValidAndRules(t *testing.T) {
	doc := Parse([]byte(sampleThanChuJSON), "")
	if len(doc.Loi) != 0 {
		t.Fatalf("thần chú hợp lệ báo lỗi: %+v", doc.Loi)
	}
	it := doc.Items[0]
	if it.LoaiChu != "ThanChu" || it.SoLanGoiY != 21 || it.KinhLienQuan != "kinh-dai-thua-mau" || !strings.Contains(it.LoiChu, "\n") {
		t.Fatalf("thần chú parse sai: %+v", it)
	}

	for _, tc := range []struct {
		name string
		body string
		ma   string
		path string
	}{
		{
			name: "thiếu loiChu",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"ten":"A","soLanGoiY":21}]}`,
			ma:   "REQUIRED_FIELD", path: "items[0].loiChu",
		},
		{
			name: "thiếu soLanGoiY",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"ten":"A","loiChu":"x"}]}`,
			ma:   "REQUIRED_FIELD", path: "items[0].soLanGoiY",
		},
		{
			name: "soLanGoiY 0",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"ten":"A","loiChu":"x","soLanGoiY":0}]}`,
			ma:   "VALIDATION_ERROR", path: "items[0].soLanGoiY",
		},
		{
			name: "soLanGoiY sai kiểu",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"ten":"A","loiChu":"x","soLanGoiY":"21"}]}`,
			ma:   "INVALID_TYPE", path: "items[0].soLanGoiY",
		},
		{
			name: "loaiChu lạ",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"ten":"A","loiChu":"x","soLanGoiY":1,"loaiChu":"mantra"}]}`,
			ma:   "INVALID_ENUM", path: "items[0].loaiChu",
		},
		{
			name: "có doan",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"ten":"A","loiChu":"x","soLanGoiY":1,"doan":[{"noiDung":"x"}]}]}`,
			ma:   "VALIDATION_ERROR", path: "items[0].doan",
		},
		{
			name: "có chuDe",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"ten":"A","loiChu":"x","soLanGoiY":1,"chuDe":["a"]}]}`,
			ma:   "VALIDATION_ERROR", path: "items[0].chuDe",
		},
		{
			name: "có mucCons",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"ten":"A","loiChu":"x","soLanGoiY":1,"mucCons":[]}]}`,
			ma:   "VALIDATION_ERROR", path: "items[0].mucCons",
		},
		{
			name: "HTML trong loiChu",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"ten":"A","loiChu":"<script>x</script>","soLanGoiY":1}]}`,
			ma:   "HTML_NOT_ALLOWED", path: "items[0].loiChu",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := Parse([]byte(tc.body), "")
			if !hasLoi(d, tc.ma, tc.path) {
				t.Fatalf("mong đợi %s tại %s, got %+v", tc.ma, tc.path, d.Loi)
			}
		})
	}
}

const sampleMDKinh = `---
loaiNoiDung: kinh
ten: Kinh Pháp Hoa (trích mẫu)
slug: kinh-phap-hoa-mau
bo: kinh-dai-thua
tag: [bat-nha]
trangThai: nhap
thuTu: 1
---

## Phẩm Thứ Nhất: Phương Tiện

Đoạn mở đầu của phẩm...

Đoạn thứ hai của phẩm...

## Phẩm Thứ Hai: Phương Tiện

Đoạn của phẩm hai.
`

func TestParseMarkdownKinh(t *testing.T) {
	doc := Parse([]byte(sampleMDKinh), "")
	if len(doc.Loi) != 0 {
		t.Fatalf("markdown Kinh hợp lệ báo lỗi: %+v", doc.Loi)
	}
	if doc.DinhDang != DinhDangMarkdown || doc.LoaiNoiDung != LoaiKinh || len(doc.Items) != 1 {
		t.Fatalf("document sai: %+v", doc)
	}
	it := doc.Items[0]
	if it.Ten != "Kinh Pháp Hoa (trích mẫu)" || it.Slug != "kinh-phap-hoa-mau" || it.Bo != "kinh-dai-thua" {
		t.Fatalf("item sai: %+v", it)
	}
	if len(it.Tag) != 1 || it.Tag[0] != "bat-nha" || it.TrangThai != "Nhap" || it.ThuTu != 1 {
		t.Fatalf("common field sai: %+v", it)
	}
	if len(it.MucCons) != 2 {
		t.Fatalf("mong đợi 2 mục con, got %+v", it.MucCons)
	}
	if it.MucCons[0].Ten != "Phẩm Thứ Nhất: Phương Tiện" || it.MucCons[0].ThuTu != 1 || len(it.MucCons[0].Doan) != 2 {
		t.Fatalf("mục con 0 sai: %+v", it.MucCons[0])
	}
	if it.MucCons[1].Ten != "Phẩm Thứ Hai: Phương Tiện" || len(it.MucCons[1].Doan) != 1 {
		t.Fatalf("mục con 1 sai: %+v", it.MucCons[1])
	}
	if it.MucCons[0].Loai != "" {
		t.Fatalf("Markdown Kinh phải để service gán loại theo Bộ, got %q", it.MucCons[0].Loai)
	}
}

func TestParseMarkdownKinhToanVan(t *testing.T) {
	md := `---
loaiNoiDung: kinh
ten: Kinh Ví Dụ
slug: kinh-vi-du
bo: trung-bo-kinh
nhomKinh: Phần Căn Bản / Phẩm Pháp Môn Căn Bản
mucCon: toan_van
---

Đoạn một
dòng hai.

Đoạn hai.
`
	doc := Parse([]byte(md), "")
	if len(doc.Loi) != 0 {
		t.Fatalf("toàn văn hợp lệ báo lỗi: %+v", doc.Loi)
	}
	it := doc.Items[0]
	if len(it.NhomKinh) != 2 || it.NhomKinh[0].Ten != "Phần Căn Bản" || it.NhomKinh[1].Ten != "Phẩm Pháp Môn Căn Bản" {
		t.Fatalf("nhomKinh parse sai: %+v", it.NhomKinh)
	}
	if len(it.MucCons) != 1 || it.MucCons[0].Loai != "ToanVan" || len(it.MucCons[0].Doan) != 2 {
		t.Fatalf("mucCons toàn văn sai: %+v", it.MucCons)
	}
	if !strings.Contains(it.MucCons[0].Doan[0].NoiDung, "\n") {
		t.Fatalf("Đoạn phải giữ xuống dòng trong cùng đoạn: %q", it.MucCons[0].Doan[0].NoiDung)
	}

	// Toàn văn nhưng có tiêu đề ## → lỗi.
	bad := strings.Replace(md, "Đoạn hai.", "## Phẩm\n\nĐoạn hai.", 1)
	d := Parse([]byte(bad), "")
	if !hasLoi(d, "INVALID_MUC_CON", "") {
		t.Fatalf("mong đợi INVALID_MUC_CON khi toàn văn có ##, got %+v", d.Loi)
	}
}

func TestParseMarkdownHTMLAndSlugAndLimits(t *testing.T) {
	md := strings.Replace(sampleMDKinh, "Đoạn mở đầu của phẩm...", "Chữ <b>đậm</b> trái phép", 1)
	d := Parse([]byte(md), "")
	if !hasLoi(d, "HTML_NOT_ALLOWED", "") {
		t.Fatalf("mong đợi HTML_NOT_ALLOWED, got %+v", d.Loi)
	}
	foundLine := false
	for _, l := range d.Loi {
		if l.Ma == "HTML_NOT_ALLOWED" && l.Line > 0 {
			foundLine = true
		}
	}
	if !foundLine {
		t.Fatalf("lỗi HTML markdown cần có số dòng, got %+v", d.Loi)
	}

	// Nội dung trước ## đầu tiên → lỗi.
	pre := strings.Replace(sampleMDKinh, "## Phẩm Thứ Nhất", "Mở đầu lạc\n\n## Phẩm Thứ Nhất", 1)
	if dp := Parse([]byte(pre), ""); !hasLoi(dp, "INVALID_MUC_CON", "") {
		t.Fatalf("mong đợi INVALID_MUC_CON cho nội dung trước ##, got %+v", dp.Loi)
	}

	// Slug sai trong front matter.
	badSlug := strings.Replace(sampleMDKinh, "slug: kinh-phap-hoa-mau", "slug: Kinh Sai", 1)
	if ds := Parse([]byte(badSlug), ""); !hasLoi(ds, "INVALID_SLUG", "slug") {
		t.Fatalf("mong đợi INVALID_SLUG front matter, got %+v", ds.Loi)
	}

	// Đoạn Markdown quá dài.
	longMD := strings.Replace(sampleMDKinh, "Đoạn mở đầu của phẩm...", strings.Repeat("a", 20001), 1)
	if dl := Parse([]byte(longMD), ""); !hasLoi(dl, "LIMIT_EXCEEDED", "") {
		t.Fatalf("mong đợi LIMIT_EXCEEDED, got %+v", dl.Loi)
	}
}

func TestParseMarkdownTruyen(t *testing.T) {
	md := `---
loaiNoiDung: truyen
ten: Chuyện người ăn thịt chó
slug: chuyen-nguoi-an-thit-cho
nguonTrichDan: Nội dung mẫu tự soạn
chuDe: [nhan-qua]
trangThai: nhap
thuTu: 1
---

Đoạn mở đầu...

Đoạn tiếp theo...
`
	doc := Parse([]byte(md), "")
	if len(doc.Loi) != 0 {
		t.Fatalf("markdown Truyện hợp lệ báo lỗi: %+v", doc.Loi)
	}
	it := doc.Items[0]
	if it.Ten != "Chuyện người ăn thịt chó" || len(it.Doan) != 2 || len(it.ChuDe) != 1 || it.ChuDe[0] != "nhan-qua" {
		t.Fatalf("Truyện markdown sai: %+v", it)
	}

	withHeading := strings.Replace(md, "Đoạn tiếp theo...", "## Phẩm\n\nĐoạn tiếp theo...", 1)
	if d := Parse([]byte(withHeading), ""); !hasLoi(d, "INVALID_MUC_CON", "") {
		t.Fatalf("mong đợi INVALID_MUC_CON khi Truyện có ##, got %+v", d.Loi)
	}

	withTag := strings.Replace(md, "chuDe: [nhan-qua]", "chuDe: [nhan-qua]\ntag: [a]", 1)
	if d := Parse([]byte(withTag), ""); !hasLoi(d, "VALIDATION_ERROR", "tag") {
		t.Fatalf("mong đợi VALIDATION_ERROR tag cho Truyện, got %+v", d.Loi)
	}
}

func TestParseMarkdownThanChu(t *testing.T) {
	md := `---
loaiNoiDung: than_chu
ten: Chú Đại Bi
slug: chu-dai-bi
loaiChu: than_chu
soLanGoiY: 21
nguon: Nội dung mẫu tự soạn
tag: [tri-tung-hang-ngay]
trangThai: nhap
thuTu: 1
---

## Lời chú

Nam mô a di đa bà dạ...
Nam mô a di đa bà dạ...

## Ý nghĩa/công dụng

Nội dung mẫu...

## Cách tụng

Tụng 21 lần hoặc 108 lần...
`
	doc := Parse([]byte(md), "")
	if len(doc.Loi) != 0 {
		t.Fatalf("markdown Thần chú hợp lệ báo lỗi: %+v", doc.Loi)
	}
	it := doc.Items[0]
	if it.LoaiChu != "ThanChu" || it.SoLanGoiY != 21 || it.LoiChu != "Nam mô a di đa bà dạ...\nNam mô a di đa bà dạ..." {
		t.Fatalf("Thần chú parse sai: %+v", it)
	}
	if it.YNghiaCongDung != "Nội dung mẫu..." || it.CachTung != "Tụng 21 lần hoặc 108 lần..." {
		t.Fatalf("mục Thần chú sai: %+v", it)
	}

	missingLoiChu := strings.Replace(md, "## Lời chú", "## Lời lạ", 1)
	if d := Parse([]byte(missingLoiChu), ""); !hasLoi(d, "REQUIRED_FIELD", "loiChu") {
		t.Fatalf("mong đợi REQUIRED_FIELD loiChu, got %+v", d.Loi)
	}

	unknownHeading := strings.Replace(md, "## Cách tụng", "## Cách khác", 1)
	if d := Parse([]byte(unknownHeading), ""); len(d.Loi) == 0 {
		t.Fatalf("mong đợi lỗi tiêu đề không hỗ trợ")
	}

	if d := Parse([]byte(strings.Replace(md, "soLanGoiY: 21", "soLanGoiY: 0", 1)), ""); !hasLoi(d, "VALIDATION_ERROR", "soLanGoiY") {
		t.Fatalf("mong đợi VALIDATION_ERROR soLanGoiY, got %+v", d.Loi)
	}
}

func TestParseMarkdownFrontMatterErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		ma       string
		path     string
		wantLine bool
	}{
		{
			name: "thiếu front matter",
			body: "## Phẩm\n\nĐoạn",
			ma:   "VALIDATION_ERROR", path: "", wantLine: true,
		},
		{
			name: "front matter chưa đóng",
			body: "---\nloaiNoiDung: kinh\nten: A\n",
			ma:   "VALIDATION_ERROR", path: "", wantLine: true,
		},
		{
			name: "dòng không phải key: value",
			body: "---\nloaiNoiDung: kinh\ndòng lạ\nten: A\nslug: a\nbo: b\n---\n\n## P\n\nĐoạn",
			ma:   "VALIDATION_ERROR", path: "", wantLine: true,
		},
		{
			name: "chuỗi chưa đóng",
			body: "---\nloaiNoiDung: kinh\nten: \"A\nslug: a\nbo: b\n---\n\n## P\n\nĐoạn",
			ma:   "VALIDATION_ERROR", path: "", wantLine: true,
		},
		{
			name: "số sai kiểu",
			body: "---\nloaiNoiDung: kinh\nten: A\nslug: a\nbo: b\nthuTu: abc\n---\n\n## P\n\nĐoạn",
			ma:   "INVALID_TYPE", path: "thuTu", wantLine: true,
		},
		{
			name: "list không đóng",
			body: "---\nloaiNoiDung: kinh\nten: A\nslug: a\nbo: b\ntag: [a, b\n---\n\n## P\n\nĐoạn",
			ma:   "VALIDATION_ERROR", path: "tag", wantLine: true,
		},
		{
			name: "loaiNoiDung khác form",
			body: "---\nloaiNoiDung: kinh\nten: A\nslug: a\nbo: b\n---\n\n## P\n\nĐoạn",
			ma:   "VALIDATION_ERROR", path: "loaiNoiDung", wantLine: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			form := ""
			if tc.name == "loaiNoiDung khác form" {
				form = "truyen"
			}
			doc := Parse([]byte(tc.body), form)
			if !hasLoi(doc, tc.ma, tc.path) {
				t.Fatalf("mong đợi %s tại %s, got %+v", tc.ma, tc.path, doc.Loi)
			}
			if tc.wantLine {
				for _, l := range doc.Loi {
					if l.Ma == tc.ma && l.DuongDan == tc.path && l.Line <= 0 {
						t.Fatalf("lỗi cần có Line > 0: %+v", l)
					}
				}
			}
		})
	}
}

func TestParseMarkdownYAMLForms(t *testing.T) {
	md := `---
loaiNoiDung: kinh
ten: "Kinh: có dấu hai chấm"
slug: kinh-co-dau
bo: kinh-dai-thua
tag:
  - bat-nha
  - tung-hang-ngay
trangThai: xuat_ban
thuTu: 2
---

## Phẩm Một

Đoạn.
`
	doc := Parse([]byte(md), "")
	if len(doc.Loi) != 0 {
		t.Fatalf("YAML đơn giản hợp lệ báo lỗi: %+v", doc.Loi)
	}
	it := doc.Items[0]
	if it.Ten != "Kinh: có dấu hai chấm" || len(it.Tag) != 2 || it.Tag[1] != "tung-hang-ngay" || it.TrangThai != "XuatBan" || it.ThuTu != 2 {
		t.Fatalf("parse YAML sai: %+v", it)
	}
}
