//go:build integration

package content_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/ids"
	"sutraapp/server/internal/outbox"
)

func TestKinhServiceIndexesCRUDShapesLimitsTombstoneRedirectOutbox(t *testing.T) {
	db, ctx, cancel := newContentDB(t)
	defer cancel()

	boSvc := content.NewBoService(db)
	if err := boSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes bo lỗi: %v", err)
	}
	queue := outbox.NewQueue(db)
	if err := queue.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes outbox lỗi: %v", err)
	}
	svc := content.NewKinhService(db, queue)
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes kinh lỗi: %v", err)
	}
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes kinh lần 2 phải idempotent: %v", err)
	}

	for coll, wants := range map[string][]string{
		"kinh":              {"slug_1", "trangThai_1_boId_1_nhomKinhId_1_thuTu_1", "boId_1_nhomKinhId_1_thuTu_1", "trangThai_1_xuatBanLuc_-1", "tagIds_1"},
		"muc_con":           {"kinhId_1_thuTu_1", "kinhId_1_slug_1"},
		"doan":              {"mucConId_1_thuTu_1", "truyenId_1_thuTu_1", "kinhId_1_mucConId_1"},
		"chuyen_huong_slug": {"loaiNoiDung_1_slugCu_1", "loaiNoiDung_1_noiDungId_1"},
	} {
		names := indexNames(t, ctx, db, coll)
		for _, want := range wants {
			if !hasString(names, want) {
				t.Errorf("thiếu index %s.%s; có %v", coll, want, names)
			}
		}
	}

	boDaiThua, err := boSvc.Create(ctx, content.BoInput{Ten: "Kinh Đại Thừa", HePhai: content.HePhaiDaiThua})
	if err != nil {
		t.Fatalf("tạo Bộ Đại thừa lỗi: %v", err)
	}
	boNamTong, err := boSvc.Create(ctx, content.BoInput{Ten: "Trường Bộ Kinh", HePhai: content.HePhaiNamTong})
	if err != nil {
		t.Fatalf("tạo Bộ Nam tông lỗi: %v", err)
	}
	nhomSvc := content.NewNhomKinhService(db)
	if err := nhomSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes nhom lỗi: %v", err)
	}
	nhom, err := nhomSvc.Create(ctx, content.NhomKinhInput{BoID: boNamTong.ID, Ten: "Phần Căn Bản"})
	if err != nil {
		t.Fatalf("tạo nhóm lỗi: %v", err)
	}

	// 1. Tạo Kinh Đại thừa Nháp đủ 2 Phẩm.
	tagID := bson.NewObjectID()
	created, err := svc.Create(ctx, content.KinhInput{
		Ten:       "Kinh Pháp Hoa",
		BoID:      boDaiThua.ID,
		TagIDs:    []bson.ObjectID{tagID},
		TrangThai: content.TrangThaiNhap,
		ThuTu:     1,
		MucCons: []content.MucConInput{
			{Loai: content.LoaiPham, Ten: "Phẩm Tựa", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Đoạn mở đầu 1."}, {NoiDung: "Đoạn mở đầu 2."}}},
			{Loai: content.LoaiPham, Ten: "Phẩm Phổ Môn", ThuTu: 2, Doan: []content.DoanInput{{NoiDung: "Đoạn Phổ Môn."}}},
		},
	})
	if err != nil {
		t.Fatalf("Create Kinh Đại thừa lỗi: %v", err)
	}
	if created.ID.IsZero() || created.Slug != "kinh-phap-hoa" || created.PhienBan != 1 || created.DaXoa {
		t.Fatalf("Kinh tạo mới sai: %+v", created.Kinh)
	}
	if created.XuatBanLuc != nil {
		t.Errorf("Kinh Nháp không được có xuatBanLuc: %v", created.XuatBanLuc)
	}
	if len(created.MucCons) != 2 || len(created.MucCons[0].Doan) != 2 {
		t.Fatalf("mục con/Đoạn tạo mới sai: %+v", created.MucCons)
	}
	if created.MucCons[0].Slug == nil || *created.MucCons[0].Slug != "pham-tua" {
		t.Errorf("slug Phẩm tự sinh sai: %v", created.MucCons[0].Slug)
	}
	for _, mc := range created.MucCons {
		if mc.KinhID != created.ID {
			t.Errorf("muc_con.KinhID = %v, muốn %v", mc.KinhID, created.ID)
		}
		for _, dn := range mc.Doan {
			if !ids.IsValidULID(dn.ID) {
				t.Errorf("Đoạn ID không phải ULID: %q", dn.ID)
			}
			if dn.LoaiNoiDung != "Kinh" || dn.KinhID == nil || *dn.KinhID != created.ID || dn.MucConID == nil || *dn.MucConID != mc.ID {
				t.Errorf("Đoạn field sai: %+v", dn)
			}
		}
	}

	// 2. Trùng slug explicit / auto / invalid / invalid enum.
	if _, err := svc.Create(ctx, content.KinhInput{Ten: "Khác", Slug: "kinh-phap-hoa", BoID: boDaiThua.ID, MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm 1", ThuTu: 1}}}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("trùng slug explicit err = %v, muốn ErrSlugTaken", err)
	}
	autoDup, err := svc.Create(ctx, content.KinhInput{Ten: "Kinh Pháp Hoa", BoID: boDaiThua.ID, MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm 1", ThuTu: 1}}})
	if err != nil {
		t.Fatalf("tạo Kinh auto slug trùng lỗi: %v", err)
	}
	if autoDup.Slug != "kinh-phap-hoa-2" {
		t.Errorf("auto slug trùng = %q, muốn kinh-phap-hoa-2", autoDup.Slug)
	}
	if _, err := svc.Create(ctx, content.KinhInput{Ten: "X", Slug: "Kinh_Phap", BoID: boDaiThua.ID, MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm 1", ThuTu: 1}}}); err == nil {
		t.Error("slug explicit không hợp lệ phải lỗi")
	}
	if _, err := svc.Create(ctx, content.KinhInput{Ten: "X", BoID: boDaiThua.ID, TrangThai: "SaiTrangThai", MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm 1", ThuTu: 1}}}); err == nil {
		t.Error("trạng thái sai phải lỗi")
	}

	// 3. Shape validation theo 3 mẫu.
	invalidInputs := []content.KinhInput{
		// Đại thừa chỉ Pham
		{Ten: "Sai mẫu 1", BoID: boDaiThua.ID, MucCons: []content.MucConInput{{Loai: content.LoaiTungPham, Ten: "Tụng phẩm 1", ThuTu: 1}}},
		// Nam tông Kinh rời không dùng Pham
		{Ten: "Sai mẫu 2", BoID: boNamTong.ID, MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm 1", ThuTu: 1}}},
		// Trộn Toàn văn và Tụng phẩm
		{Ten: "Sai mẫu 3", BoID: boNamTong.ID, MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", ThuTu: 1}, {Loai: content.LoaiTungPham, Ten: "Tụng phẩm 1", ThuTu: 2}}},
		// Hai Toàn văn
		{Ten: "Sai mẫu 4", BoID: boNamTong.ID, MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", ThuTu: 1}, {Loai: content.LoaiToanVan, Ten: "Toàn văn 2", ThuTu: 2}}},
		// Toàn văn có slug
		{Ten: "Sai mẫu 5", BoID: boNamTong.ID, MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", Slug: "toan-van", ThuTu: 1}}},
		// Thiếu mục con
		{Ten: "Sai mẫu 6", BoID: boDaiThua.ID, MucCons: nil},
		// Nhóm kinh không thuộc Bộ (Bộ Đại thừa không dùng nhóm)
		{Ten: "Sai mẫu 7", BoID: boDaiThua.ID, NhomKinhID: &nhom.ID, MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm 1", ThuTu: 1}}},
	}
	for _, in := range invalidInputs {
		_, err := svc.Create(ctx, in)
		var ve *content.ValidationError
		if !errors.As(err, &ve) {
			t.Errorf("input %q err = %v, muốn ValidationError", in.Ten, err)
		}
	}

	// Nam tông Kinh rời hợp lệ với Tụng phẩm và gắn Nhóm kinh.
	namTongKinh, err := svc.Create(ctx, content.KinhInput{
		Ten:        "Kinh Đại Bát Niết Bàn",
		BoID:       boNamTong.ID,
		NhomKinhID: &nhom.ID,
		MucCons: []content.MucConInput{
			{Loai: content.LoaiTungPham, Ten: "Tụng phẩm thứ nhất", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Phần một."}}},
			{Loai: content.LoaiTungPham, Ten: "Tụng phẩm thứ hai", NhanGhiDe: "TỤNG PHẨM ĐẶC BIỆT", ThuTu: 2},
		},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Nam tông Tụng phẩm lỗi: %v", err)
	}
	if len(namTongKinh.NhomKinhToTien) != 1 || namTongKinh.NhomKinhToTien[0].ID != nhom.ID {
		t.Errorf("NhomKinhToTien sai: %+v", namTongKinh.NhomKinhToTien)
	}
	// Trực tiếp dưới Bộ (không nhóm) + Toàn văn không slug.
	toanVan, err := svc.Create(ctx, content.KinhInput{
		Ten:  "Kinh Niệm Xứ",
		BoID: boNamTong.ID,
		MucCons: []content.MucConInput{
			{Loai: content.LoaiToanVan, Ten: "Toàn văn", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Toàn bộ nội dung."}}},
		},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Toàn văn lỗi: %v", err)
	}
	if toanVan.MucCons[0].Slug != nil {
		t.Errorf("Toàn văn không được có slug: %v", *toanVan.MucCons[0].Slug)
	}

	// Nhóm kinh không thuộc Bộ này bị từ chối.
	if _, err := svc.Create(ctx, content.KinhInput{Ten: "Sai nhóm", BoID: boNamTong.ID, NhomKinhID: func() *bson.ObjectID { id := bson.NewObjectID(); return &id }(), MucCons: []content.MucConInput{{Loai: content.LoaiTungPham, Ten: "Tụng phẩm 1", ThuTu: 1}}}); err == nil {
		t.Error("Nhóm kinh không thuộc Bộ phải lỗi")
	}

	// 4. Giới hạn FR-080.
	tooManyMuc := make([]content.MucConInput, 501)
	for i := range tooManyMuc {
		tooManyMuc[i] = content.MucConInput{Loai: content.LoaiPham, Ten: "Phẩm", ThuTu: i + 1}
	}
	if _, err := svc.Create(ctx, content.KinhInput{Ten: "Quá nhiều phẩm", BoID: boDaiThua.ID, MucCons: tooManyMuc}); !errors.Is(err, content.ErrContentTooLarge) {
		t.Errorf("501 Phẩm err = %v, muốn ErrContentTooLarge", err)
	}
	tooManyDoan := make([]content.DoanInput, 5001)
	for i := range tooManyDoan {
		tooManyDoan[i] = content.DoanInput{NoiDung: "x"}
	}
	if _, err := svc.Create(ctx, content.KinhInput{Ten: "Quá nhiều đoạn", BoID: boDaiThua.ID, MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm", ThuTu: 1, Doan: tooManyDoan}}}); !errors.Is(err, content.ErrContentTooLarge) {
		t.Errorf("5001 Đoạn err = %v, muốn ErrContentTooLarge", err)
	}
	if _, err := svc.Create(ctx, content.KinhInput{Ten: "Đoạn quá dài", BoID: boDaiThua.ID, MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: strings.Repeat("a", 20001)}}}}}); !errors.Is(err, content.ErrContentTooLarge) {
		t.Errorf("Đoạn 20001 ký tự err = %v, muốn ErrContentTooLarge", err)
	}

	// 5. Update: giữ ID mục con/Đoạn, tombstone cái bị bỏ, phienBan conflict.
	orig := created
	stale := content.KinhInput{Ten: "Tên không được ghi", BoID: boDaiThua.ID, Slug: orig.Slug, PhienBan: 99}
	if _, err := svc.Update(ctx, orig.ID, stale); !errors.Is(err, content.ErrConflict) {
		t.Errorf("Update phienBan cũ err = %v, muốn ErrConflict", err)
	}

	keepDoanID := orig.MucCons[0].Doan[0].ID
	removedDoanID := orig.MucCons[0].Doan[1].ID
	removedMucID := orig.MucCons[1].ID
	updated, err := svc.Update(ctx, orig.ID, content.KinhInput{
		Ten:       "Kinh Pháp Hoa",
		Slug:      orig.Slug,
		BoID:      boDaiThua.ID,
		TrangThai: content.TrangThaiNhap,
		TagIDs:    []bson.ObjectID{tagID},
		PhienBan:  orig.PhienBan,
		MucCons: []content.MucConInput{
			{
				ID:    orig.MucCons[0].ID,
				Loai:  content.LoaiPham,
				Ten:   "Phẩm Tựa (sửa)",
				Slug:  *orig.MucCons[0].Slug,
				ThuTu: 1,
				Doan: []content.DoanInput{
					{ID: keepDoanID, NoiDung: "Đoạn mở đầu 1 đã sửa."},
					{NoiDung: "Đoạn mới thêm."},
				},
			},
			{Loai: content.LoaiPham, Ten: "Phẩm mới", ThuTu: 2, Doan: []content.DoanInput{{NoiDung: "Nội dung mới."}}},
		},
	})
	if err != nil {
		t.Fatalf("Update Kinh lỗi: %v", err)
	}
	if updated.PhienBan != orig.PhienBan+1 {
		t.Errorf("phienBan sau update = %d, muốn %d", updated.PhienBan, orig.PhienBan+1)
	}
	if len(updated.MucCons) != 2 || updated.MucCons[0].ID != orig.MucCons[0].ID {
		t.Fatalf("mục con giữ ID sai: %+v", updated.MucCons)
	}
	if len(updated.MucCons[0].Doan) != 2 || updated.MucCons[0].Doan[0].ID != keepDoanID || updated.MucCons[0].Doan[0].NoiDung != "Đoạn mở đầu 1 đã sửa." {
		t.Fatalf("Đoạn giữ ID/nội dung sai: %+v", updated.MucCons[0].Doan)
	}
	if updated.MucCons[0].Doan[1].ID == keepDoanID || !ids.IsValidULID(updated.MucCons[0].Doan[1].ID) {
		t.Errorf("Đoạn mới phải có ULID mới: %+v", updated.MucCons[0].Doan[1])
	}
	var removedMucRaw content.MucCon
	if err := db.Collection("muc_con").FindOne(ctx, bson.M{"_id": removedMucID}).Decode(&removedMucRaw); err != nil || !removedMucRaw.DaXoa || removedMucRaw.DeletedAt == nil {
		t.Errorf("mục con bị bỏ phải tombstone: %+v err=%v", removedMucRaw, err)
	}
	var removedDoanRaw content.Doan
	if err := db.Collection("doan").FindOne(ctx, bson.M{"_id": removedDoanID}).Decode(&removedDoanRaw); err != nil || !removedDoanRaw.DaXoa || removedDoanRaw.DeletedAt == nil {
		t.Errorf("Đoạn bị bỏ phải tombstone: %+v err=%v", removedDoanRaw, err)
	}

	// Đoạn ID không thuộc Kinh → ValidationError.
	if _, err := svc.Update(ctx, orig.ID, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: orig.Slug, BoID: boDaiThua.ID, PhienBan: updated.PhienBan,
		MucCons: []content.MucConInput{{ID: updated.MucCons[0].ID, Loai: content.LoaiPham, Ten: "Phẩm Tựa (sửa)", Slug: *updated.MucCons[0].Slug, ThuTu: 1, Doan: []content.DoanInput{{ID: "01ARZ3NDEKTSV4RRFFQ69G5FAV", NoiDung: "x"}}}},
	}); err == nil {
		t.Error("Đoạn ID không thuộc Kinh phải lỗi")
	}

	// 6. Xuất bản giữ slug → outbox Upsert, chưa có redirect.
	published, err := svc.Update(ctx, orig.ID, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: orig.Slug, BoID: boDaiThua.ID, TrangThai: content.TrangThaiXuatBan, PhienBan: updated.PhienBan,
		MucCons: []content.MucConInput{{ID: updated.MucCons[0].ID, Loai: content.LoaiPham, Ten: "Phẩm Tựa (sửa)", Slug: *updated.MucCons[0].Slug, ThuTu: 1, Doan: []content.DoanInput{{ID: keepDoanID, NoiDung: "Đoạn mở đầu 1 đã sửa."}}}},
	})
	if err != nil {
		t.Fatalf("Xuất bản lỗi: %v", err)
	}
	if published.TrangThai != content.TrangThaiXuatBan || published.XuatBanLuc == nil || published.Slug != orig.Slug {
		t.Fatalf("Xuất bản sai: %+v", published.Kinh)
	}
	if err := db.Collection("chuyen_huong_slug").FindOne(ctx, bson.M{"noiDungId": orig.ID}).Err(); err == nil {
		t.Error("Xuất bản giữ slug không tạo redirect")
	}
	assertTimKiemCount(t, ctx, db, orig.ID.Hex(), 1)
	assertLastTimKiem(t, ctx, db, "Kinh", orig.ID, "Upsert")

	// Đổi slug của nội dung đang Xuất bản → redirect slug cũ → mới.
	publishedNew, err := svc.Update(ctx, orig.ID, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: "kinh-phap-hoa-moi", BoID: boDaiThua.ID, TrangThai: content.TrangThaiXuatBan, PhienBan: published.PhienBan,
		MucCons: []content.MucConInput{{ID: updated.MucCons[0].ID, Loai: content.LoaiPham, Ten: "Phẩm Tựa (sửa)", Slug: *updated.MucCons[0].Slug, ThuTu: 1, Doan: []content.DoanInput{{ID: keepDoanID, NoiDung: "Đoạn mở đầu 1 đã sửa."}}}},
	})
	if err != nil {
		t.Fatalf("đổi slug Kinh đang Xuất bản lỗi: %v", err)
	}
	if publishedNew.Slug != "kinh-phap-hoa-moi" {
		t.Errorf("slug sau đổi = %q", publishedNew.Slug)
	}
	var redirect content.ChuyenHuongSlug
	if err := db.Collection("chuyen_huong_slug").FindOne(ctx, bson.M{"slugCu": orig.Slug}).Decode(&redirect); err != nil {
		t.Fatalf("không có chuyển hướng slug cũ: %v", err)
	}
	if redirect.LoaiNoiDung != "Kinh" || redirect.NoiDungID != orig.ID || redirect.SlugMoi != "kinh-phap-hoa-moi" {
		t.Errorf("redirect sai: %+v", redirect)
	}
	assertTimKiemCount(t, ctx, db, orig.ID.Hex(), 2)
	assertLastTimKiem(t, ctx, db, "Kinh", orig.ID, "Upsert")

	// Đổi slug lần nữa → cập nhật slugMoi cho mọi redirect cũ và thêm redirect mới.
	published2, err := svc.Update(ctx, orig.ID, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: "kinh-phap-hoa-3", BoID: boDaiThua.ID, TrangThai: content.TrangThaiXuatBan, PhienBan: publishedNew.PhienBan,
		MucCons: []content.MucConInput{{ID: updated.MucCons[0].ID, Loai: content.LoaiPham, Ten: "Phẩm Tựa (sửa)", Slug: *updated.MucCons[0].Slug, ThuTu: 1, Doan: []content.DoanInput{{ID: keepDoanID, NoiDung: "Đoạn mở đầu 1 đã sửa."}}}},
	})
	if err != nil {
		t.Fatalf("đổi slug lần 2 lỗi: %v", err)
	}
	redirects := loadRedirects(t, ctx, db, orig.ID)
	if len(redirects) != 2 {
		t.Fatalf("số redirect = %d, muốn 2: %+v", len(redirects), redirects)
	}
	for _, r := range redirects {
		if r.SlugMoi != "kinh-phap-hoa-3" {
			t.Errorf("slugMoi của redirect cũ chưa cập nhật: %+v", r)
		}
	}
	if published2.PhienBan != publishedNew.PhienBan+1 {
		t.Errorf("phienBan lần 2 = %d", published2.PhienBan)
	}

	// Tạo Kinh mới trùng slugCu cũ → xoá redirect đó.
	if _, err := svc.Create(ctx, content.KinhInput{
		Ten: "Kinh Chiếm Slug Cũ", Slug: "kinh-phap-hoa", BoID: boDaiThua.ID,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm 1", ThuTu: 1}},
	}); err != nil {
		t.Fatalf("tạo Kinh trùng slug cũ lỗi: %v", err)
	}
	if err := db.Collection("chuyen_huong_slug").FindOne(ctx, bson.M{"slugCu": "kinh-phap-hoa"}).Err(); err == nil {
		t.Error("redirect slugCu bị chiếm lại phải bị xoá")
	}

	// 7. Sửa Kinh đang Xuất bản không đổi slug → outbox Upsert; Kinh Nháp không enqueue.
	before := countTimKiem(t, ctx, db)
	editedPublished, err := svc.Update(ctx, orig.ID, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: "kinh-phap-hoa-3", BoID: boDaiThua.ID, TrangThai: content.TrangThaiXuatBan, PhienBan: published2.PhienBan,
		MucCons: []content.MucConInput{{ID: updated.MucCons[0].ID, Loai: content.LoaiPham, Ten: "Phẩm Tựa (sửa)", Slug: *updated.MucCons[0].Slug, ThuTu: 1, Doan: []content.DoanInput{{ID: keepDoanID, NoiDung: "Đoạn mở đầu 1 đã sửa."}}}},
	})
	if err != nil {
		t.Fatalf("sửa Kinh đang xuất bản lỗi: %v", err)
	}
	if got := countTimKiem(t, ctx, db); got != before+1 {
		t.Errorf("sửa Kinh Xuất bản phải enqueue thêm 1 TimKiem: before=%d after=%d", before, got)
	}
	beforeNháp := countTimKiem(t, ctx, db)
	if _, err := svc.Update(ctx, autoDup.ID, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: autoDup.Slug, BoID: boDaiThua.ID, TrangThai: content.TrangThaiNhap, PhienBan: autoDup.PhienBan,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm 1", ThuTu: 1}},
	}); err != nil {
		t.Fatalf("sửa Kinh Nháp lỗi: %v", err)
	}
	if got := countTimKiem(t, ctx, db); got != beforeNháp {
		t.Errorf("Kinh Nháp không được enqueue TimKiem: before=%d after=%d", beforeNháp, got)
	}

	// 8. Xoá mềm Kinh → tombstone + outbox Delete + Get/GetDetail 404.
	if err := svc.Delete(ctx, editedPublished.ID); err != nil {
		t.Fatalf("xoá mềm Kinh lỗi: %v", err)
	}
	if _, err := svc.Get(ctx, editedPublished.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Get Kinh đã xoá err = %v, muốn ErrNotFound", err)
	}
	if _, err := svc.GetDetail(ctx, editedPublished.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("GetDetail Kinh đã xoá err = %v, muốn ErrNotFound", err)
	}
	var deletedKinh content.Kinh
	if err := db.Collection("kinh").FindOne(ctx, bson.M{"_id": editedPublished.ID}).Decode(&deletedKinh); err != nil || !deletedKinh.DaXoa || deletedKinh.DeletedAt == nil {
		t.Errorf("Kinh chưa tombstone: %+v err=%v", deletedKinh, err)
	}
	if deletedKinh.PhienBan <= editedPublished.PhienBan {
		t.Errorf("phienBan khi xoá mềm phải tăng: %d -> %d", editedPublished.PhienBan, deletedKinh.PhienBan)
	}
	activeMuc, _ := db.Collection("muc_con").CountDocuments(ctx, bson.M{"kinhId": editedPublished.ID, "daXoa": false}, nil)
	if activeMuc != 0 {
		t.Errorf("còn %d mục con active của Kinh đã xoá", activeMuc)
	}
	activeDoan, _ := db.Collection("doan").CountDocuments(ctx, bson.M{"kinhId": editedPublished.ID, "daXoa": false}, nil)
	if activeDoan != 0 {
		t.Errorf("còn %d Đoạn active của Kinh đã xoá", activeDoan)
	}
	assertLastTimKiem(t, ctx, db, "Kinh", editedPublished.ID, "Delete")
}

func countTimKiem(t *testing.T, ctx context.Context, db *database.DB) int {
	t.Helper()
	n, err := db.Collection(outbox.CollectionName).CountDocuments(ctx, bson.M{"loai": outbox.LoaiTimKiem}, nil)
	if err != nil {
		t.Fatalf("đếm outbox TimKiem lỗi: %v", err)
	}
	return int(n)
}

func assertTimKiemCount(t *testing.T, ctx context.Context, db *database.DB, noiDungID string, want int) {
	t.Helper()
	n, err := db.Collection(outbox.CollectionName).CountDocuments(ctx, bson.M{
		"loai":             outbox.LoaiTimKiem,
		"duLieu.noiDungId": noiDungID,
	}, nil)
	if err != nil {
		t.Fatalf("đếm outbox theo noiDungId lỗi: %v", err)
	}
	if int(n) != want {
		t.Errorf("outbox TimKiem cho %s = %d, muốn %d", noiDungID, n, want)
	}
}

func assertLastTimKiem(t *testing.T, ctx context.Context, db *database.DB, loai string, id bson.ObjectID, hanhDong string) {
	t.Helper()
	var rec outbox.Record
	err := db.Collection(outbox.CollectionName).FindOne(ctx, bson.M{
		"loai":               outbox.LoaiTimKiem,
		"duLieu.noiDungId":   id.Hex(),
		"duLieu.loaiNoiDung": loai,
		"duLieu.hanhDong":    hanhDong,
	}).Decode(&rec)
	if err != nil {
		t.Fatalf("không đọc được outbox TimKiem mong đợi: %v", err)
	}
	if rec.DuLieu["loaiNoiDung"] != loai || rec.DuLieu["hanhDong"] != hanhDong {
		t.Errorf("outbox TimKiem sai: %+v, muốn loai=%s hanhDong=%s", rec.DuLieu, loai, hanhDong)
	}
}

func loadRedirects(t *testing.T, ctx context.Context, db *database.DB, id bson.ObjectID) []content.ChuyenHuongSlug {
	t.Helper()
	cur, err := db.Collection(content.CollectionChuyenHuongSlug).Find(ctx, bson.M{"noiDungId": id, "loaiNoiDung": "Kinh"})
	if err != nil {
		t.Fatalf("tìm redirect lỗi: %v", err)
	}
	defer cur.Close(ctx)
	var out []content.ChuyenHuongSlug
	if err := cur.All(ctx, &out); err != nil {
		t.Fatalf("đọc redirect lỗi: %v", err)
	}
	return out
}
