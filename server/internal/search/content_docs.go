package search

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
)

// NewContentDocumentBuilder trả DocumentBuilder đọc trạng thái chuẩn từ MongoDB cho
// Kinh/Truyện/Thần chú. Chỉ nội dung đang Xuất bản và chưa xoá mới trả published=true.
func NewContentDocumentBuilder(db *database.DB) DocumentBuilder {
	return func(ctx context.Context, duLieu map[string]any) ([]Document, bool, error) {
		if db == nil {
			return nil, false, fmt.Errorf("search: thiếu DB cho content document builder")
		}
		loaiNoiDung := dataString(duLieu, "loaiNoiDung")
		idHex := dataString(duLieu, "noiDungId")
		id, err := bson.ObjectIDFromHex(idHex)
		if err != nil {
			return nil, false, fmt.Errorf("search: noiDungId không hợp lệ %q", idHex)
		}
		switch loaiNoiDung {
		case "Kinh":
			return buildKinhDocuments(ctx, db, id)
		case "Truyen":
			return buildTruyenDocuments(ctx, db, id)
		case "ThanChu":
			return buildThanChuDocuments(ctx, db, id)
		default:
			return nil, false, fmt.Errorf("search: loaiNoiDung không hỗ trợ %q", loaiNoiDung)
		}
	}
}

func plainSearchText(raw string) string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		for strings.HasPrefix(trimmed, ">") {
			trimmed = strings.TrimPrefix(trimmed, ">")
			trimmed = strings.TrimPrefix(trimmed, " ")
		}
		trimmed = strings.ReplaceAll(trimmed, "**", "")
		trimmed = strings.ReplaceAll(trimmed, "*", "")
		lines[i] = trimmed
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func hePhaiSlug(hePhai string) string {
	switch hePhai {
	case content.HePhaiDaiThua:
		return "dai_thua"
	case content.HePhaiNamTong:
		return "nam_tong"
	default:
		return ""
	}
}

func loaiChuSlug(loai string) string {
	switch loai {
	case content.LoaiChuThanChu:
		return "than_chu"
	case content.LoaiChuDaLaNi:
		return "da_la_ni"
	case content.LoaiChuChanNgon:
		return "chan_ngon"
	default:
		return ""
	}
}

func loaiChuLabel(loai string) string {
	switch loai {
	case content.LoaiChuThanChu:
		return "Thần chú"
	case content.LoaiChuDaLaNi:
		return "Đà-la-ni"
	case content.LoaiChuChanNgon:
		return "Chân ngôn"
	default:
		return loai
	}
}

func sectionKind(loaiMucCon string) string {
	switch loaiMucCon {
	case content.LoaiPham:
		return "pham"
	case content.LoaiTungPham:
		return "tung_pham"
	case content.LoaiToanVan:
		return "toan_van"
	default:
		return ""
	}
}

func joinNonEmpty(parts []string) string {
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			kept = append(kept, s)
		}
	}
	return strings.Join(kept, " • ")
}

func loadTagNames(ctx context.Context, db *database.DB, ids []bson.ObjectID) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	cur, err := db.Collection(content.CollectionTag).Find(ctx,
		bson.M{"_id": bson.M{"$in": ids}, "daXoa": false},
		options.Find().SetProjection(bson.M{"_id": 1, "ten": 1}))
	if err != nil {
		return nil, fmt.Errorf("search: đọc Tag tài liệu: %w", err)
	}
	defer cur.Close(ctx)
	var rows []struct {
		ID  bson.ObjectID `bson:"_id"`
		Ten string        `bson:"ten"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("search: decode Tag tài liệu: %w", err)
	}
	byID := make(map[bson.ObjectID]string, len(rows))
	for _, r := range rows {
		byID[r.ID] = r.Ten
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if name, ok := byID[id]; ok && strings.TrimSpace(name) != "" {
			out = append(out, name)
		}
	}
	return out, nil
}

func buildKinhDocuments(ctx context.Context, db *database.DB, id bson.ObjectID) ([]Document, bool, error) {
	var k content.Kinh
	err := db.Collection(content.CollectionKinh).FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&k)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("search: đọc Kinh tài liệu: %w", err)
	}
	if k.TrangThai != content.TrangThaiXuatBan {
		return nil, false, nil
	}
	var bo content.Bo
	err = db.Collection(content.CollectionBo).FindOne(ctx, bson.M{"_id": k.BoID, "daXoa": false}).Decode(&bo)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("search: đọc Bộ tài liệu Kinh: %w", err)
	}

	nhomNames := make([]string, 0)
	if k.NhomKinhID != nil {
		path, err := content.NewNhomKinhService(db).Breadcrumb(ctx, *k.NhomKinhID)
		if err == nil {
			for _, n := range path {
				nhomNames = append(nhomNames, n.Ten)
			}
		} else if !errors.Is(err, content.ErrNotFound) {
			return nil, false, err
		}
	}

	orderNumber := 0
	if bo.MauTrinhBay == content.MauNamTongKinhRoi {
		scopeFilter := bson.M{"daXoa": false, "boId": k.BoID}
		if k.NhomKinhID != nil {
			scopeFilter["nhomKinhId"] = *k.NhomKinhID
		} else {
			scopeFilter["$or"] = []bson.M{
				{"nhomKinhId": bson.M{"$exists": false}},
				{"nhomKinhId": nil},
			}
		}
		sCur, err := db.Collection(content.CollectionKinh).Find(ctx, scopeFilter,
			options.Find().SetProjection(bson.M{"_id": 1, "thuTu": 1, "trangThai": 1, "daXoa": 1}))
		if err != nil {
			return nil, false, fmt.Errorf("search: đọc Kinh cùng phạm vi nhãn số kinh: %w", err)
		}
		var rows []content.Kinh
		if err := sCur.All(ctx, &rows); err != nil {
			return nil, false, fmt.Errorf("search: decode Kinh cùng phạm vi nhãn số kinh: %w", err)
		}
		entries := make([]content.KinhNumberEntry, len(rows))
		for i, r := range rows {
			entries[i] = content.KinhNumberEntry{
				ID: r.ID.Hex(), ThuTu: r.ThuTu, TrangThai: r.TrangThai, DaXoa: r.DaXoa,
			}
		}
		orderNumber = content.KinhOrderNumber(entries, id.Hex())
	}

	tagNames, err := loadTagNames(ctx, db, k.TagIDs)
	if err != nil {
		return nil, false, err
	}

	mucCur, err := db.Collection(content.CollectionMucCon).Find(ctx,
		bson.M{"kinhId": id, "daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, false, fmt.Errorf("search: đọc mục con tài liệu Kinh: %w", err)
	}
	var mucCons []content.MucCon
	if err := mucCur.All(ctx, &mucCons); err != nil {
		return nil, false, fmt.Errorf("search: decode mục con tài liệu Kinh: %w", err)
	}

	doansByMuc := make(map[bson.ObjectID][]content.Doan, len(mucCons))
	if len(mucCons) > 0 {
		dCur, err := db.Collection(content.CollectionDoan).Find(ctx,
			bson.M{"kinhId": id, "daXoa": false},
			options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
		if err != nil {
			return nil, false, fmt.Errorf("search: đọc Đoạn tài liệu Kinh: %w", err)
		}
		var doans []content.Doan
		if err := dCur.All(ctx, &doans); err != nil {
			return nil, false, fmt.Errorf("search: decode Đoạn tài liệu Kinh: %w", err)
		}
		for _, d := range doans {
			if d.MucConID == nil {
				continue
			}
			doansByMuc[*d.MucConID] = append(doansByMuc[*d.MucConID], d)
		}
	}

	parentID := ParentIDFor("Kinh", id.Hex())
	docs := make([]Document, 0)
	for i, mc := range mucCons {
		labels := content.BuildKinhLabels(content.LabelInput{
			MauTrinhBay:     bo.MauTrinhBay,
			TenKinh:         k.Ten,
			BoTen:           bo.Ten,
			NhomKinhToTien:  nhomNames,
			SoThuTuKinh:     orderNumber,
			NhanSoKinhGhiDe: k.NhanSoKinh,
			LoaiMucCon:      mc.Loai,
			TenPham:         mc.Ten,
			SoThuTuMucCon:   i + 1,
			NhanMucConGhiDe: mc.NhanGhiDe,
		})

		sectionTitle := ""
		if mc.Loai != content.LoaiToanVan {
			if bo.MauTrinhBay == content.MauNamTongKinhRoi {
				sectionTitle = labels.TieuDeMucCon
			} else {
				sectionTitle = mc.Ten
			}
		}
		var contextLine string
		if bo.MauTrinhBay == content.MauNamTongKinhRoi {
			contextLine = joinNonEmpty([]string{labels.DongNho, labels.NhanSoKinh, sectionTitle})
		} else {
			contextLine = joinNonEmpty([]string{labels.DongNho, k.Ten, sectionTitle, labels.NhanSoPham})
		}
		mucSlug := ""
		if mc.Loai != content.LoaiToanVan && mc.Slug != nil {
			mucSlug = strings.TrimSpace(*mc.Slug)
		}
		nhomIDHex := ""
		if k.NhomKinhID != nil {
			nhomIDHex = k.NhomKinhID.Hex()
		}

		for j, d := range doansByMuc[mc.ID] {
			href := "/kinh/" + k.Slug
			if mucSlug != "" {
				href += "/" + mucSlug
			}
			href += "#doan-" + d.ID
			doc := Document{
				ID:           DocumentIDKinhDoan(d.ID),
				Type:         TypeKinh,
				ParentID:     parentID,
				Title:        k.Ten,
				Content:      plainSearchText(d.NoiDung),
				Context:      contextLine,
				Href:         href,
				HePhai:       hePhaiSlug(bo.HePhai),
				BoID:         bo.ID.Hex(),
				NhomKinhID:   nhomIDHex,
				Tags:         tagNames,
				Slug:         k.Slug,
				Bo:           bo.Ten,
				NhomKinh:     nhomNames,
				NhanSoKinh:   labels.NhanSoKinh,
				NhanSoPham:   labels.NhanSoPham,
				MucSlug:      mucSlug,
				DoanID:       d.ID,
				DoanIndex:    j,
				SectionTitle: sectionTitle,
				SectionKind:  sectionKind(mc.Loai),
				AnhBia:       k.AnhBia,
			}
			docs = append(docs, doc)
		}
	}
	return docs, true, nil
}

func buildTruyenDocuments(ctx context.Context, db *database.DB, id bson.ObjectID) ([]Document, bool, error) {
	var t content.Truyen
	err := db.Collection(content.CollectionTruyen).FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&t)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("search: đọc Truyện tài liệu: %w", err)
	}
	if t.TrangThai != content.TrangThaiXuatBan {
		return nil, false, nil
	}

	chuDeNames := make([]string, 0, len(t.ChuDe))
	if len(t.ChuDe) > 0 {
		cur, err := db.Collection(content.CollectionChuDe).Find(ctx,
			bson.M{"slug": bson.M{"$in": t.ChuDe}, "daXoa": false},
			options.Find().SetProjection(bson.M{"slug": 1, "ten": 1}))
		if err != nil {
			return nil, false, fmt.Errorf("search: đọc Chủ đề tài liệu Truyện: %w", err)
		}
		var rows []struct {
			Slug string `bson:"slug"`
			Ten  string `bson:"ten"`
		}
		if err := cur.All(ctx, &rows); err != nil {
			return nil, false, fmt.Errorf("search: decode Chủ đề tài liệu Truyện: %w", err)
		}
		bySlug := make(map[string]string, len(rows))
		for _, r := range rows {
			bySlug[r.Slug] = r.Ten
		}
		for _, slug := range t.ChuDe {
			if name, ok := bySlug[slug]; ok && strings.TrimSpace(name) != "" {
				chuDeNames = append(chuDeNames, name)
			}
		}
	}

	dCur, err := db.Collection(content.CollectionDoan).Find(ctx,
		bson.M{"truyenId": id, "daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, false, fmt.Errorf("search: đọc Đoạn tài liệu Truyện: %w", err)
	}
	var doans []content.Doan
	if err := dCur.All(ctx, &doans); err != nil {
		return nil, false, fmt.Errorf("search: decode Đoạn tài liệu Truyện: %w", err)
	}

	parentID := ParentIDFor("Truyen", id.Hex())
	docs := make([]Document, 0, len(doans))
	for j, d := range doans {
		docs = append(docs, Document{
			ID:        DocumentIDTruyenDoan(d.ID),
			Type:      TypeTruyen,
			ParentID:  parentID,
			Title:     t.Ten,
			Content:   plainSearchText(d.NoiDung),
			Context:   joinNonEmpty(chuDeNames),
			Href:      "/truyen/" + t.Slug + "#doan-" + d.ID,
			ChuDe:     chuDeNames,
			Slug:      t.Slug,
			DoanID:    d.ID,
			DoanIndex: j,
			AnhBia:    t.AnhBia,
			Nguon:     t.NguonTrichDan,
		})
	}
	return docs, true, nil
}

func buildThanChuDocuments(ctx context.Context, db *database.DB, id bson.ObjectID) ([]Document, bool, error) {
	var tc content.ThanChu
	err := db.Collection(content.CollectionThanChu).FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&tc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("search: đọc Thần chú tài liệu: %w", err)
	}
	if tc.TrangThai != content.TrangThaiXuatBan {
		return nil, false, nil
	}
	tagNames, err := loadTagNames(ctx, db, tc.TagIDs)
	if err != nil {
		return nil, false, err
	}
	body := tc.LoiChu
	if strings.TrimSpace(tc.YNghiaCongDung) != "" {
		if strings.TrimSpace(body) != "" {
			body = strings.TrimRight(body, "\r\n") + "\n" + tc.YNghiaCongDung
		} else {
			body = tc.YNghiaCongDung
		}
	}
	contextLine := joinNonEmpty([]string{loaiChuLabel(tc.LoaiChu), strings.Join(tagNames, " • ")})
	parentID := ParentIDFor("ThanChu", id.Hex())
	doc := Document{
		ID:       DocumentIDThanChu(id.Hex()),
		Type:     TypeThanChu,
		ParentID: parentID,
		Title:    tc.Ten,
		Content:  body,
		Context:  contextLine,
		Href:     "/than-chu/" + tc.Slug,
		Tags:     tagNames,
		LoaiChu:  loaiChuSlug(tc.LoaiChu),
		Slug:     tc.Slug,
		AnhBia:   tc.AnhBia,
		Nguon:    tc.Nguon,
	}
	return []Document{doc}, true, nil
}
