package importer

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"sutraapp/server/internal/ids"
)

var (
	objectIDHexPattern = regexp.MustCompile(`^[0-9a-fA-F]{24}$`)
	htmlTagPattern     = regexp.MustCompile(`(?is)<\s*/?\s*(?:a|abbr|article|aside|audio|b|blockquote|body|br|button|caption|code|col|div|em|font|footer|form|h[1-6]|head|header|hr|html|i|iframe|img|input|label|legend|li|link|main|meta|nav|object|ol|option|p|pre|script|section|select|small|source|span|strong|style|sub|sup|table|tbody|td|textarea|tfoot|th|thead|title|tr|u|ul|video)(?:\s[^<>]*)?/?\s*>`)
	htmlCommentPattern = regexp.MustCompile(`(?s)<!--.*?-->`)
)

func containsHTMLTag(s string) bool {
	return htmlTagPattern.MatchString(s) || htmlCommentPattern.MatchString(s)
}

func validObjectIDHex(s string) bool {
	return objectIDHexPattern.MatchString(s)
}

func mapTrangThai(raw string) (string, bool) {
	switch raw {
	case "nhap":
		return "Nhap", true
	case "xuat_ban":
		return "XuatBan", true
	case "luu_tru":
		return "LuuTru", true
	default:
		return "", false
	}
}

func mapLoaiMucCon(raw string) (string, bool) {
	switch raw {
	case "pham":
		return "Pham", true
	case "tung_pham":
		return "TungPham", true
	case "toan_van":
		return "ToanVan", true
	default:
		return "", false
	}
}

func mapLoaiChu(raw string) (string, bool) {
	switch raw {
	case "than_chu":
		return "ThanChu", true
	case "da_la_ni":
		return "DaLaNi", true
	case "chan_ngon":
		return "ChanNgon", true
	default:
		return "", false
	}
}

func validLoaiNoiDung(raw string) bool {
	return raw == LoaiKinh || raw == LoaiTruyen || raw == LoaiThanChu
}

// Parse tự nhận dạng JSON/Markdown, phân tích cú pháp và kiểm tra dữ liệu theo dòng.
// Không truy cập DB; tham chiếu Bộ/Chủ đề/Kinh/Tag do service kiểm tra khi xem trước.
func Parse(data []byte, formLoai string) Document {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	trimmed := bytes.TrimSpace(data)
	formLoai = strings.TrimSpace(formLoai)
	if len(trimmed) == 0 {
		doc := Document{DinhDang: DinhDangMarkdown}
		doc.add(0, 1, "", MaValidationError, "Tệp rỗng.")
		return doc
	}
	doc := Document{}
	if len(data) > MaxFileBytes {
		doc.add(0, 0, "", MaLimitExceeded, "Tệp vượt quá giới hạn 5 MB.")
		return doc
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		doc.DinhDang = DinhDangJSON
		parseJSONData(&doc, data, formLoai)
	} else {
		doc.DinhDang = DinhDangMarkdown
		parseMarkdownData(&doc, data, formLoai)
	}
	return doc
}

type jsonParser struct {
	doc          *Document
	currentThuTu int
}

func parseJSONData(doc *Document, data []byte, formLoai string) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		doc.add(0, 0, "", MaValidationError, "Tệp JSON không hợp lệ: "+err.Error())
		return
	}
	var tail any
	if err := dec.Decode(&tail); err != io.EOF {
		doc.add(0, 0, "", MaValidationError, "Tệp JSON không hợp lệ: có dữ liệu thừa sau đối tượng gốc.")
		return
	}
	obj, ok := root.(map[string]any)
	if !ok {
		doc.add(0, 0, "", MaInvalidType, "Gốc JSON phải là đối tượng.")
		return
	}
	p := &jsonParser{doc: doc}
	p.parseRoot(obj, formLoai)
}

func (p *jsonParser) add(thuTu int, path, ma, msg string) {
	p.doc.add(thuTu, 0, path, ma, msg)
}

func (p *jsonParser) parseRoot(obj map[string]any, formLoai string) {
	// schemaVersion
	if v, exists := obj["schemaVersion"]; !exists {
		p.add(0, "schemaVersion", MaRequiredField, "Thiếu schemaVersion.")
	} else if n, ok := jsonInt(v); !ok {
		p.add(0, "schemaVersion", MaInvalidType, "schemaVersion phải là số nguyên.")
	} else if n != 1 {
		p.add(0, "schemaVersion", MaInvalidEnum, "schemaVersion không được hỗ trợ; hiện chỉ nhận 1.")
	}

	// loaiNoiDung
	fileLoai := ""
	fileLoaiOK := true
	if v, exists := obj["loaiNoiDung"]; !exists || v == nil {
		if formLoai == "" {
			p.add(0, "loaiNoiDung", MaRequiredField, "Thiếu loaiNoiDung.")
		}
	} else if s, ok := v.(string); !ok {
		p.add(0, "loaiNoiDung", MaInvalidType, "loaiNoiDung phải là chuỗi.")
		fileLoaiOK = false
	} else {
		fileLoai = strings.TrimSpace(s)
		if !validLoaiNoiDung(fileLoai) {
			p.add(0, "loaiNoiDung", MaInvalidEnum, "loaiNoiDung phải là kinh, truyen hoặc than_chu.")
			fileLoaiOK = false
		}
	}
	if formLoai != "" && !validLoaiNoiDung(formLoai) {
		p.add(0, "loaiNoiDung", MaInvalidEnum, "loaiNoiDung từ form phải là kinh, truyen hoặc than_chu.")
		fileLoaiOK = false
	}
	if fileLoai != "" && formLoai != "" && fileLoai != formLoai {
		p.add(0, "loaiNoiDung", MaValidationError, "loaiNoiDung trong tệp khác loaiNoiDung gửi kèm.")
		fileLoaiOK = false
	}
	finalLoai := fileLoai
	if finalLoai == "" && validLoaiNoiDung(formLoai) {
		finalLoai = formLoai
	}
	if fileLoaiOK && validLoaiNoiDung(finalLoai) {
		p.doc.LoaiNoiDung = finalLoai
	} else if !validLoaiNoiDung(finalLoai) {
		return
	}

	// items
	rawItems, exists := obj["items"]
	if !exists {
		p.add(0, "items", MaRequiredField, "Thiếu mảng items.")
		return
	}
	arr, ok := rawItems.([]any)
	if !ok {
		p.add(0, "items", MaInvalidType, "items phải là mảng.")
		return
	}
	if len(arr) == 0 {
		p.add(0, "items", MaValidationError, "items phải có ít nhất một bản ghi.")
		return
	}
	if len(arr) > MaxItemsJSON {
		p.add(0, "items", MaLimitExceeded, "Tệp JSON tối đa 1000 bản ghi.")
		arr = arr[:MaxItemsJSON]
	}

	seenSlug := make(map[string]bool)
	for i, raw := range arr {
		path := "items[" + strconv.Itoa(i) + "]"
		m, ok := raw.(map[string]any)
		if !ok {
			p.add(i, path, MaInvalidType, "Mỗi phần tử items phải là đối tượng.")
			continue
		}
		var it Item
		switch finalLoai {
		case LoaiKinh:
			it = p.parseKinhItem(i, m)
		case LoaiTruyen:
			it = p.parseTruyenItem(i, m)
		case LoaiThanChu:
			it = p.parseThanChuItem(i, m)
		}
		if it.Slug != "" && ids.IsValidSlug(it.Slug) {
			if seenSlug[it.Slug] {
				p.add(i, path+".slug", MaDuplicateSlugInFile, "Slug "+it.Slug+" bị trùng trong cùng tệp.")
			}
			seenSlug[it.Slug] = true
		}
		p.doc.Items = append(p.doc.Items, it)
	}
}

func jsonInt(v any) (int, bool) {
	num, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	s := num.String()
	if strings.ContainsAny(s, ".eE") {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}

func (p *jsonParser) optString(m map[string]any, key, path string) (string, bool) {
	v, exists := m[key]
	if !exists {
		return "", true
	}
	s, ok := v.(string)
	if !ok {
		p.add(p.currentThuTu, path, MaInvalidType, key+" phải là chuỗi.")
		return "", false
	}
	return s, true
}

func (p *jsonParser) reqString(m map[string]any, key, path string, idx int) (string, bool) {
	v, exists := m[key]
	if !exists || v == nil {
		p.add(idx, path, MaRequiredField, "Thiếu trường "+key+".")
		return "", false
	}
	s, ok := v.(string)
	if !ok {
		p.add(idx, path, MaInvalidType, key+" phải là chuỗi.")
		return "", false
	}
	return s, true
}

func (p *jsonParser) optInt(m map[string]any, key, path string, idx int) (int, bool) {
	v, exists := m[key]
	if !exists {
		return 0, false
	}
	n, ok := jsonInt(v)
	if !ok {
		p.add(idx, path, MaInvalidType, key+" phải là số nguyên.")
		return 0, false
	}
	return n, true
}

func (p *jsonParser) optStringList(m map[string]any, key, path string, idx int) ([]string, bool) {
	v, exists := m[key]
	if !exists {
		return nil, true
	}
	arr, ok := v.([]any)
	if !ok {
		p.add(idx, path, MaInvalidType, key+" phải là mảng chuỗi.")
		return nil, false
	}
	out := make([]string, 0, len(arr))
	for k, elem := range arr {
		s, ok := elem.(string)
		if !ok {
			p.add(idx, path+"["+strconv.Itoa(k)+"]", MaInvalidType, key+" phải là mảng chuỗi.")
			continue
		}
		out = append(out, s)
	}
	return out, true
}

func (p *jsonParser) checkForbidden(m map[string]any, idx int, base string, fields []string, loai string) {
	for _, f := range fields {
		if _, exists := m[f]; exists {
			p.add(idx, base+"."+f, MaValidationError, "Trường "+f+" không áp dụng cho "+loai+".")
		}
	}
}

func (p *jsonParser) parseCommon(idx int, m map[string]any) Item {
	p.currentThuTu = idx
	base := "items[" + strconv.Itoa(idx) + "]"
	var it Item
	it.ThuTu = idx + 1
	if s, ok := p.optString(m, "id", base+".id"); ok {
		id := strings.TrimSpace(s)
		if id != "" && !validObjectIDHex(id) {
			p.add(idx, base+".id", MaValidationError, "id bản ghi phải là ObjectId hex 24 ký tự.")
		} else {
			it.ID = id
		}
	}
	ten, tenOK := "", false
	if s, ok := p.reqString(m, "ten", base+".ten", idx); ok {
		ten = strings.TrimSpace(s)
		if ten == "" {
			p.add(idx, base+".ten", MaRequiredField, "Tên không được để trống.")
		} else {
			tenOK = true
		}
	}
	it.Ten = ten
	if s, ok := p.optString(m, "slug", base+".slug"); ok {
		slug := strings.TrimSpace(s)
		if slug == "" {
			if tenOK {
				slug = ids.Slugify(ten)
			}
		}
		if slug == "" {
			p.add(idx, base+".slug", MaInvalidSlug, "Slug không hợp lệ hoặc không thể sinh từ tên.")
		} else if !ids.IsValidSlug(slug) {
			p.add(idx, base+".slug", MaInvalidSlug, "Slug chỉ gồm chữ thường không dấu, số và dấu gạch ngang, tối đa 100 ký tự.")
		} else {
			it.Slug = slug
		}
	}
	if s, ok := p.optString(m, "trangThai", base+".trangThai"); ok {
		raw := strings.TrimSpace(s)
		if raw != "" {
			if mapped, valid := mapTrangThai(raw); valid {
				it.TrangThai = mapped
			} else {
				p.add(idx, base+".trangThai", MaInvalidEnum, "trangThai phải là nhap, xuat_ban hoặc luu_tru.")
			}
		}
	}
	if n, ok := p.optInt(m, "thuTu", base+".thuTu", idx); ok {
		it.ThuTu = n
	}
	if s, ok := p.optString(m, "anhBia", base+".anhBia"); ok {
		it.AnhBia = strings.TrimSpace(s)
	}
	if list, ok := p.optStringList(m, "tag", base+".tag", idx); ok {
		it.Tag = cleanStrings(list)
	}
	return it
}

func cleanStrings(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func (p *jsonParser) parseKinhItem(idx int, m map[string]any) Item {
	base := "items[" + strconv.Itoa(idx) + "]"
	p.checkForbidden(m, idx, base, []string{
		"chuDe", "doan", "loaiChu", "loiChu", "yNghiaCongDung", "cachTung",
		"soLanGoiY", "nguon", "kinhLienQuan", "hePhai",
	}, "Kinh")
	it := p.parseCommon(idx, m)
	if s, ok := p.reqString(m, "bo", base+".bo", idx); ok {
		bo := strings.TrimSpace(s)
		if bo == "" {
			p.add(idx, base+".bo", MaRequiredField, "Thiếu Bộ.")
		} else if !ids.IsValidSlug(bo) {
			p.add(idx, base+".bo", MaInvalidSlug, "Slug Bộ không hợp lệ.")
		} else {
			it.Bo = bo
		}
	}
	if s, ok := p.optString(m, "nhanSoKinh", base+".nhanSoKinh"); ok {
		it.NhanSoKinh = strings.TrimSpace(s)
	}
	if v, exists := m["nhomKinh"]; exists {
		arr, ok := v.([]any)
		if !ok {
			p.add(idx, base+".nhomKinh", MaInvalidType, "nhomKinh phải là mảng.")
		} else {
			for j, elem := range arr {
				jp := base + ".nhomKinh[" + strconv.Itoa(j) + "]"
				switch ev := elem.(type) {
				case string:
					ten := strings.TrimSpace(ev)
					if ten == "" {
						p.add(idx, jp, MaRequiredField, "Tên Nhóm kinh không được để trống.")
						continue
					}
					it.NhomKinh = append(it.NhomKinh, NhomKinhInput{Ten: ten})
				case map[string]any:
					nk := NhomKinhInput{}
					if ts, ok := p.reqString(ev, "ten", jp+".ten", idx); ok {
						nk.Ten = strings.TrimSpace(ts)
						if nk.Ten == "" {
							p.add(idx, jp+".ten", MaRequiredField, "Tên Nhóm kinh không được để trống.")
						}
					}
					if ss, ok := p.optString(ev, "slug", jp+".slug"); ok && strings.TrimSpace(ss) != "" {
						nk.Slug = strings.TrimSpace(ss)
						if !ids.IsValidSlug(nk.Slug) {
							p.add(idx, jp+".slug", MaInvalidSlug, "Slug Nhóm kinh không hợp lệ.")
						}
					}
					it.NhomKinh = append(it.NhomKinh, nk)
				default:
					p.add(idx, jp, MaInvalidType, "Nhóm kinh phải là chuỗi hoặc đối tượng {ten, slug}.")
				}
			}
		}
	}

	// mucCons
	v, exists := m["mucCons"]
	if !exists || v == nil {
		p.add(idx, base+".mucCons", MaRequiredField, "Kinh cần mảng mucCons.")
		return it
	}
	arr, ok := v.([]any)
	if !ok {
		p.add(idx, base+".mucCons", MaInvalidType, "mucCons phải là mảng.")
		return it
	}
	if len(arr) == 0 {
		p.add(idx, base+".mucCons", MaRequiredField, "Kinh cần ít nhất một mục con.")
		return it
	}
	if len(arr) > MaxMucConPerKinh {
		p.add(idx, base+".mucCons", MaLimitExceeded, "Kinh tối đa 500 mục con.")
		arr = arr[:MaxMucConPerKinh]
	}
	seenMucSlug := make(map[string]bool)
	seenDoanID := make(map[string]bool)
	hasPham, hasTung, hasToan := false, false, false
	toanCount := 0
	for j, rawMC := range arr {
		mcPath := base + ".mucCons[" + strconv.Itoa(j) + "]"
		mcMap, ok := rawMC.(map[string]any)
		if !ok {
			p.add(idx, mcPath, MaInvalidType, "Mục con phải là đối tượng.")
			continue
		}
		mc := MucConInput{ThuTu: j + 1}
		if s, ok := p.optString(mcMap, "id", mcPath+".id"); ok {
			id := strings.TrimSpace(s)
			if id != "" {
				if !validObjectIDHex(id) {
					p.add(idx, mcPath+".id", MaValidationError, "id mục con phải là ObjectId hex 24 ký tự.")
				} else {
					mc.ID = id
				}
			}
		}
		if s, ok := p.reqString(mcMap, "loai", mcPath+".loai", idx); ok {
			raw := strings.TrimSpace(s)
			if raw == "" {
				p.add(idx, mcPath+".loai", MaRequiredField, "Thiếu loai mục con.")
			} else if mapped, valid := mapLoaiMucCon(raw); valid {
				mc.Loai = mapped
				switch mapped {
				case "Pham":
					hasPham = true
				case "TungPham":
					hasTung = true
				case "ToanVan":
					hasToan = true
					toanCount++
				}
			} else {
				p.add(idx, mcPath+".loai", MaInvalidEnum, "Loại mục con phải là pham, tung_pham hoặc toan_van.")
			}
		}
		if s, ok := p.reqString(mcMap, "ten", mcPath+".ten", idx); ok {
			mc.Ten = strings.TrimSpace(s)
			if mc.Ten == "" {
				p.add(idx, mcPath+".ten", MaRequiredField, "Tên mục con không được để trống.")
			}
		}
		if s, ok := p.optString(mcMap, "nhanGhiDe", mcPath+".nhanGhiDe"); ok {
			mc.NhanGhiDe = strings.TrimSpace(s)
		}
		if s, ok := p.optString(mcMap, "slug", mcPath+".slug"); ok {
			slug := strings.TrimSpace(s)
			if mc.Loai == "ToanVan" {
				if slug != "" {
					p.add(idx, mcPath+".slug", MaInvalidMucCon, "Mục Toàn văn không có slug.")
				}
			} else if slug != "" {
				if !ids.IsValidSlug(slug) {
					p.add(idx, mcPath+".slug", MaInvalidSlug, "Slug mục con không hợp lệ.")
				} else if seenMucSlug[slug] {
					p.add(idx, mcPath+".slug", MaInvalidMucCon, "Slug mục con bị trùng trong Kinh: "+slug+".")
				} else {
					seenMucSlug[slug] = true
					mc.Slug = slug
				}
			}
		}
		if n, ok := p.optInt(mcMap, "thuTu", mcPath+".thuTu", idx); ok {
			mc.ThuTu = n
		}
		if dv, exists := mcMap["doan"]; exists {
			darr, ok := dv.([]any)
			if !ok {
				p.add(idx, mcPath+".doan", MaInvalidType, "doan phải là mảng.")
			} else {
				if len(darr) > MaxDoanPerMucCon {
					p.add(idx, mcPath+".doan", MaLimitExceeded, "Mỗi mục con tối đa 5000 Đoạn.")
					darr = darr[:MaxDoanPerMucCon]
				}
				mc.Doan = p.parseDoans(idx, darr, mcPath+".doan", seenDoanID)
			}
		}
		it.MucCons = append(it.MucCons, mc)
	}
	if hasPham && (hasTung || hasToan) {
		p.add(idx, base+".mucCons", MaInvalidMucCon, "Không trộn pham với tung_pham/toan_van trong cùng Kinh.")
	} else if hasToan && (toanCount != 1 || len(it.MucCons) != 1) {
		p.add(idx, base+".mucCons", MaInvalidMucCon, "Toàn văn phải là mục con duy nhất và đúng một mục.")
	} else if hasTung && hasToan {
		p.add(idx, base+".mucCons", MaInvalidMucCon, "Không trộn tung_pham với toan_van.")
	}
	return it
}

func (p *jsonParser) parseDoans(idx int, arr []any, base string, seenIDs map[string]bool) []DoanInput {
	out := make([]DoanInput, 0, len(arr))
	for k, raw := range arr {
		dp := base + "[" + strconv.Itoa(k) + "]"
		m, ok := raw.(map[string]any)
		if !ok {
			p.add(idx, dp, MaInvalidType, "Đoạn phải là đối tượng.")
			continue
		}
		var d DoanInput
		if s, ok := p.optString(m, "id", dp+".id"); ok {
			id := strings.TrimSpace(s)
			if id != "" {
				if !ids.IsValidULID(id) {
					p.add(idx, dp+".id", MaInvalidULID, "ID Đoạn phải là ULID 26 ký tự hợp lệ.")
				} else if seenIDs[id] {
					p.add(idx, dp+".id", MaInvalidULID, "ID Đoạn bị trùng trong nội dung.")
				} else {
					seenIDs[id] = true
					d.ID = id
				}
			}
		}
		if s, ok := p.reqString(m, "noiDung", dp+".noiDung", idx); ok {
			if strings.TrimSpace(s) == "" {
				p.add(idx, dp+".noiDung", MaRequiredField, "Nội dung Đoạn không được để trống.")
			} else {
				if utf8.RuneCountInString(s) > MaxDoanChars {
					p.add(idx, dp+".noiDung", MaLimitExceeded, "Đoạn vượt quá 20.000 ký tự.")
				}
				if containsHTMLTag(s) {
					p.add(idx, dp+".noiDung", MaHTMLNotAllowed, "Không chấp nhận thẻ HTML trong nội dung.")
				}
				d.NoiDung = s
			}
		}
		out = append(out, d)
	}
	return out
}

func (p *jsonParser) parseTruyenItem(idx int, m map[string]any) Item {
	base := "items[" + strconv.Itoa(idx) + "]"
	p.checkForbidden(m, idx, base, []string{
		"tag", "bo", "nhomKinh", "mucCons", "hePhai", "nhanSoKinh", "loaiChu",
		"loiChu", "yNghiaCongDung", "cachTung", "soLanGoiY", "nguon", "kinhLienQuan",
	}, "Truyện")
	it := p.parseCommon(idx, m)
	if s, ok := p.optString(m, "nguonTrichDan", base+".nguonTrichDan"); ok {
		it.NguonTrichDan = strings.TrimSpace(s)
	}
	if list, ok := p.optStringList(m, "chuDe", base+".chuDe", idx); ok {
		for k, s := range list {
			if strings.TrimSpace(s) == "" {
				p.add(idx, base+".chuDe["+strconv.Itoa(k)+"]", MaRequiredField, "Chủ đề không được để trống.")
			}
		}
		it.ChuDe = cleanStrings(list)
	}
	v, exists := m["doan"]
	if !exists || v == nil {
		p.add(idx, base+".doan", MaRequiredField, "Truyện cần mảng doan.")
		return it
	}
	arr, ok := v.([]any)
	if !ok {
		p.add(idx, base+".doan", MaInvalidType, "doan phải là mảng.")
		return it
	}
	if len(arr) == 0 {
		p.add(idx, base+".doan", MaRequiredField, "Truyện cần ít nhất một Đoạn.")
		return it
	}
	if len(arr) > MaxDoanPerTruyen {
		p.add(idx, base+".doan", MaLimitExceeded, "Truyện tối đa 500 Đoạn.")
		arr = arr[:MaxDoanPerTruyen]
	}
	it.Doan = p.parseDoans(idx, arr, base+".doan", make(map[string]bool))
	total := 0
	for _, d := range it.Doan {
		total += utf8.RuneCountInString(d.NoiDung)
	}
	if total > MaxTruyenChars {
		p.add(idx, base+".doan", MaLimitExceeded, "Truyện vượt quá 200.000 ký tự.")
	}
	return it
}

func (p *jsonParser) parseThanChuItem(idx int, m map[string]any) Item {
	base := "items[" + strconv.Itoa(idx) + "]"
	p.checkForbidden(m, idx, base, []string{
		"mucCons", "doan", "chuDe", "bo", "nhomKinh", "hePhai", "nhanSoKinh",
	}, "Thần chú")
	it := p.parseCommon(idx, m)
	it.LoaiChu = "ThanChu"
	if s, ok := p.optString(m, "loaiChu", base+".loaiChu"); ok {
		raw := strings.TrimSpace(s)
		if raw == "" {
			p.add(idx, base+".loaiChu", MaInvalidEnum, "loaiChu phải là than_chu, da_la_ni hoặc chan_ngon.")
		} else if mapped, valid := mapLoaiChu(raw); valid {
			it.LoaiChu = mapped
		} else {
			p.add(idx, base+".loaiChu", MaInvalidEnum, "loaiChu phải là than_chu, da_la_ni hoặc chan_ngon.")
		}
	}
	if s, ok := p.reqString(m, "loiChu", base+".loiChu", idx); ok {
		if strings.TrimSpace(s) == "" {
			p.add(idx, base+".loiChu", MaRequiredField, "Lời chú không được để trống.")
		} else {
			p.checkText(idx, base+".loiChu", s, MaxThanChuFieldChars)
			it.LoiChu = s
		}
	}
	for _, f := range []struct {
		key string
		dst *string
	}{
		{"yNghiaCongDung", &it.YNghiaCongDung},
		{"cachTung", &it.CachTung},
		{"nguon", &it.Nguon},
	} {
		if s, ok := p.optString(m, f.key, base+"."+f.key); ok {
			p.checkText(idx, base+"."+f.key, s, MaxThanChuFieldChars)
			*f.dst = s
		}
	}
	if v, exists := m["soLanGoiY"]; !exists || v == nil {
		p.add(idx, base+".soLanGoiY", MaRequiredField, "Thiếu soLanGoiY.")
	} else if n, ok := jsonInt(v); !ok {
		p.add(idx, base+".soLanGoiY", MaInvalidType, "soLanGoiY phải là số nguyên.")
	} else if n < 1 {
		p.add(idx, base+".soLanGoiY", MaValidationError, "soLanGoiY phải lớn hơn hoặc bằng 1.")
	} else if n > MaxSoLanGoiY {
		p.add(idx, base+".soLanGoiY", MaLimitExceeded, "soLanGoiY vượt quá 100000.")
	} else {
		it.SoLanGoiY = n
	}
	if s, ok := p.optString(m, "kinhLienQuan", base+".kinhLienQuan"); ok {
		raw := strings.TrimSpace(s)
		if raw != "" {
			if !ids.IsValidSlug(raw) {
				p.add(idx, base+".kinhLienQuan", MaInvalidSlug, "Slug Kinh liên quan không hợp lệ.")
			} else {
				it.KinhLienQuan = raw
			}
		}
	}
	return it
}

func (p *jsonParser) checkText(idx int, path, s string, max int) {
	if utf8.RuneCountInString(s) > max {
		p.add(idx, path, MaLimitExceeded, "Vượt quá "+strconv.Itoa(max)+" ký tự.")
	}
	if containsHTMLTag(s) {
		p.add(idx, path, MaHTMLNotAllowed, "Không chấp nhận thẻ HTML trong nội dung.")
	}
}
