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

func TestThanChuServiceIndexesCRUDLimitsLinkedKinhAndSoLanGoiY(t *testing.T) {
	db, ctx, cancel := newContentDB(t)
	defer cancel()

	q := outbox.NewQueue(db)
	if err := q.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes outbox lỗi: %v", err)
	}
	boSvc := content.NewBoService(db)
	if err := boSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes bo lỗi: %v", err)
	}
	kinhSvc := content.NewKinhService(db, q)
	if err := kinhSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes kinh lỗi: %v", err)
	}
	tagSvc := content.NewTagService(db, q)
	if err := tagSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes tag lỗi: %v", err)
	}

	svc := content.NewThanChuService(db, q)
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes than_chu lỗi: %v", err)
	}
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes than_chu lần 2 phải idempotent: %v", err)
	}
	names := indexNames(t, ctx, db, "than_chu")
	for _, want := range []string{
		"slug_1", "trangThai_1_xuatBanLuc_-1", "trangThai_1_thuTu_1",
		"loaiChu_1_trangThai_1", "tagIds_1", "kinhLienQuanId_1",
	} {
		if !hasString(names, want) {
			t.Errorf("thiếu index than_chu %q; có %v", want, names)
		}
	}

	bo, err := boSvc.Create(ctx, content.BoInput{Ten: "Kinh Đại Thừa", HePhai: content.HePhaiDaiThua})
	if err != nil {
		t.Fatalf("tạo Bộ lỗi: %v", err)
	}
	kinh, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Dược Sư", BoID: bo.ID, TrangThai: content.TrangThaiNhap,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm Tựa", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Mở đầu."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh liên quan lỗi: %v", err)
	}
	tag, err := tagSvc.Create(ctx, content.TagInput{Ten: "Dược Sư"})
	if err != nil {
		t.Fatalf("tạo Tag lỗi: %v", err)
	}

	loiChu := "Nam mô Bổn Sư Thích Ca Mâu Ni Phật\n\nNam mô Dược Sư Lưu Ly Quang Vương Phật"
	created, err := svc.Create(ctx, content.ThanChuInput{
		Ten:            "Thần Chú Dược Sư",
		LoiChu:         loiChu,
		YNghiaCongDung: "Cầu an lành, tiêu trừ bệnh khổ.",
		CachTung:       "Tụng 21 lần mỗi ngày, tâm thành.",
		SoLanGoiY:      21,
		Nguon:          "Kinh Dược Sư",
		KinhLienQuanID: &kinh.ID,
		TagIDs:         []bson.ObjectID{tag.ID},
		AnhBia:         "/media/anh-bia/duoc-su.jpg",
		TrangThai:      content.TrangThaiNhap,
		ThuTu:          1,
	})
	if err != nil {
		t.Fatalf("Create Thần chú lỗi: %v", err)
	}
	if created.ID.IsZero() || created.Slug != "than-chu-duoc-su" || created.LoaiChu != content.LoaiChuThanChu ||
		created.PhienBan != 1 || created.DaXoa || created.XuatBanLuc != nil {
		t.Fatalf("Thần chú tạo mới sai: %+v", created.ThanChu)
	}
	if created.LoiChu != loiChu || created.SoLanGoiY != 21 || created.KinhLienQuanID == nil || *created.KinhLienQuanID != kinh.ID {
		t.Errorf("Thần chú trường sai: %+v", created.ThanChu)
	}
	if len(created.TagIDs) != 1 || created.TagIDs[0] != tag.ID {
		t.Errorf("tagIds Thần chú sai: %v", created.TagIDs)
	}
	if count := countSearchOutbox(t, ctx, db, "ThanChu", created.ID); count != 0 {
		t.Errorf("Thần chú Nháp không được enqueue TimKiem, có %d", count)
	}

	// Liên kết Kinh chỉ hiển thị khi Kinh Xuất bản.
	detail, err := svc.GetDetail(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetDetail Thần chú lỗi: %v", err)
	}
	if detail.KinhLienQuan != nil {
		t.Errorf("Kinh liên quan đang Nháp không được hiển thị: %+v", detail.KinhLienQuan)
	}
	status := content.NewStatusService(db, q)
	if err := status.SetTrangThai(ctx, "Kinh", kinh.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản Kinh liên quan lỗi: %v", err)
	}
	detail, err = svc.GetDetail(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetDetail sau khi Xuất bản Kinh lỗi: %v", err)
	}
	if detail.KinhLienQuan == nil || detail.KinhLienQuan.ID != kinh.ID || detail.KinhLienQuan.Ten != "Kinh Dược Sư" || detail.KinhLienQuan.Slug != "kinh-duoc-su" {
		t.Fatalf("Kinh liên quan Xuất bản phải hiển thị: %+v", detail.KinhLienQuan)
	}
	if err := status.SetTrangThai(ctx, "Kinh", kinh.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ Kinh liên quan lỗi: %v", err)
	}
	detail, _ = svc.GetDetail(ctx, created.ID)
	if detail.KinhLienQuan != nil {
		t.Errorf("Kinh liên quan Lưu trữ phải bị ẩn: %+v", detail.KinhLienQuan)
	}

	// Validation enum, bắt buộc, giới hạn văn bản, Số lần gợi ý, Kinh liên quan, slug.
	if _, err := svc.Create(ctx, content.ThanChuInput{Ten: " ", LoiChu: "x", SoLanGoiY: 1}); err == nil {
		t.Error("thiếu tên Thần chú phải lỗi")
	}
	if _, err := svc.Create(ctx, content.ThanChuInput{Ten: "Thiếu lời", LoiChu: "  ", SoLanGoiY: 1}); err == nil {
		t.Error("thiếu Lời chú phải lỗi")
	}
	if _, err := svc.Create(ctx, content.ThanChuInput{Ten: "Sai loại", LoaiChu: "Mantra", LoiChu: "x", SoLanGoiY: 1}); err == nil {
		t.Error("Loại chú sai phải lỗi")
	}
	if _, err := svc.Create(ctx, content.ThanChuInput{Ten: "Số âm", LoiChu: "x", SoLanGoiY: 0}); err == nil {
		t.Error("Số lần gợi ý 0 phải lỗi")
	}
	if _, err := svc.Create(ctx, content.ThanChuInput{Ten: "Quá lớn", LoiChu: "x", SoLanGoiY: 100001}); err == nil {
		t.Error("Số lần gợi ý > 100000 phải lỗi")
	}
	badKinhID := bsONObjectID()
	if _, err := svc.Create(ctx, content.ThanChuInput{
		Ten: "Kinh ma", LoiChu: "x", SoLanGoiY: 1, KinhLienQuanID: &badKinhID,
	}); err == nil {
		t.Error("Kinh liên quan không tồn tại phải lỗi")
	}
	if _, err := svc.Create(ctx, content.ThanChuInput{
		Ten: "Trùng slug", Slug: created.Slug, LoiChu: "x", SoLanGoiY: 1,
	}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("trùng slug Thần chú err = %v, muốn ErrSlugTaken", err)
	}
	for _, tc := range []struct {
		name string
		in   content.ThanChuInput
	}{
		{"Lời chú dài", content.ThanChuInput{Ten: "Dài 1", LoiChu: strings.Repeat("a", 20001), SoLanGoiY: 1}},
		{"Ý nghĩa dài", content.ThanChuInput{Ten: "Dài 2", LoiChu: "x", YNghiaCongDung: strings.Repeat("a", 20001), SoLanGoiY: 1}},
		{"Cách tụng dài", content.ThanChuInput{Ten: "Dài 3", LoiChu: "x", CachTung: strings.Repeat("a", 20001), SoLanGoiY: 1}},
		{"Nguồn dài", content.ThanChuInput{Ten: "Dài 4", LoiChu: "x", Nguon: strings.Repeat("a", 20001), SoLanGoiY: 1}},
	} {
		if _, err := svc.Create(ctx, tc.in); !errors.Is(err, content.ErrContentTooLarge) {
			t.Errorf("%s err = %v, muốn ErrContentTooLarge", tc.name, err)
		}
	}
	dupAuto, err := svc.Create(ctx, content.ThanChuInput{
		Ten: "Thần Chú Dược Sư", LoaiChu: content.LoaiChuDaLaNi, LoiChu: "Đà-la-ni", SoLanGoiY: 3,
	})
	if err != nil || dupAuto.Slug != "than-chu-duoc-su-2" || dupAuto.LoaiChu != content.LoaiChuDaLaNi {
		t.Errorf("auto slug/Loại chú sai: %+v err=%v", dupAuto.ThanChu, err)
	}
	chanNgon, err := svc.Create(ctx, content.ThanChuInput{
		Ten: "Chân ngôn Thanh Tịnh", LoaiChu: content.LoaiChuChanNgon, LoiChu: "Om", SoLanGoiY: 108,
	})
	if err != nil {
		t.Fatalf("tạo Thần chú Chân ngôn lỗi: %v", err)
	}

	// Seed Lịch tụng đã tạo để kiểm Admin sửa Số lần gợi ý không đổi Mục tiêu.
	lichID := bsONObjectID()
	now := time.Now().UTC()
	if _, err := db.Collection("lich_tung").InsertOne(ctx, bson.M{
		"_id": lichID, "loaiNoiDung": "ThanChu", "noiDungId": created.ID, "mucTieu": 21,
		"trangThai": "HoatDong", "daXoa": false, "createdAt": now, "updatedAt": now,
	}); err != nil {
		t.Fatalf("seed lich_tung lỗi: %v", err)
	}

	// Update Nhá→Xuất bản; sửa Số lần gợi ý nhưng Mục tiêu Lịch tụng giữ nguyên; Lời chú giữ xuống dòng.
	edited, err := svc.Update(ctx, created.ID, content.ThanChuInput{
		Ten: "Thần Chú Dược Sư", Slug: created.Slug, LoaiChu: created.LoaiChu,
		LoiChu: loiChu, YNghiaCongDung: "Cầu an lành.", CachTung: "Tụng 108 lần.", SoLanGoiY: 108,
		Nguon: "Kinh Dược Sư", KinhLienQuanID: &kinh.ID, TagIDs: []bson.ObjectID{tag.ID},
		AnhBia: created.AnhBia, TrangThai: content.TrangThaiXuatBan, ThuTu: 2, PhienBan: created.PhienBan,
	})
	if err != nil {
		t.Fatalf("Update Thần chú lỗi: %v", err)
	}
	if edited.PhienBan != 2 || edited.TrangThai != content.TrangThaiXuatBan || edited.XuatBanLuc == nil ||
		edited.SoLanGoiY != 108 || edited.LoiChu != loiChu {
		t.Fatalf("Update Thần chú sai: %+v", edited.ThanChu)
	}
	var lich struct {
		MucTieu int `bson:"mucTieu"`
	}
	if err := db.Collection("lich_tung").FindOne(ctx, bson.M{"_id": lichID}).Decode(&lich); err != nil {
		t.Fatalf("đọc lich_tung lỗi: %v", err)
	}
	if lich.MucTieu != 21 {
		t.Errorf("sửa soLanGoiY không được đổi lich_tung.mucTieu: %d", lich.MucTieu)
	}

	if _, err := svc.Update(ctx, created.ID, content.ThanChuInput{
		Ten: "Ghi đè", LoiChu: "x", SoLanGoiY: 3, PhienBan: 1,
	}); !errors.Is(err, content.ErrConflict) {
		t.Errorf("phienBan cũ err = %v, muốn ErrConflict", err)
	}
	if _, err := svc.Update(ctx, created.ID, content.ThanChuInput{
		Ten: edited.Ten, Slug: edited.Slug, LoaiChu: edited.LoaiChu, LoiChu: edited.LoiChu,
		SoLanGoiY: 108, TrangThai: content.TrangThaiNhap, PhienBan: edited.PhienBan,
	}); err == nil {
		t.Error("chuyển Xuất bản → Nháp phải bị chặn")
	}

	// List lọc theo Loại chú, Tag, Trạng thái, Q.
	_, total, err := svc.List(ctx, content.ThanChuListFilter{LoaiChu: content.LoaiChuThanChu, Tag: tag.Slug})
	if err != nil || total != 1 {
		t.Fatalf("List loaiChu+tag sai: total=%d err=%v", total, err)
	}
	all, total, err := svc.List(ctx, content.ThanChuListFilter{Q: "dược sư", TrangThai: content.TrangThaiXuatBan})
	if err != nil || total != 1 || len(all) != 1 || all[0].ID != created.ID {
		t.Fatalf("List Q+trạng thái sai: total=%d items=%+v err=%v", total, all, err)
	}
	if _, _, err := svc.List(ctx, content.ThanChuListFilter{LoaiChu: "Sai"}); err == nil {
		t.Error("lọc Loại chú sai phải lỗi")
	}
	if _, _, err := svc.List(ctx, content.ThanChuListFilter{TrangThai: "Sai"}); err == nil {
		t.Error("lọc Trạng thái sai phải lỗi")
	}

	// Đổi slug khi Xuất bản → redirect + Upsert; Lưu trữ → Delete; Xuất bản lại → Upsert; xoá mềm → Delete.
	slugInput := content.ThanChuInput{
		Ten: edited.Ten, Slug: "than-chu-duoc-su-moi", LoaiChu: edited.LoaiChu,
		LoiChu: edited.LoiChu, YNghiaCongDung: edited.YNghiaCongDung, CachTung: edited.CachTung,
		SoLanGoiY: 108, Nguon: edited.Nguon, KinhLienQuanID: &kinh.ID, TagIDs: []bson.ObjectID{tag.ID},
		AnhBia: edited.AnhBia, TrangThai: content.TrangThaiXuatBan, ThuTu: 2, PhienBan: edited.PhienBan,
	}
	renamed, err := svc.Update(ctx, created.ID, slugInput)
	if err != nil {
		t.Fatalf("đổi slug Thần chú lỗi: %v", err)
	}
	var redirect struct {
		LoaiNoiDung string        `bson:"loaiNoiDung"`
		NoiDungID   bson.ObjectID `bson:"noiDungId"`
		SlugMoi     string        `bson:"slugMoi"`
	}
	if err := db.Collection(content.CollectionChuyenHuongSlug).FindOne(ctx, bson.M{"loaiNoiDung": "ThanChu", "slugCu": created.Slug}).Decode(&redirect); err != nil {
		t.Fatalf("không tìm thấy redirect Thần chú: %v", err)
	}
	if redirect.NoiDungID != created.ID || redirect.SlugMoi != "than-chu-duoc-su-moi" {
		t.Errorf("redirect Thần chú sai: %+v", redirect)
	}

	archive, err := svc.Update(ctx, created.ID, content.ThanChuInput{
		Ten: renamed.Ten, Slug: renamed.Slug, LoaiChu: renamed.LoaiChu, LoiChu: renamed.LoiChu,
		YNghiaCongDung: renamed.YNghiaCongDung, CachTung: renamed.CachTung, SoLanGoiY: 108,
		Nguon: renamed.Nguon, KinhLienQuanID: &kinh.ID, TagIDs: []bson.ObjectID{tag.ID},
		AnhBia: renamed.AnhBia, TrangThai: content.TrangThaiLuuTru, ThuTu: 2, PhienBan: renamed.PhienBan,
	})
	if err != nil {
		t.Fatalf("Lưu trữ Thần chú lỗi: %v", err)
	}
	if archive.XuatBanLuc == nil {
		t.Error("Lưu trữ Thần chú phải giữ xuatBanLuc")
	}
	repub, err := svc.Update(ctx, created.ID, content.ThanChuInput{
		Ten: archive.Ten, Slug: archive.Slug, LoaiChu: archive.LoaiChu, LoiChu: archive.LoiChu,
		YNghiaCongDung: archive.YNghiaCongDung, CachTung: archive.CachTung, SoLanGoiY: 108,
		Nguon: archive.Nguon, KinhLienQuanID: &kinh.ID, TagIDs: []bson.ObjectID{tag.ID},
		AnhBia: archive.AnhBia, TrangThai: content.TrangThaiXuatBan, ThuTu: 2, PhienBan: archive.PhienBan,
	})
	if err != nil {
		t.Fatalf("Xuất bản lại Thần chú lỗi: %v", err)
	}
	actions := searchOutboxActions(t, ctx, db, "ThanChu", created.ID)
	wantActions := []string{"Upsert", "Upsert", "Delete", "Upsert"}
	if len(actions) != len(wantActions) {
		t.Fatalf("outbox Thần chú actions = %v, muốn %v", actions, wantActions)
	}
	for i := range wantActions {
		if actions[i] != wantActions[i] {
			t.Errorf("outbox action[%d] = %q, muốn %q (all=%v)", i, actions[i], wantActions[i], actions)
		}
	}
	if err := tagSvc.Delete(ctx, tag.ID); !errors.Is(err, content.ErrInUse) {
		t.Errorf("xoá Tag còn Thần chú tham chiếu err = %v, muốn ErrInUse", err)
	}
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete Thần chú lỗi: %v", err)
	}
	if _, err := svc.Get(ctx, created.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Get sau xoá Thần chú err = %v, muốn ErrNotFound", err)
	}
	if _, err := svc.GetDetail(ctx, created.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("GetDetail sau xoá Thần chú err = %v, muốn ErrNotFound", err)
	}
	actions = searchOutboxActions(t, ctx, db, "ThanChu", created.ID)
	if len(actions) != 5 || actions[4] != "Delete" {
		t.Errorf("xoá mềm Thần chú phải enqueue Delete: %v", actions)
	}
	if err := tagSvc.Delete(ctx, tag.ID); err != nil {
		t.Errorf("xoá Tag sau khi Thần chú xoá mềm lỗi: %v", err)
	}
	_ = repub
	_ = chanNgon
}
