//go:build integration

package content_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
)

func TestChuDeIndexesCRUDInUseAndSlugCascade(t *testing.T) {
	db, ctx, cancel := newContentDB(t)
	defer cancel()

	svc := content.NewChuDeService(db)
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes chu_de lỗi: %v", err)
	}
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes chu_de lần 2 phải idempotent: %v", err)
	}
	names := indexNames(t, ctx, db, "chu_de")
	for _, want := range []string{"slug_1", "daXoa_1_thuTu_1"} {
		if !hasString(names, want) {
			t.Errorf("thiếu index chu_de %q; có %v", want, names)
		}
	}

	// Tạo + slug tự sinh + trùng auto thêm hậu tố + trùng explicit.
	nhanQua, err := svc.Create(ctx, content.ChuDeInput{Ten: "Nhân quả", ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo Chủ đề lỗi: %v", err)
	}
	if nhanQua.ID.IsZero() || nhanQua.Slug != "nhan-qua" || nhanQua.Ten != "Nhân quả" || nhanQua.ThuTu != 1 || nhanQua.DaXoa {
		t.Fatalf("Chủ đề tạo mới sai: %+v", nhanQua)
	}
	dupAuto, err := svc.Create(ctx, content.ChuDeInput{Ten: "Nhân quả", ThuTu: 2})
	if err != nil {
		t.Fatalf("tạo Chủ đề trùng tên auto slug lỗi: %v", err)
	}
	if dupAuto.Slug != "nhan-qua-2" {
		t.Errorf("auto slug trùng = %q, muốn nhan-qua-2", dupAuto.Slug)
	}
	if _, err := svc.Create(ctx, content.ChuDeInput{Ten: "Khác", Slug: "nhan-qua"}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("trùng slug explicit err = %v, muốn ErrSlugTaken", err)
	}
	if _, err := svc.Create(ctx, content.ChuDeInput{Ten: "   "}); err == nil {
		t.Error("thiếu tên Chủ đề phải lỗi")
	}
	thien, err := svc.Create(ctx, content.ChuDeInput{Ten: "Thiền", ThuTu: 0})
	if err != nil {
		t.Fatalf("tạo Chủ đề Thiền lỗi: %v", err)
	}

	list, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("List chu_de lỗi: %v", err)
	}
	if len(list) != 3 || list[0].ID != thien.ID || list[1].ID != nhanQua.ID {
		t.Fatalf("List chu_de thứ tự sai: %+v", list)
	}

	// Seed Truyện tham chiếu slug Chủ đề (trực tiếp collection vì test này chỉ kiểm Chủ đề).
	now := time.Now().UTC()
	truyenA := bsONObjectID()
	truyenB := bsONObjectID()
	truyenDeleted := bsONObjectID()
	if _, err := db.Collection("truyen").InsertMany(ctx, []any{
		bson.M{"_id": truyenA, "slug": "truyen-a", "ten": "Truyện A", "chuDe": []string{"nhan-qua"}, "trangThai": "Nhap", "daXoa": false, "createdAt": now, "updatedAt": now},
		bson.M{"_id": truyenB, "slug": "truyen-b", "ten": "Truyện B", "chuDe": []string{"nhan-qua", "thien"}, "trangThai": "XuatBan", "daXoa": false, "createdAt": now, "updatedAt": now},
		bson.M{"_id": truyenDeleted, "slug": "truyen-xoa", "ten": "Truyện đã xoá", "chuDe": []string{"nhan-qua"}, "trangThai": "Nhap", "daXoa": true, "createdAt": now, "updatedAt": now},
	}); err != nil {
		t.Fatalf("seed truyen lỗi: %v", err)
	}

	// Đổi tên Chủ đề không ảnh hưởng Truyện.
	renamed, err := svc.Update(ctx, nhanQua.ID, content.ChuDeInput{Ten: "Nhân quả báo", Slug: "nhan-qua", ThuTu: 1})
	if err != nil {
		t.Fatalf("Update tên Chủ đề lỗi: %v", err)
	}
	if renamed.Ten != "Nhân quả báo" || renamed.Slug != "nhan-qua" {
		t.Fatalf("Update tên Chủ đề sai: %+v", renamed)
	}
	var rawTruyen struct {
		ChuDe []string `bson:"chuDe"`
	}
	if err := db.Collection("truyen").FindOne(ctx, bson.M{"_id": truyenA}).Decode(&rawTruyen); err != nil {
		t.Fatalf("đọc truyen A lỗi: %v", err)
	}
	if len(rawTruyen.ChuDe) != 1 || rawTruyen.ChuDe[0] != "nhan-qua" {
		t.Errorf("đổi tên Chủ đề không được đổi truyen.chuDe: %v", rawTruyen.ChuDe)
	}

	// Đổi slug Chủ đề cascade sang mọi Truyện chưa xoá (kể cả Nháp), giữ nguyên Truyện đã xoá.
	moved, err := svc.Update(ctx, nhanQua.ID, content.ChuDeInput{Ten: "Nhân quả báo", Slug: "nhan-qua-bao", ThuTu: 3})
	if err != nil {
		t.Fatalf("Update slug Chủ đề lỗi: %v", err)
	}
	if moved.Slug != "nhan-qua-bao" || moved.ThuTu != 3 {
		t.Fatalf("Update slug Chủ đề sai: %+v", moved)
	}
	if err := db.Collection("truyen").FindOne(ctx, bson.M{"_id": truyenA}).Decode(&rawTruyen); err != nil {
		t.Fatalf("đọc truyen A lỗi: %v", err)
	}
	if len(rawTruyen.ChuDe) != 1 || rawTruyen.ChuDe[0] != "nhan-qua-bao" {
		t.Errorf("cascade slug Truyện A sai: %v", rawTruyen.ChuDe)
	}
	if err := db.Collection("truyen").FindOne(ctx, bson.M{"_id": truyenB}).Decode(&rawTruyen); err != nil {
		t.Fatalf("đọc truyen B lỗi: %v", err)
	}
	if len(rawTruyen.ChuDe) != 2 || rawTruyen.ChuDe[0] != "nhan-qua-bao" || rawTruyen.ChuDe[1] != "thien" {
		t.Errorf("cascade slug Truyện B sai: %v", rawTruyen.ChuDe)
	}
	if err := db.Collection("truyen").FindOne(ctx, bson.M{"_id": truyenDeleted}).Decode(&rawTruyen); err != nil {
		t.Fatalf("đọc truyen đã xoá lỗi: %v", err)
	}
	if len(rawTruyen.ChuDe) != 1 || rawTruyen.ChuDe[0] != "nhan-qua" {
		t.Errorf("không được cascade sang Truyện đã xoá: %v", rawTruyen.ChuDe)
	}

	// Đổi slug trùng Chủ đề khác → ErrSlugTaken, không đổi tham chiếu.
	if _, err := svc.Update(ctx, nhanQua.ID, content.ChuDeInput{Ten: "Nhân quả báo", Slug: "thien"}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("Update slug trùng err = %v, muốn ErrSlugTaken", err)
	}

	// Xoá Chủ đề còn Truyện tham chiếu → ErrInUse; Chủ đề không dùng thì xoá mềm được.
	if err := svc.Delete(ctx, nhanQua.ID); !errors.Is(err, content.ErrInUse) {
		t.Errorf("xoá Chủ đề đang dùng err = %v, muốn ErrInUse", err)
	}
	unused, err := svc.Create(ctx, content.ChuDeInput{Ten: "Tạm", Slug: "tam"})
	if err != nil {
		t.Fatalf("tạo Chủ đề tạm lỗi: %v", err)
	}
	if err := svc.Delete(ctx, unused.ID); err != nil {
		t.Fatalf("xoá Chủ đề không dùng lỗi: %v", err)
	}
	if _, err := svc.Get(ctx, unused.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Get Chủ đề đã xoá err = %v, muốn ErrNotFound", err)
	}
	var rawChuDe struct {
		DaXoa     bool       `bson:"daXoa"`
		DeletedAt *time.Time `bson:"deletedAt"`
	}
	if err := db.Collection("chu_de").FindOne(ctx, bson.M{"_id": unused.ID}).Decode(&rawChuDe); err != nil {
		t.Fatalf("đọc chu_de đã xoá lỗi: %v", err)
	}
	if !rawChuDe.DaXoa || rawChuDe.DeletedAt == nil {
		t.Errorf("xoá mềm Chủ đề phải đặt daXoa/deletedAt: %+v", rawChuDe)
	}
	// Slug được tái sử dụng sau khi xoá mềm.
	if recreated, err := svc.Create(ctx, content.ChuDeInput{Ten: "Tạm mới", Slug: "tam"}); err != nil || recreated.Slug != "tam" {
		t.Errorf("tạo lại slug đã xoá mềm lỗi: %+v err=%v", recreated, err)
	}
}

func TestTagIndexesCRUDReferencesByIDAndInUse(t *testing.T) {
	db, ctx, cancel := newContentDB(t)
	defer cancel()

	svc := content.NewTagService(db)
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes tag lỗi: %v", err)
	}
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes tag lần 2 phải idempotent: %v", err)
	}
	names := indexNames(t, ctx, db, "tag")
	for _, want := range []string{"slug_1", "daXoa_1_ten_1"} {
		if !hasString(names, want) {
			t.Errorf("thiếu index tag %q; có %v", want, names)
		}
	}

	batNha, err := svc.Create(ctx, content.TagInput{Ten: "Bát Nhã"})
	if err != nil {
		t.Fatalf("tạo Tag lỗi: %v", err)
	}
	if batNha.ID.IsZero() || batNha.Slug != "bat-nha" || batNha.Ten != "Bát Nhã" || batNha.DaXoa {
		t.Fatalf("Tag tạo mới sai: %+v", batNha)
	}
	dupAuto, err := svc.Create(ctx, content.TagInput{Ten: "Bát Nhã"})
	if err != nil || dupAuto.Slug != "bat-nha-2" {
		t.Errorf("auto slug trùng = %q err=%v, muốn bat-nha-2", dupAuto.Slug, err)
	}
	if _, err := svc.Create(ctx, content.TagInput{Ten: "Khác", Slug: "bat-nha"}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("trùng slug explicit err = %v, muốn ErrSlugTaken", err)
	}
	if _, err := svc.Create(ctx, content.TagInput{Ten: " "}); err == nil {
		t.Error("thiếu tên Tag phải lỗi")
	}
	duocSi, err := svc.Create(ctx, content.TagInput{Ten: "Dược Sư"})
	if err != nil {
		t.Fatalf("tạo Tag Dược Sư lỗi: %v", err)
	}
	list, err := svc.List(ctx)
	if err != nil || len(list) != 3 {
		t.Fatalf("List tag sai: len=%d err=%v", len(list), err)
	}
	if list[0].Ten != "Bát Nhã" || list[1].Ten != "Bát Nhã" || list[2].Ten != "Dược Sư" {
		t.Errorf("List tag phải sắp theo tên: %+v", list)
	}

	// Seed Kinh/Thần chú tham chiếu Tag theo _id.
	now := time.Now().UTC()
	kinhID := bsONObjectID()
	thanChuID := bsONObjectID()
	if _, err := db.Collection("kinh").InsertOne(ctx, bson.M{
		"_id": kinhID, "slug": "kinh-a", "ten": "Kinh A", "tagIds": []bson.ObjectID{batNha.ID},
		"trangThai": "Nhap", "daXoa": false, "phienBan": 1, "createdAt": now, "updatedAt": now,
	}); err != nil {
		t.Fatalf("seed kinh lỗi: %v", err)
	}
	if _, err := db.Collection("than_chu").InsertOne(ctx, bson.M{
		"_id": thanChuID, "slug": "than-chu-a", "ten": "Thần chú A", "tagIds": []bson.ObjectID{batNha.ID},
		"trangThai": "Nhap", "daXoa": false, "phienBan": 1, "createdAt": now, "updatedAt": now,
	}); err != nil {
		t.Fatalf("seed than_chu lỗi: %v", err)
	}

	// Đổi ten/slug Tag: tham chiếu _id vẫn giữ nguyên.
	renamed, err := svc.Update(ctx, batNha.ID, content.TagInput{Ten: "Bát Nhã Ba La Mật", Slug: "bat-nha-ba-la-mat"})
	if err != nil {
		t.Fatalf("Update Tag lỗi: %v", err)
	}
	if renamed.Ten != "Bát Nhã Ba La Mật" || renamed.Slug != "bat-nha-ba-la-mat" {
		t.Fatalf("Update Tag sai: %+v", renamed)
	}
	var rawKinh struct {
		TagIDs []bson.ObjectID `bson:"tagIds"`
	}
	if err := db.Collection("kinh").FindOne(ctx, bson.M{"_id": kinhID}).Decode(&rawKinh); err != nil {
		t.Fatalf("đọc kinh lỗi: %v", err)
	}
	if len(rawKinh.TagIDs) != 1 || rawKinh.TagIDs[0] != batNha.ID {
		t.Errorf("tagIds của Kinh phải giữ nguyên _id sau đổi tên/slug: %v", rawKinh.TagIDs)
	}

	if _, err := svc.Update(ctx, duocSi.ID, content.TagInput{Ten: "Dược Sư", Slug: "bat-nha-ba-la-mat"}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("Update slug Tag trùng err = %v, muốn ErrSlugTaken", err)
	}

	// Tag còn Kinh/Thần chú chưa xoá tham chiếu → ErrInUse.
	if err := svc.Delete(ctx, batNha.ID); !errors.Is(err, content.ErrInUse) {
		t.Errorf("xoá Tag đang dùng err = %v, muốn ErrInUse", err)
	}
	// Xoá mềm Kinh+Thần chú tham chiếu → được phép xoá Tag.
	if _, err := db.Collection("kinh").UpdateOne(ctx, bson.M{"_id": kinhID}, bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now}}); err != nil {
		t.Fatalf("xoá mềm kinh seed lỗi: %v", err)
	}
	if _, err := db.Collection("than_chu").UpdateOne(ctx, bson.M{"_id": thanChuID}, bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now}}); err != nil {
		t.Fatalf("xoá mềm than_chu seed lỗi: %v", err)
	}
	if err := svc.Delete(ctx, batNha.ID); err != nil {
		t.Fatalf("xoá Tag không còn tham chiếu lỗi: %v", err)
	}
	if _, err := svc.Get(ctx, batNha.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Get Tag đã xoá err = %v, muốn ErrNotFound", err)
	}
	if err := svc.Delete(ctx, bsONObjectID()); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("xoá Tag không tồn tại err = %v, muốn ErrNotFound", err)
	}
}

func bsONObjectID() bson.ObjectID {
	return bson.NewObjectID()
}

func TestTruyenServiceIndexesCRUDLimitsRedirectAndOutbox(t *testing.T) {
	db, ctx, cancel := newContentDB(t)
	defer cancel()

	cdSvc := content.NewChuDeService(db)
	if err := cdSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes chu_de lỗi: %v", err)
	}
	nhanQua, err := cdSvc.Create(ctx, content.ChuDeInput{Ten: "Nhân quả", ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo Chủ đề lỗi: %v", err)
	}
	thien, err := cdSvc.Create(ctx, content.ChuDeInput{Ten: "Thiền", ThuTu: 2})
	if err != nil {
		t.Fatalf("tạo Chủ đề Thiền lỗi: %v", err)
	}

	q := outbox.NewQueue(db)
	if err := q.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes outbox lỗi: %v", err)
	}
	svc := content.NewTruyenService(db, q)
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes truyen lỗi: %v", err)
	}
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes truyen lần 2 phải idempotent: %v", err)
	}
	for coll, wants := range map[string][]string{
		"truyen": {"slug_1", "trangThai_1_xuatBanLuc_-1", "trangThai_1_thuTu_1", "trangThai_1_chuDe_1"},
		"doan":   {"truyenId_1_thuTu_1"},
	} {
		names := indexNames(t, ctx, db, coll)
		for _, want := range wants {
			if !hasString(names, want) {
				t.Errorf("thiếu index %s.%s; có %v", coll, want, names)
			}
		}
	}

	longNoiDung := strings.Repeat("nội dung ", 10)
	created, err := svc.Create(ctx, content.TruyenInput{
		Ten:           "Truyện Nhân Quả",
		NguonTrichDan: "Kinh Tạp A Hàm",
		ChuDe:         []string{nhanQua.Slug, " " + thien.Slug, nhanQua.Slug, ""},
		AnhBia:        "/media/anh-bia/truyen.jpg",
		TrangThai:     content.TrangThaiNhap,
		ThuTu:         1,
		Doan:          []content.DoanInput{{NoiDung: "Đoạn một."}, {NoiDung: longNoiDung}},
	})
	if err != nil {
		t.Fatalf("Create Truyện lỗi: %v", err)
	}
	if created.ID.IsZero() || created.Slug != "truyen-nhan-qua" || created.PhienBan != 1 || created.DaXoa || created.XuatBanLuc != nil {
		t.Fatalf("Truyện tạo mới sai: %+v", created.Truyen)
	}
	if len(created.ChuDe) != 2 || created.ChuDe[0] != "nhan-qua" || created.ChuDe[1] != "thien" {
		t.Errorf("chuDe phải được trim/dedupe giữ thứ tự: %v", created.ChuDe)
	}
	if len(created.Doan) != 2 || created.Doan[0].NoiDung != "Đoạn một." || created.Doan[1].NoiDung != longNoiDung {
		t.Fatalf("Đoạn tạo mới sai: %+v", created.Doan)
	}
	for i, dn := range created.Doan {
		if len(dn.ID) != 26 {
			t.Errorf("Đoạn[%d] id không phải ULID: %q", i, dn.ID)
		}
		if dn.LoaiNoiDung != content.LoaiNoiDungTruyen || dn.TruyenID == nil || *dn.TruyenID != created.ID || dn.ThuTu != i+1 || dn.KinhID != nil || dn.MucConID != nil {
			t.Errorf("Đoạn[%d] trường sai: %+v", i, dn)
		}
	}
	if count := countSearchOutbox(t, ctx, db, "Truyen", created.ID); count != 0 {
		t.Errorf("Truyện Nháp không được enqueue TimKiem, có %d", count)
	}

	// Validation: thiếu tên, Chủ đề không tồn tại, thiếu Đoạn, slug trùng, enum sai.
	if _, err := svc.Create(ctx, content.TruyenInput{Ten: " ", Doan: []content.DoanInput{{NoiDung: "x"}}}); err == nil {
		t.Error("thiếu tên Truyện phải lỗi")
	}
	if _, err := svc.Create(ctx, content.TruyenInput{Ten: "Sai Chủ đề", ChuDe: []string{"khong-ton-tai"}, Doan: []content.DoanInput{{NoiDung: "x"}}}); err == nil {
		t.Error("Chủ đề không tồn tại phải lỗi")
	}
	if _, err := svc.Create(ctx, content.TruyenInput{Ten: "Thiếu Đoạn"}); err == nil {
		t.Error("Truyện thiếu Đoạn phải lỗi")
	}
	if _, err := svc.Create(ctx, content.TruyenInput{Ten: "Trùng slug", Slug: created.Slug, Doan: []content.DoanInput{{NoiDung: "x"}}}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("trùng slug Truyện err = %v, muốn ErrSlugTaken", err)
	}
	if _, err := svc.Create(ctx, content.TruyenInput{Ten: "Sai trạng thái", TrangThai: "Sai", Doan: []content.DoanInput{{NoiDung: "x"}}}); err == nil {
		t.Error("trạng thái Truyện sai phải lỗi")
	}
	dupAuto, err := svc.Create(ctx, content.TruyenInput{Ten: "Truyện Nhân Quả", Doan: []content.DoanInput{{NoiDung: "x"}}})
	if err != nil || dupAuto.Slug != "truyen-nhan-qua-2" {
		t.Errorf("auto slug trùng = %q err=%v, muốn truyen-nhan-qua-2", dupAuto.Slug, err)
	}

	// Giới hạn FR-080: > 500 Đoạn, tổng > 200.000 ký tự, mỗi Đoạn > 20.000 ký tự.
	tooMany := make([]content.DoanInput, 501)
	for i := range tooMany {
		tooMany[i] = content.DoanInput{NoiDung: "x"}
	}
	if _, err := svc.Create(ctx, content.TruyenInput{Ten: "Quá nhiều Đoạn", Doan: tooMany}); !errors.Is(err, content.ErrContentTooLarge) {
		t.Errorf("501 Đoạn err = %v, muốn ErrContentTooLarge", err)
	}
	twentyK := strings.Repeat("a", 20000)
	if _, err := svc.Create(ctx, content.TruyenInput{Ten: "Quá dài", Doan: []content.DoanInput{{NoiDung: strings.Repeat("b", 20001)}}}); !errors.Is(err, content.ErrContentTooLarge) {
		t.Errorf("Đoạn 20.001 ký tự err = %v, muốn ErrContentTooLarge", err)
	}
	elevenLong := make([]content.DoanInput, 11)
	for i := range elevenLong {
		elevenLong[i] = content.DoanInput{NoiDung: twentyK}
	}
	if _, err := svc.Create(ctx, content.TruyenInput{Ten: "Quá tổng", Doan: elevenLong}); !errors.Is(err, content.ErrContentTooLarge) {
		t.Errorf("tổng 220.000 ký tự err = %v, muốn ErrContentTooLarge", err)
	}

	// List lọc/tìm kiếm/phân trang và GetDetail.
	list, total, err := svc.List(ctx, content.TruyenListFilter{ChuDe: nhanQua.Slug, TrangThai: content.TrangThaiNhap, Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("List Truyện lỗi: %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].SoDoan != 2 {
		t.Fatalf("List Truyện theo Chủ đề sai: total=%d items=%+v", total, list)
	}
	qList, qTotal, err := svc.List(ctx, content.TruyenListFilter{Q: "nhân quả", TrangThai: content.TrangThaiNhap, Page: 1, PageSize: 10})
	if err != nil || qTotal != 2 || len(qList) != 2 {
		t.Fatalf("List Truyện theo Q sai: total=%d items=%+v err=%v", qTotal, qList, err)
	}
	if _, _, err := svc.List(ctx, content.TruyenListFilter{TrangThai: "Sai"}); err == nil {
		t.Error("lọc trạng thái sai phải lỗi")
	}

	// Update giữ ID Đoạn, tombstone Đoạn bỏ, tăng phienBan, sai phienBan → ErrConflict.
	doan0ID := created.Doan[0].ID
	doan1ID := created.Doan[1].ID
	updated, err := svc.Update(ctx, created.ID, content.TruyenInput{
		Ten:           "Truyện Nhân Quả Sửa",
		Slug:          created.Slug,
		NguonTrichDan: "Nguồn mới",
		ChuDe:         []string{thien.Slug},
		TrangThai:     content.TrangThaiXuatBan,
		ThuTu:         2,
		PhienBan:      created.PhienBan,
		Doan: []content.DoanInput{
			{ID: doan0ID, NoiDung: "Đoạn một đã sửa."},
			{NoiDung: "Đoạn mới thêm."},
		},
	})
	if err != nil {
		t.Fatalf("Update Truyện lỗi: %v", err)
	}
	if updated.PhienBan != 2 || updated.TrangThai != content.TrangThaiXuatBan || updated.XuatBanLuc == nil || updated.Ten != "Truyện Nhân Quả Sửa" {
		t.Fatalf("Update Truyện sai: %+v", updated.Truyen)
	}
	if len(updated.Doan) != 2 || updated.Doan[0].ID != doan0ID || updated.Doan[0].NoiDung != "Đoạn một đã sửa." || updated.Doan[1].ID == doan1ID {
		t.Fatalf("Update Đoạn sai: %+v", updated.Doan)
	}
	var tomb struct {
		DaXoa     bool       `bson:"daXoa"`
		DeletedAt *time.Time `bson:"deletedAt"`
	}
	if err := db.Collection(content.CollectionDoan).FindOne(ctx, bson.M{"_id": doan1ID}).Decode(&tomb); err != nil {
		t.Fatalf("đọc Đoạn tombstone lỗi: %v", err)
	}
	if !tomb.DaXoa || tomb.DeletedAt == nil {
		t.Errorf("Đoạn bỏ khỏi input phải tombstone: %+v", tomb)
	}
	if count := countSearchOutbox(t, ctx, db, "Truyen", created.ID); count != 1 {
		t.Errorf("Xuất bản Truyện phải enqueue 1 TimKiem Upsert, có %d", count)
	}
	if _, err := svc.Update(ctx, created.ID, content.TruyenInput{
		Ten: updated.Ten, Slug: updated.Slug, TrangThai: updated.TrangThai, PhienBan: 1,
		Doan: []content.DoanInput{{ID: doan0ID, NoiDung: "Ghi đè"}},
	}); !errors.Is(err, content.ErrConflict) {
		t.Errorf("phienBan cũ err = %v, muốn ErrConflict", err)
	}
	if _, err := svc.Update(ctx, created.ID, content.TruyenInput{
		Ten: updated.Ten, Slug: updated.Slug, TrangThai: content.TrangThaiNhap, PhienBan: updated.PhienBan,
		Doan: []content.DoanInput{{ID: doan0ID, NoiDung: "x"}},
	}); err == nil {
		t.Error("chuyển Xuất bản → Nháp phải bị chặn")
	}

	// Đổi slug khi đang Xuất bản → ghi redirect + enqueue Upsert; đổi tiếp cập nhật slugMoi.
	pub := content.TruyenInput{
		Ten: updated.Ten, Slug: "truyen-nhan-qua-moi", NguonTrichDan: "Nguồn mới", ChuDe: []string{thien.Slug},
		TrangThai: content.TrangThaiXuatBan, ThuTu: 2, PhienBan: updated.PhienBan,
		Doan: []content.DoanInput{{ID: doan0ID, NoiDung: "Đoạn một đã sửa."}},
	}
	renamed, err := svc.Update(ctx, created.ID, pub)
	if err != nil {
		t.Fatalf("đổi slug Truyện Xuất bản lỗi: %v", err)
	}
	if renamed.Slug != "truyen-nhan-qua-moi" {
		t.Fatalf("slug sau đổi sai: %+v", renamed.Truyen)
	}
	var redirect struct {
		LoaiNoiDung string        `bson:"loaiNoiDung"`
		SlugCu      string        `bson:"slugCu"`
		NoiDungID   bson.ObjectID `bson:"noiDungId"`
		SlugMoi     string        `bson:"slugMoi"`
	}
	if err := db.Collection(content.CollectionChuyenHuongSlug).FindOne(ctx, bson.M{"loaiNoiDung": "Truyen", "slugCu": created.Slug}).Decode(&redirect); err != nil {
		t.Fatalf("không tìm thấy redirect Truyện: %v", err)
	}
	if redirect.NoiDungID != created.ID || redirect.SlugMoi != "truyen-nhan-qua-moi" {
		t.Errorf("redirect Truyện sai: %+v", redirect)
	}
	pub.Slug = "truyen-nhan-qua-moi-2"
	pub.PhienBan = renamed.PhienBan
	renamed2, err := svc.Update(ctx, created.ID, pub)
	if err != nil {
		t.Fatalf("đổi slug Truyện lần 2 lỗi: %v", err)
	}
	if err := db.Collection(content.CollectionChuyenHuongSlug).FindOne(ctx, bson.M{"loaiNoiDung": "Truyen", "slugCu": created.Slug}).Decode(&redirect); err != nil {
		t.Fatalf("đọc lại redirect Truyện lỗi: %v", err)
	}
	if redirect.SlugMoi != "truyen-nhan-qua-moi-2" {
		t.Errorf("slugMoi của redirect cũ phải cập nhật theo slug mới: %+v", redirect)
	}

	// Lưu trữ → Delete outbox; Xuất bản lại → Upsert; xoá mềm tombstone Đoạn + Delete.
	archive, err := svc.Update(ctx, created.ID, content.TruyenInput{
		Ten: renamed2.Ten, Slug: renamed2.Slug, NguonTrichDan: renamed2.NguonTrichDan, ChuDe: renamed2.ChuDe,
		TrangThai: content.TrangThaiLuuTru, ThuTu: 2, PhienBan: renamed2.PhienBan,
		Doan: []content.DoanInput{{ID: doan0ID, NoiDung: "Đoạn một đã sửa."}},
	})
	if err != nil {
		t.Fatalf("Lưu trữ Truyện lỗi: %v", err)
	}
	if archive.XuatBanLuc == nil {
		t.Error("Lưu trữ phải giữ xuatBanLuc cũ")
	}
	republish, err := svc.Update(ctx, created.ID, content.TruyenInput{
		Ten: archive.Ten, Slug: archive.Slug, NguonTrichDan: archive.NguonTrichDan, ChuDe: archive.ChuDe,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 2, PhienBan: archive.PhienBan,
		Doan: []content.DoanInput{{ID: doan0ID, NoiDung: "Đoạn một đã sửa."}},
	})
	if err != nil {
		t.Fatalf("Xuất bản lại Truyện lỗi: %v", err)
	}
	actions := searchOutboxActions(t, ctx, db, "Truyen", created.ID)
	wantActions := []string{"Upsert", "Upsert", "Upsert", "Delete", "Upsert"}
	if len(actions) != len(wantActions) {
		t.Fatalf("outbox Truyện actions = %v, muốn %v", actions, wantActions)
	}
	for i := range wantActions {
		if actions[i] != wantActions[i] {
			t.Errorf("outbox action[%d] = %q, muốn %q (all=%v)", i, actions[i], wantActions[i], actions)
		}
	}
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete Truyện lỗi: %v", err)
	}
	if _, err := svc.Get(ctx, created.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Get sau xoá err = %v, muốn ErrNotFound", err)
	}
	if err := db.Collection(content.CollectionDoan).FindOne(ctx, bson.M{"_id": doan0ID}).Decode(&tomb); err != nil || !tomb.DaXoa {
		t.Errorf("Đoạn của Truyện đã xoá phải tombstone: %+v err=%v", tomb, err)
	}
	actions = searchOutboxActions(t, ctx, db, "Truyen", created.ID)
	if len(actions) != 6 || actions[5] != "Delete" {
		t.Errorf("xoá mềm Truyện phải enqueue Delete: %v", actions)
	}
	_ = republish
}

func countSearchOutbox(t *testing.T, ctx context.Context, db *database.DB, loai string, id bson.ObjectID) int {
	t.Helper()
	return len(searchOutboxActions(t, ctx, db, loai, id))
}

func searchOutboxActions(t *testing.T, ctx context.Context, db *database.DB, loai string, id bson.ObjectID) []string {
	t.Helper()
	cur, err := db.Collection(outbox.CollectionName).Find(ctx, bson.M{
		"loai":               outbox.LoaiTimKiem,
		"duLieu.loaiNoiDung": loai,
		"duLieu.noiDungId":   id.Hex(),
	})
	if err != nil {
		t.Fatalf("đọc outbox lỗi: %v", err)
	}
	defer cur.Close(ctx)
	var recs []outbox.Record
	if err := cur.All(ctx, &recs); err != nil {
		t.Fatalf("decode outbox lỗi: %v", err)
	}
	// Sắp theo createdAt/_id tăng dần để phản ánh thứ tự enqueue.
	for i := 0; i < len(recs); i++ {
		for j := i + 1; j < len(recs); j++ {
			if recs[j].CreatedAt.Before(recs[i].CreatedAt) || (recs[j].CreatedAt.Equal(recs[i].CreatedAt) && recs[j].ID.Hex() < recs[i].ID.Hex()) {
				recs[i], recs[j] = recs[j], recs[i]
			}
		}
	}
	out := make([]string, len(recs))
	for i, r := range recs {
		if v, ok := r.DuLieu["hanhDong"].(string); ok {
			out[i] = v
		}
	}
	return out
}
