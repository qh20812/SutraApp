//go:build integration

package content_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/test/testutil"
)

func statusCountTimKiem(t *testing.T, ctx context.Context, db *database.DB) int {
	t.Helper()
	n, err := db.Collection(outbox.CollectionName).CountDocuments(ctx, bson.M{"loai": outbox.LoaiTimKiem}, nil)
	if err != nil {
		t.Fatalf("đếm outbox lỗi: %v", err)
	}
	return int(n)
}

func statusAssertTimKiemCount(t *testing.T, ctx context.Context, db *database.DB, noiDungID string, want int) {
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

func statusAssertLastTimKiem(t *testing.T, ctx context.Context, db *database.DB, loai string, id bson.ObjectID, hanhDong string) {
	t.Helper()
	var rec outbox.Record
	err := db.Collection(outbox.CollectionName).FindOne(ctx, bson.M{
		"loai":               outbox.LoaiTimKiem,
		"duLieu.noiDungId":   id.Hex(),
		"duLieu.loaiNoiDung": loai,
		"duLieu.hanhDong":    hanhDong,
	}).Decode(&rec)
	if err != nil {
		t.Fatalf("không tìm thấy outbox TimKiem mong đợi: %v", err)
	}
}

func TestStatusServicePublishArchiveRepublishAndSoftDelete(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	queue := outbox.NewQueue(db, outbox.WithClock(func() time.Time { return now }))
	if err := queue.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes outbox lỗi: %v", err)
	}
	boSvc := content.NewBoService(db)
	if err := boSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes bo lỗi: %v", err)
	}
	bo, err := boSvc.Create(ctx, content.BoInput{Ten: "Kinh Đại Thừa", HePhai: content.HePhaiDaiThua})
	if err != nil {
		t.Fatalf("tạo Bộ lỗi: %v", err)
	}
	kinhSvc := content.NewKinhService(db, queue)
	if err := kinhSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes kinh lỗi: %v", err)
	}
	statusSvc := content.NewStatusService(db, queue, content.WithStatusClock(func() time.Time { return now }))

	kinh, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Pháp Hoa", BoID: bo.ID, TrangThai: content.TrangThaiNhap,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm Phổ Môn", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Đoạn 1."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh lỗi: %v", err)
	}
	if kinh.PhienBan != 1 || kinh.XuatBanLuc != nil {
		t.Fatalf("Kinh Nháp ban đầu sai: %+v", kinh.Kinh)
	}

	// Chuyển trạng thái cùng giá trị = no-op.
	if err := statusSvc.SetTrangThai(ctx, content.LoaiNoiDungKinh, kinh.ID, content.TrangThaiNhap); err != nil {
		t.Fatalf("no-op cùng trạng thái lỗi: %v", err)
	}
	if got, _ := kinhSvc.Get(ctx, kinh.ID); got.PhienBan != 1 {
		t.Fatalf("no-op không được tăng phienBan: %d", got.PhienBan)
	}
	if count, _ := db.Collection(outbox.CollectionName).CountDocuments(ctx, bson.M{"loai": outbox.LoaiTimKiem}, nil); count != 0 {
		t.Fatalf("no-op không được ghi outbox: %d", count)
	}

	// Nhap → LuuTru trực tiếp bị từ chối.
	if err := statusSvc.SetTrangThai(ctx, content.LoaiNoiDungKinh, kinh.ID, content.TrangThaiLuuTru); err == nil {
		t.Fatal("Nhap → LuuTru phải bị từ chối")
	}
	// Loại nội dung lạ / id lạ.
	if err := statusSvc.SetTrangThai(ctx, "Khac", kinh.ID, content.TrangThaiXuatBan); err == nil {
		t.Error("loại nội dung lạ phải lỗi")
	}
	if err := statusSvc.SetTrangThai(ctx, content.LoaiNoiDungKinh, bson.NewObjectID(), content.TrangThaiXuatBan); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("id lạ err = %v, muốn ErrNotFound", err)
	}

	// 1. Xuất bản: xuatBanLuc = now, phienBan tăng, outbox Upsert.
	if err := statusSvc.SetTrangThai(ctx, content.LoaiNoiDungKinh, kinh.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản lỗi: %v", err)
	}
	published, err := kinhSvc.Get(ctx, kinh.ID)
	if err != nil {
		t.Fatalf("Get sau Xuất bản lỗi: %v", err)
	}
	if published.TrangThai != content.TrangThaiXuatBan || published.PhienBan != 2 {
		t.Fatalf("sau Xuất bản sai: %+v", published)
	}
	if published.XuatBanLuc == nil || !published.XuatBanLuc.Equal(now) {
		t.Fatalf("xuatBanLuc = %v, muốn %v", published.XuatBanLuc, now)
	}
	statusAssertLastTimKiem(t, ctx, db, "Kinh", kinh.ID, "Upsert")
	statusAssertTimKiemCount(t, ctx, db, kinh.ID.Hex(), 1)

	// 2. Lưu trữ: giữ xuatBanLuc, phienBan tăng, outbox Delete.
	now = now.Add(2 * time.Hour)
	if err := statusSvc.SetTrangThai(ctx, content.LoaiNoiDungKinh, kinh.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ lỗi: %v", err)
	}
	archived, _ := kinhSvc.Get(ctx, kinh.ID)
	if archived.TrangThai != content.TrangThaiLuuTru || archived.PhienBan != 3 {
		t.Fatalf("sau Lưu trữ sai: %+v", archived)
	}
	if archived.XuatBanLuc == nil || !archived.XuatBanLuc.Equal(published.XuatBanLuc.Truncate(time.Second)) && !archived.XuatBanLuc.Equal(*published.XuatBanLuc) {
		t.Errorf("Lưu trữ phải giữ xuatBanLuc cũ: %v vs %v", archived.XuatBanLuc, published.XuatBanLuc)
	}
	statusAssertLastTimKiem(t, ctx, db, "Kinh", kinh.ID, "Delete")
	statusAssertTimKiemCount(t, ctx, db, kinh.ID.Hex(), 2)

	// 3. Xuất bản lại: xuatBanLuc cập nhật now mới, outbox Upsert.
	republishAt := now.Add(3 * time.Hour)
	now = republishAt
	if err := statusSvc.SetTrangThai(ctx, content.LoaiNoiDungKinh, kinh.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản lại lỗi: %v", err)
	}
	republished, _ := kinhSvc.Get(ctx, kinh.ID)
	if republished.TrangThai != content.TrangThaiXuatBan || republished.PhienBan != 4 {
		t.Fatalf("sau Xuất bản lại sai: %+v", republished)
	}
	if republished.XuatBanLuc == nil || !republished.XuatBanLuc.Equal(republishAt) {
		t.Errorf("xuatBanLuc lần 2 = %v, muốn %v", republished.XuatBanLuc, republishAt)
	}
	statusAssertLastTimKiem(t, ctx, db, "Kinh", kinh.ID, "Upsert")
	statusAssertTimKiemCount(t, ctx, db, kinh.ID.Hex(), 3)

	// 4. SoftDelete: daXoa + deletedAt, phienBan tăng, outbox Delete, tombstone mục con/Đoạn.
	now = now.Add(time.Hour)
	if err := statusSvc.SoftDelete(ctx, content.LoaiNoiDungKinh, kinh.ID); err != nil {
		t.Fatalf("SoftDelete lỗi: %v", err)
	}
	if _, err := kinhSvc.Get(ctx, kinh.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Get sau SoftDelete err = %v, muốn ErrNotFound", err)
	}
	var raw content.Kinh
	if err := db.Collection("kinh").FindOne(ctx, bson.M{"_id": kinh.ID}).Decode(&raw); err != nil {
		t.Fatalf("đọc raw kinh lỗi: %v", err)
	}
	if !raw.DaXoa || raw.DeletedAt == nil || raw.PhienBan != 5 {
		t.Errorf("Kinh sau SoftDelete sai: %+v", raw)
	}
	statusAssertLastTimKiem(t, ctx, db, "Kinh", kinh.ID, "Delete")
	statusAssertTimKiemCount(t, ctx, db, kinh.ID.Hex(), 4)
	if n, _ := db.Collection("muc_con").CountDocuments(ctx, bson.M{"kinhId": kinh.ID, "daXoa": false}, nil); n != 0 {
		t.Errorf("còn %d mục con active sau SoftDelete", n)
	}
	if n, _ := db.Collection("doan").CountDocuments(ctx, bson.M{"kinhId": kinh.ID, "daXoa": false}, nil); n != 0 {
		t.Errorf("còn %d Đoạn active sau SoftDelete", n)
	}
	if err := statusSvc.SoftDelete(ctx, content.LoaiNoiDungKinh, kinh.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("SoftDelete lần 2 err = %v, muốn ErrNotFound", err)
	}

	// Kiểm tra outbox được ghi trong cùng transaction với thay đổi trạng thái:
	// nếu update bị conflict phienBan thì không có outbox mới.
	kinh2, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Khác", BoID: bo.ID,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm 1", ThuTu: 1}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh 2 lỗi: %v", err)
	}
	before := statusCountTimKiem(t, ctx, db)
	if err := statusSvc.SetTrangThai(ctx, content.LoaiNoiDungKinh, kinh2.ID, content.TrangThaiLuuTru); err == nil {
		t.Error("Kinh2 Nháp → Lưu trữ phải lỗi")
	}
	if got := statusCountTimKiem(t, ctx, db); got != before {
		t.Errorf("transition lỗi không được ghi outbox: before=%d after=%d", before, got)
	}
}

func TestStatusServiceUnknownCollection(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	q := outbox.NewQueue(db)
	svc := content.NewStatusService(db, q)
	if err := svc.SoftDelete(ctx, "KhongCo", bson.NewObjectID()); err == nil {
		t.Fatal("SoftDelete loại lạ phải lỗi")
	}
}
