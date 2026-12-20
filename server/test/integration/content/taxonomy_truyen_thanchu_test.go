//go:build integration

package content_test

import (
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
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
