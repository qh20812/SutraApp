package importer

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"sutraapp/server/internal/ids"
)

type fmKind int

const (
	fmString fmKind = iota
	fmInt
	fmList
)

type fmValue struct {
	kind fmKind
	str  string
	num  int
	list []string
	line int
}

var fmKeyPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*$`)

var mdAllowedKeys = map[string]bool{
	"loaiNoiDung": true, "ten": true, "slug": true, "bo": true, "nhomKinh": true,
	"nhanSoKinh": true, "tag": true, "anhBia": true, "trangThai": true, "thuTu": true,
	"mucCon": true, "nguonTrichDan": true, "chuDe": true, "loaiChu": true,
	"loiChu": true, "yNghiaCongDung": true, "cachTung": true, "soLanGoiY": true,
	"nguon": true, "kinhLienQuan": true,
}

type mdParser struct {
	doc       *Document
	fm        map[string]fmValue
	closeLine int // 1-based line of dòng --- đóng front matter
}

func (m *mdParser) err(line int, path, ma, msg string) {
	m.doc.add(0, line, path, ma, msg)
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func stripYAMLComment(s string) string {
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				// bỏ qua escape đơn giản trong nháy kép
				if quote == '"' && i > 0 && s[i-1] == '\\' {
					continue
				}
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
			return strings.TrimRight(s[:i], " \t")
		}
	}
	return strings.TrimRight(s, " \t")
}

func parseYAMLScalar(raw string) (fmValue, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return fmValue{kind: fmString, str: ""}, true
	}
	if s[0] == '"' {
		if len(s) < 2 || !strings.HasSuffix(s, `"`) {
			return fmValue{}, false
		}
		unq, err := strconv.Unquote(s)
		if err != nil {
			return fmValue{}, false
		}
		return fmValue{kind: fmString, str: unq}, true
	}
	if s[0] == '\'' {
		if len(s) < 2 || !strings.HasSuffix(s, `'`) {
			return fmValue{}, false
		}
		inner := s[1 : len(s)-1]
		return fmValue{kind: fmString, str: strings.ReplaceAll(inner, "''", "'")}, true
	}
	if regexpIntPattern.MatchString(s) {
		n, err := strconv.Atoi(s)
		if err == nil {
			return fmValue{kind: fmInt, num: n}, true
		}
	}
	return fmValue{kind: fmString, str: s}, true
}

var regexpIntPattern = regexp.MustCompile(`^-?[0-9]+$`)

func splitInlineList(inner string) ([]string, bool) {
	out := make([]string, 0)
	if strings.TrimSpace(inner) == "" {
		return out, true
	}
	var cur strings.Builder
	var quote byte
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if quote != 0 {
			cur.WriteByte(c)
			if c == quote {
				if quote == '"' && i > 0 && inner[i-1] == '\\' {
					continue
				}
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			cur.WriteByte(c)
			continue
		}
		if c == ',' {
			out = append(out, strings.TrimSpace(cur.String()))
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	if quote != 0 {
		return nil, false
	}
	out = append(out, strings.TrimSpace(cur.String()))
	for _, item := range out {
		if item == "" {
			return nil, false
		}
	}
	return out, true
}

func parseFrontMatter(doc *Document, text string) (map[string]fmValue, int, [][2]any, bool) {
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		doc.add(0, 1, "", MaValidationError, "Thiếu khối front matter mở đầu bằng ---.")
		return nil, 0, nil, false
	}
	closeIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			closeIdx = i
			break
		}
	}
	if closeIdx < 0 {
		doc.add(0, 1, "", MaValidationError, "Khối front matter chưa được đóng bằng ---.")
		return nil, 0, nil, false
	}
	fm := make(map[string]fmValue)
	currentListKey := ""
	for i := 1; i < closeIdx; i++ {
		lineNo := i + 1
		raw := lines[i]
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if raw[0] == ' ' || raw[0] == '\t' {
			if strings.HasPrefix(trimmed, "- ") || trimmed == "-" {
				if currentListKey == "" {
					doc.add(0, lineNo, "", MaValidationError, "Phần tử danh sách không thuộc khóa nào.")
					continue
				}
				v := fm[currentListKey]
				elem := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
				if elem == "" {
					doc.add(0, lineNo, currentListKey, MaValidationError, "Phần tử danh sách rỗng.")
					continue
				}
				sv, ok := parseYAMLScalar(elem)
				if !ok || sv.kind != fmString {
					doc.add(0, lineNo, currentListKey, MaValidationError, "Phần tử danh sách không hợp lệ.")
					continue
				}
				v.list = append(v.list, sv.str)
				fm[currentListKey] = v
				continue
			}
			doc.add(0, lineNo, "", MaValidationError, "Không hỗ trợ object lồng trong YAML đơn giản.")
			continue
		}
		currentListKey = ""
		colon := strings.Index(raw, ":")
		if colon < 0 {
			doc.add(0, lineNo, "", MaValidationError, "Dòng front matter phải có dạng khóa: giá trị.")
			continue
		}
		key := strings.TrimSpace(raw[:colon])
		if !fmKeyPattern.MatchString(key) {
			doc.add(0, lineNo, "", MaValidationError, "Khóa front matter không hợp lệ.")
			continue
		}
		if !mdAllowedKeys[key] {
			doc.add(0, lineNo, key, MaValidationError, "Khóa front matter không được hỗ trợ: "+key+".")
			continue
		}
		rawVal := strings.TrimSpace(stripYAMLComment(raw[colon+1:]))
		if rawVal == "" {
			fm[key] = fmValue{kind: fmList, list: []string{}, line: lineNo}
			currentListKey = key
			continue
		}
		if rawVal[0] == '[' {
			if !strings.HasSuffix(rawVal, "]") {
				doc.add(0, lineNo, key, MaValidationError, "Danh sách YAML chưa được đóng bằng ].")
				continue
			}
			inner := strings.TrimSpace(rawVal[1 : len(rawVal)-1])
			parts, ok := splitInlineList(inner)
			if !ok {
				doc.add(0, lineNo, key, MaValidationError, "Danh sách YAML không hợp lệ.")
				continue
			}
			list := make([]string, 0, len(parts))
			bad := false
			for _, part := range parts {
				sv, ok := parseYAMLScalar(part)
				if !ok || sv.kind != fmString {
					doc.add(0, lineNo, key, MaValidationError, "Phần tử danh sách không hợp lệ.")
					bad = true
					break
				}
				list = append(list, sv.str)
			}
			if !bad {
				fm[key] = fmValue{kind: fmList, list: list, line: lineNo}
			}
			continue
		}
		sv, ok := parseYAMLScalar(rawVal)
		if !ok {
			doc.add(0, lineNo, key, MaValidationError, "Giá trị YAML không hợp lệ (chuỗi trích dẫn chưa đóng?).")
			continue
		}
		sv.line = lineNo
		fm[key] = sv
	}
	// Body lines kèm số dòng tuyệt đối.
	body := make([][2]any, 0, len(lines)-closeIdx-1)
	for i := closeIdx + 1; i < len(lines); i++ {
		body = append(body, [2]any{i + 1, lines[i]})
	}
	return fm, closeIdx + 1, body, true
}

func (m *mdParser) getString(key, path string, required bool) (string, bool) {
	v, exists := m.fm[key]
	if !exists {
		if required {
			m.err(m.closeLine, path, MaRequiredField, "Thiếu trường "+key+".")
		}
		return "", false
	}
	if v.kind != fmString {
		m.err(v.line, path, MaInvalidType, key+" phải là chuỗi.")
		return "", false
	}
	return v.str, true
}

func (m *mdParser) getInt(key, path string, required bool) (int, bool) {
	v, exists := m.fm[key]
	if !exists {
		if required {
			m.err(m.closeLine, path, MaRequiredField, "Thiếu trường "+key+".")
		}
		return 0, false
	}
	if v.kind != fmInt {
		m.err(v.line, path, MaInvalidType, key+" phải là số nguyên.")
		return 0, false
	}
	return v.num, true
}

func (m *mdParser) getList(key, path string, required bool) ([]string, bool) {
	v, exists := m.fm[key]
	if !exists {
		if required {
			m.err(m.closeLine, path, MaRequiredField, "Thiếu trường "+key+".")
		}
		return nil, false
	}
	if v.kind != fmList {
		m.err(v.line, path, MaInvalidType, key+" phải là danh sách.")
		return nil, false
	}
	return v.list, true
}

func (m *mdParser) isForbidden(key, path, loai string) {
	v, exists := m.fm[key]
	if !exists {
		return
	}
	m.err(v.line, path, MaValidationError, "Trường "+key+" không áp dụng cho "+loai+".")
}

func parseMarkdownData(doc *Document, data []byte, formLoai string) {
	fm, closeLine, body, ok := parseFrontMatter(doc, normalizeNewlines(string(data)))
	if !ok {
		return
	}
	m := &mdParser{doc: doc, fm: fm, closeLine: closeLine}

	fileLoai := ""
	fileOK := true
	if v, exists := fm["loaiNoiDung"]; exists {
		if v.kind != fmString {
			m.err(v.line, "loaiNoiDung", MaInvalidType, "loaiNoiDung phải là chuỗi.")
			fileOK = false
		} else {
			fileLoai = strings.TrimSpace(v.str)
			if !validLoaiNoiDung(fileLoai) {
				m.err(v.line, "loaiNoiDung", MaInvalidEnum, "loaiNoiDung phải là kinh, truyen hoặc than_chu.")
				fileOK = false
			}
		}
	} else if formLoai == "" {
		m.err(closeLine, "loaiNoiDung", MaRequiredField, "Thiếu loaiNoiDung.")
		fileOK = false
	}
	if formLoai != "" && !validLoaiNoiDung(formLoai) {
		m.err(closeLine, "loaiNoiDung", MaInvalidEnum, "loaiNoiDung từ form phải là kinh, truyen hoặc than_chu.")
		fileOK = false
	}
	if fileLoai != "" && formLoai != "" && fileLoai != formLoai {
		m.err(1, "loaiNoiDung", MaValidationError, "loaiNoiDung trong tệp khác loaiNoiDung gửi kèm.")
		fileOK = false
	}
	finalLoai := fileLoai
	if finalLoai == "" && validLoaiNoiDung(formLoai) {
		finalLoai = formLoai
	}
	if fileOK && validLoaiNoiDung(finalLoai) {
		doc.LoaiNoiDung = finalLoai
	}
	if !validLoaiNoiDung(finalLoai) {
		return
	}

	var it Item
	it.ThuTu = 1
	switch finalLoai {
	case LoaiKinh:
		it = m.parseMarkdownKinh(body)
	case LoaiTruyen:
		it = m.parseMarkdownTruyen(body)
	case LoaiThanChu:
		it = m.parseMarkdownThanChu(body)
	}
	doc.Items = append(doc.Items, it)
}

func (m *mdParser) parseCommonMD(loai string) Item {
	it := Item{ThuTu: 1}
	if s, ok := m.getString("ten", "ten", true); ok {
		it.Ten = strings.TrimSpace(s)
		if it.Ten == "" {
			line := m.closeLine
			if v, exists := m.fm["ten"]; exists {
				line = v.line
			}
			m.err(line, "ten", MaRequiredField, "Tên không được để trống.")
		}
	}
	slugRaw, slugProvided := "", false
	if v, exists := m.fm["slug"]; exists {
		slugProvided = true
		if s, ok := m.getString("slug", "slug", false); ok {
			slugRaw = strings.TrimSpace(s)
		} else {
			slugRaw = ""
		}
		_ = v
	}
	if slugProvided {
		if slugRaw == "" {
			slugRaw = ids.Slugify(it.Ten)
		}
	}
	if slugRaw == "" {
		slugRaw = ids.Slugify(it.Ten)
	}
	if slugRaw != "" {
		if !ids.IsValidSlug(slugRaw) {
			line := 1
			if v, exists := m.fm["slug"]; exists {
				line = v.line
			}
			m.err(line, "slug", MaInvalidSlug, "Slug chỉ gồm chữ thường không dấu, số và dấu gạch ngang, tối đa 100 ký tự.")
		} else {
			it.Slug = slugRaw
		}
	}
	if v, exists := m.fm["trangThai"]; exists {
		if v.kind != fmString {
			m.err(v.line, "trangThai", MaInvalidType, "trangThai phải là chuỗi.")
		} else if raw := strings.TrimSpace(v.str); raw != "" {
			if mapped, ok := mapTrangThai(raw); ok {
				it.TrangThai = mapped
			} else {
				m.err(v.line, "trangThai", MaInvalidEnum, "trangThai phải là nhap, xuat_ban hoặc luu_tru.")
			}
		}
	}
	if n, ok := m.getInt("thuTu", "thuTu", false); ok {
		it.ThuTu = n
	}
	if s, ok := m.getString("anhBia", "anhBia", false); ok {
		it.AnhBia = strings.TrimSpace(s)
	}
	if list, ok := m.getList("tag", "tag", false); ok {
		it.Tag = cleanStrings(list)
	}
	return it
}

type bodyLine struct {
	no   int
	text string
}

func toBodyLines(raw [][2]any) []bodyLine {
	out := make([]bodyLine, 0, len(raw))
	for _, pair := range raw {
		out = append(out, bodyLine{no: pair[0].(int), text: pair[1].(string)})
	}
	return out
}

func buildDoans(lines []bodyLine, doc *Document, basePath string) []DoanInput {
	out := make([]DoanInput, 0)
	var cur []string
	startLine := 0
	flush := func() {
		if len(cur) == 0 {
			return
		}
		text := strings.TrimSpace(strings.Join(cur, "\n"))
		cur = cur[:0]
		if text == "" {
			return
		}
		k := len(out)
		path := basePath + "[" + strconv.Itoa(k) + "].noiDung"
		if utf8.RuneCountInString(text) > MaxDoanChars {
			doc.add(0, startLine, path, MaLimitExceeded, "Đoạn vượt quá 20.000 ký tự.")
		}
		if containsHTMLTag(text) {
			doc.add(0, startLine, path, MaHTMLNotAllowed, "Không chấp nhận thẻ HTML trong nội dung.")
		}
		out = append(out, DoanInput{NoiDung: text})
	}
	for _, ln := range lines {
		if strings.TrimSpace(ln.text) == "" {
			flush()
			startLine = 0
			continue
		}
		if len(cur) == 0 {
			startLine = ln.no
		}
		cur = append(cur, ln.text)
	}
	flush()
	return out
}

func bodyContentBeforeFirstHeading(lines []bodyLine) bool {
	for _, ln := range lines {
		if strings.TrimSpace(ln.text) != "" {
			return true
		}
	}
	return false
}

func (m *mdParser) parseMarkdownKinh(bodyRaw [][2]any) Item {
	m.isForbidden("chuDe", "chuDe", "Kinh")
	m.isForbidden("doan", "doan", "Kinh")
	m.isForbidden("loaiChu", "loaiChu", "Kinh")
	m.isForbidden("loiChu", "loiChu", "Kinh")
	m.isForbidden("yNghiaCongDung", "yNghiaCongDung", "Kinh")
	m.isForbidden("cachTung", "cachTung", "Kinh")
	m.isForbidden("soLanGoiY", "soLanGoiY", "Kinh")
	m.isForbidden("nguon", "nguon", "Kinh")
	m.isForbidden("kinhLienQuan", "kinhLienQuan", "Kinh")
	it := m.parseCommonMD("Kinh")
	if s, ok := m.getString("bo", "bo", true); ok {
		bo := strings.TrimSpace(s)
		if bo == "" {
			m.err(m.closeLine, "bo", MaRequiredField, "Thiếu Bộ.")
		} else if !ids.IsValidSlug(bo) {
			m.err(m.closeLine, "bo", MaInvalidSlug, "Slug Bộ không hợp lệ.")
		} else {
			it.Bo = bo
		}
	}
	if s, ok := m.getString("nhanSoKinh", "nhanSoKinh", false); ok {
		it.NhanSoKinh = strings.TrimSpace(s)
	}
	if v, exists := m.fm["nhomKinh"]; exists {
		if v.kind != fmString {
			m.err(v.line, "nhomKinh", MaInvalidType, "nhomKinh phải là chuỗi các tên phân tách bởi /.")
		} else if raw := strings.TrimSpace(v.str); raw != "" {
			for _, part := range strings.Split(raw, "/") {
				ten := strings.TrimSpace(part)
				if ten == "" {
					m.err(v.line, "nhomKinh", MaValidationError, "Tên Nhóm kinh không được để trống.")
					continue
				}
				it.NhomKinh = append(it.NhomKinh, NhomKinhInput{Ten: ten})
			}
		}
	}
	toanVan := false
	if v, exists := m.fm["mucCon"]; exists {
		if v.kind != fmString {
			m.err(v.line, "mucCon", MaInvalidType, "mucCon phải là chuỗi.")
		} else if strings.TrimSpace(v.str) == "toan_van" {
			toanVan = true
		} else {
			m.err(v.line, "mucCon", MaInvalidEnum, "mucCon chỉ nhận toan_van.")
		}
	}
	lines := toBodyLines(bodyRaw)
	if toanVan {
		for _, ln := range lines {
			if strings.HasPrefix(ln.text, "## ") {
				m.err(ln.no, "mucCons", MaInvalidMucCon, "Kinh Toàn văn không dùng tiêu đề ##.")
			}
		}
		doans := buildDoans(lines, m.doc, "mucCons[0].doan")
		it.MucCons = []MucConInput{{
			Loai:  "ToanVan",
			Ten:   "Toàn văn",
			ThuTu: 1,
			Doan:  doans,
		}}
		return it
	}
	type section struct {
		ten     string
		line    int
		content []bodyLine
	}
	sections := make([]*section, 0)
	var cur *section
	seenHeading := false
	for _, ln := range lines {
		if strings.HasPrefix(ln.text, "## ") {
			seenHeading = true
			ten := strings.TrimSpace(strings.TrimPrefix(ln.text, "## "))
			if ten == "" {
				m.err(ln.no, "mucCons", MaInvalidMucCon, "Tiêu đề ## thiếu tên mục con.")
			}
			if len(sections) >= MaxMucConPerKinh {
				m.err(ln.no, "mucCons", MaLimitExceeded, "Kinh tối đa 500 mục con.")
				cur = nil
				continue
			}
			cur = &section{ten: ten, line: ln.no}
			sections = append(sections, cur)
			continue
		}
		if !seenHeading {
			if strings.TrimSpace(ln.text) != "" {
				m.err(ln.no, "mucCons", MaInvalidMucCon, "Không có nội dung trước tiêu đề ## đầu tiên.")
			}
			continue
		}
		if cur != nil {
			cur.content = append(cur.content, ln)
		}
	}
	if !seenHeading {
		m.err(m.closeLine, "mucCons", MaRequiredField, "Kinh Markdown cần ít nhất một tiêu đề ## cho Phẩm/Tụng phẩm.")
		return it
	}
	for j, sec := range sections {
		path := "mucCons[" + strconv.Itoa(j) + "].doan"
		doans := buildDoans(sec.content, m.doc, path)
		if len(doans) > MaxDoanPerMucCon {
			m.err(sec.line, path, MaLimitExceeded, "Mỗi mục con tối đa 5000 Đoạn.")
			doans = doans[:MaxDoanPerMucCon]
		}
		it.MucCons = append(it.MucCons, MucConInput{
			Ten:   sec.ten,
			ThuTu: j + 1,
			Doan:  doans,
		})
	}
	return it
}

func (m *mdParser) parseMarkdownTruyen(bodyRaw [][2]any) Item {
	for _, k := range []string{"tag", "bo", "nhomKinh", "mucCon", "nhanSoKinh", "loaiChu", "loiChu", "yNghiaCongDung", "cachTung", "soLanGoiY", "nguon", "kinhLienQuan"} {
		m.isForbidden(k, k, "Truyện")
	}
	it := m.parseCommonMD("Truyện")
	if s, ok := m.getString("nguonTrichDan", "nguonTrichDan", false); ok {
		it.NguonTrichDan = strings.TrimSpace(s)
	}
	if list, ok := m.getList("chuDe", "chuDe", false); ok {
		for k, s := range list {
			if strings.TrimSpace(s) == "" {
				m.err(m.closeLine, "chuDe["+strconv.Itoa(k)+"]", MaRequiredField, "Chủ đề không được để trống.")
			}
		}
		it.ChuDe = cleanStrings(list)
	}
	lines := make([]bodyLine, 0, len(bodyRaw))
	for _, ln := range toBodyLines(bodyRaw) {
		if strings.HasPrefix(ln.text, "## ") {
			m.err(ln.no, "mucCons", MaInvalidMucCon, "Truyện không dùng tiêu đề ##.")
			continue
		}
		lines = append(lines, ln)
	}
	it.Doan = buildDoans(lines, m.doc, "doan")
	if len(it.Doan) == 0 {
		m.err(m.closeLine, "doan", MaRequiredField, "Truyện cần ít nhất một Đoạn.")
	}
	if len(it.Doan) > MaxDoanPerTruyen {
		m.err(m.closeLine, "doan", MaLimitExceeded, "Truyện tối đa 500 Đoạn.")
		it.Doan = it.Doan[:MaxDoanPerTruyen]
	}
	total := 0
	for _, d := range it.Doan {
		total += utf8.RuneCountInString(d.NoiDung)
	}
	if total > MaxTruyenChars {
		m.err(m.closeLine, "doan", MaLimitExceeded, "Truyện vượt quá 200.000 ký tự.")
	}
	return it
}

func (m *mdParser) parseMarkdownThanChu(bodyRaw [][2]any) Item {
	for _, k := range []string{"chuDe", "bo", "nhomKinh", "nhanSoKinh"} {
		m.isForbidden(k, k, "Thần chú")
	}
	it := m.parseCommonMD("Thần chú")
	it.LoaiChu = "ThanChu"
	if v, exists := m.fm["loaiChu"]; exists {
		if v.kind != fmString {
			m.err(v.line, "loaiChu", MaInvalidType, "loaiChu phải là chuỗi.")
		} else if raw := strings.TrimSpace(v.str); raw != "" {
			if mapped, ok := mapLoaiChu(raw); ok {
				it.LoaiChu = mapped
			} else {
				m.err(v.line, "loaiChu", MaInvalidEnum, "loaiChu phải là than_chu, da_la_ni hoặc chan_ngon.")
			}
		} else {
			m.err(v.line, "loaiChu", MaInvalidEnum, "loaiChu phải là than_chu, da_la_ni hoặc chan_ngon.")
		}
	}
	if n, ok := m.getInt("soLanGoiY", "soLanGoiY", true); ok {
		if n < 1 {
			m.err(m.fm["soLanGoiY"].line, "soLanGoiY", MaValidationError, "soLanGoiY phải lớn hơn hoặc bằng 1.")
		} else if n > MaxSoLanGoiY {
			m.err(m.fm["soLanGoiY"].line, "soLanGoiY", MaLimitExceeded, "soLanGoiY vượt quá 100000.")
		} else {
			it.SoLanGoiY = n
		}
	}
	fallbackNguon, _ := m.getString("nguon", "nguon", false)
	it.Nguon = fallbackNguon
	if s, ok := m.getString("kinhLienQuan", "kinhLienQuan", false); ok {
		raw := strings.TrimSpace(s)
		if raw != "" {
			if !ids.IsValidSlug(raw) {
				m.err(m.fm["kinhLienQuan"].line, "kinhLienQuan", MaInvalidSlug, "Slug Kinh liên quan không hợp lệ.")
			} else {
				it.KinhLienQuan = raw
			}
		}
	}
	fallbackLoi, fallbackLoiOK := m.getString("loiChu", "loiChu", false)
	fallbackY, fallbackYOK := m.getString("yNghiaCongDung", "yNghiaCongDung", false)
	fallbackC, fallbackCOK := m.getString("cachTung", "cachTung", false)

	lines := toBodyLines(bodyRaw)
	sections := map[string]string{}
	sectionLine := map[string]int{}
	order := []string{}
	curName := ""
	var curLines []string
	curLine := 0
	beforeHeading := false
	flush := func() {
		if curName == "" {
			return
		}
		sections[curName] = strings.TrimSpace(strings.Join(curLines, "\n"))
		sectionLine[curName] = curLine
		curLines = curLines[:0]
	}
	for _, ln := range lines {
		if strings.HasPrefix(ln.text, "## ") {
			flush()
			beforeHeading = true
			ten := strings.TrimSpace(strings.TrimPrefix(ln.text, "## "))
			switch ten {
			case "Lời chú", "Ý nghĩa/công dụng", "Cách tụng":
			default:
				m.err(ln.no, "mucCons", MaValidationError, "Tiêu đề không được hỗ trợ cho Thần chú: "+ten+".")
				curName = "__invalid__"
				curLine = ln.no
				continue
			}
			if _, dup := sections[ten]; dup {
				m.err(ln.no, "mucCons", MaValidationError, "Tiêu đề bị lặp: "+ten+".")
				curName = "__invalid__"
				curLine = ln.no
				continue
			}
			curName = ten
			curLine = ln.no
			order = append(order, ten)
			sections[ten] = ""
			continue
		}
		if !beforeHeading {
			if strings.TrimSpace(ln.text) != "" && curName == "" {
				m.err(ln.no, "mucCons", MaInvalidMucCon, "Không có nội dung trước tiêu đề ## đầu tiên.")
				curName = "__invalid__"
			}
			continue
		}
		if curName != "" {
			curLines = append(curLines, ln.text)
		}
	}
	flush()

	if content, exists := sections["Lời chú"]; exists {
		line := sectionLine["Lời chú"]
		if strings.TrimSpace(content) == "" {
			m.err(line, "loiChu", MaRequiredField, "Lời chú không được để trống.")
		} else {
			if utf8.RuneCountInString(content) > MaxThanChuFieldChars {
				m.err(line, "loiChu", MaLimitExceeded, "Lời chú vượt quá 20.000 ký tự.")
			}
			if containsHTMLTag(content) {
				m.err(line, "loiChu", MaHTMLNotAllowed, "Không chấp nhận thẻ HTML trong nội dung.")
			}
			it.LoiChu = content
		}
	} else if fallbackLoiOK && strings.TrimSpace(fallbackLoi) != "" {
		it.LoiChu = fallbackLoi
	} else {
		m.err(m.closeLine, "loiChu", MaRequiredField, "Thiếu khối ## Lời chú.")
	}

	applyOptional := func(name, field string, fallback string, ok bool) string {
		if content, exists := sections[name]; exists {
			line := sectionLine[name]
			if utf8.RuneCountInString(content) > MaxThanChuFieldChars {
				m.err(line, field, MaLimitExceeded, "Vượt quá 20.000 ký tự.")
			}
			if containsHTMLTag(content) {
				m.err(line, field, MaHTMLNotAllowed, "Không chấp nhận thẻ HTML trong nội dung.")
			}
			return content
		}
		if ok {
			if utf8.RuneCountInString(fallback) > MaxThanChuFieldChars {
				m.err(m.closeLine, field, MaLimitExceeded, "Vượt quá 20.000 ký tự.")
			}
			if containsHTMLTag(fallback) {
				m.err(m.closeLine, field, MaHTMLNotAllowed, "Không chấp nhận thẻ HTML trong nội dung.")
			}
			return fallback
		}
		return ""
	}
	it.YNghiaCongDung = applyOptional("Ý nghĩa/công dụng", "yNghiaCongDung", fallbackY, fallbackYOK)
	it.CachTung = applyOptional("Cách tụng", "cachTung", fallbackC, fallbackCOK)
	if utf8.RuneCountInString(it.Nguon) > MaxThanChuFieldChars {
		m.err(m.closeLine, "nguon", MaLimitExceeded, "Vượt quá 20.000 ký tự.")
	}
	if containsHTMLTag(it.Nguon) {
		m.err(m.closeLine, "nguon", MaHTMLNotAllowed, "Không chấp nhận thẻ HTML trong nội dung.")
	}
	return it
}
