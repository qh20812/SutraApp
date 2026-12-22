//go:build integration

package content_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
)

type publicOtherEnv struct {
	db         *database.DB
	ctx        context.Context
	q          *outbox.Queue
	boSvc      *content.BoService
	kinhSvc    *content.KinhService
	truyenSvc  *content.TruyenService
	thanChu    *content.ThanChuService
	statusSvc  *content.StatusService
	tagSvc     *content.TagService
	chuDeSvc   *content.ChuDeService
	pubTruyen  *content.PublicTruyenService
	pubThanChu *content.PublicThanChuService
}

func newPublicOtherEnv(t *testing.T) *publicOtherEnv {
	t.Helper()
	db, ctx, cancel := newContentDB(t)
	t.Cleanup(cancel)
	q := outbox.NewQueue(db)
	env := &publicOtherEnv{
		db: db, ctx: ctx, q: q,
		boSvc:      content.NewBoService(db),
		kinhSvc:    content.NewKinhService(db, q),
		truyenSvc:  content.NewTruyenService(db, q),
		thanChu:    content.NewThanChuService(db, q),
		statusSvc:  content.NewStatusService(db, q),
		tagSvc:     content.NewTagService(db, q),
		chuDeSvc:   content.NewChuDeService(db, q),
		pubTruyen:  content.NewPublicTruyenService(db),
		pubThanChu: content.NewPublicThanChuService(db),
	}
	for name, fn := range map[string]func(context.Context) error{
		"outbox":  q.EnsureIndexes,
		"bo":      env.boSvc.EnsureIndexes,
		"kinh":    env.kinhSvc.EnsureIndexes,
		"truyen":  env.truyenSvc.EnsureIndexes,
		"thanchu": env.thanChu.EnsureIndexes,
		"tag":     env.tagSvc.EnsureIndexes,
		"chude":   env.chuDeSvc.EnsureIndexes,
	} {
		if err := fn(ctx); err != nil {
			t.Fatalf("EnsureIndexes %s: %v", name, err)
		}
	}
	return env
}

func TestPublicTruyenDetailOnlyPublishedRedirectDoanTombstone(t *testing.T) {
	env := newPublicOtherEnv(t)
	if _, err := env.chuDeSvc.Create(env.ctx, content.ChuDeInput{Slug: "nhan-qua", Ten: "Nhân quả", ThuTu: 1}); err != nil {
		t.Fatalf("tạo Chủ đề: %v", err)
	}
	truyen, err := env.truyenSvc.Create(env.ctx, content.TruyenInput{
		Ten: "Chuyện người ăn thịt chó", Slug: "truyen-mau", NguonTrichDan: "Nguồn mẫu tự soạn",
		ChuDe: []string{"nhan-qua"}, TrangThai: content.TrangThaiXuatBan, ThuTu: 1,
		Doan: []content.DoanInput{{NoiDung: "Đoạn một."}, {NoiDung: "Đoạn hai."}, {NoiDung: "Đoạn ba sẽ bị xoá."}},
	})
	if err != nil {
		t.Fatalf("tạo Truyện Xuất bản: %v", err)
	}
	if _, err := env.truyenSvc.Create(env.ctx, content.TruyenInput{
		Ten: "Truyện Nháp", Slug: "truyen-nhap", ChuDe: []string{"nhan-qua"},
		TrangThai: content.TrangThaiNhap, Doan: []content.DoanInput{{NoiDung: "Nháp."}},
	}); err != nil {
		t.Fatalf("tạo Truyện Nháp: %v", err)
	}
	archived, err := env.truyenSvc.Create(env.ctx, content.TruyenInput{
		Ten: "Truyện Lưu trữ", Slug: "truyen-luu-tru", ChuDe: []string{"nhan-qua"},
		TrangThai: content.TrangThaiXuatBan, Doan: []content.DoanInput{{NoiDung: "Lưu trữ."}},
	})
	if err != nil {
		t.Fatalf("tạo Truyện Lưu trữ: %v", err)
	}
	if err := env.statusSvc.SetTrangThai(env.ctx, "Truyen", archived.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ Truyện: %v", err)
	}

	detail, redirect, err := env.pubTruyen.Detail(env.ctx, "truyen-mau")
	if err != nil || redirect != "" {
		t.Fatalf("Detail Truyện: err=%v redirect=%q", err, redirect)
	}
	if detail.ID != truyen.ID.Hex() || detail.Slug != "truyen-mau" || detail.Ten != "Chuyện người ăn thịt chó" {
		t.Fatalf("header Truyện sai: %+v", detail)
	}
	if detail.NguonTrichDan != "Nguồn mẫu tự soạn" || len(detail.ChuDe) != 1 || detail.ChuDe[0] != "nhan-qua" {
		t.Fatalf("Nguồn/Chủ đề sai: %+v", detail)
	}
	if len(detail.Doan) != 3 || detail.Doan[0].NoiDung != "Đoạn một." || detail.Doan[2].NoiDung != "Đoạn ba sẽ bị xoá." {
		t.Fatalf("Đoạn sai: %+v", detail.Doan)
	}
	if detail.Doan[0].ThuTu != 1 || detail.Doan[1].ThuTu != 2 || detail.Doan[0].ID == "" {
		t.Fatalf("thứ tự/ID Đoạn sai: %+v", detail.Doan)
	}

	// Bỏ Đoạn cuối + đổi slug: Đoạn cũ bị tombstone, slug cũ redirect, dữ liệu mới đúng.
	cur, err := env.truyenSvc.GetDetail(env.ctx, truyen.ID)
	if err != nil {
		t.Fatalf("đọc Truyện hiện tại: %v", err)
	}
	if _, err := env.truyenSvc.Update(env.ctx, truyen.ID, content.TruyenInput{
		Ten: cur.Ten, Slug: "truyen-mau-moi", NguonTrichDan: cur.NguonTrichDan, ChuDe: cur.ChuDe,
		AnhBia: cur.AnhBia, TrangThai: cur.TrangThai, ThuTu: cur.ThuTu, PhienBan: cur.PhienBan,
		Doan: []content.DoanInput{
			{ID: cur.Doan[0].ID, NoiDung: cur.Doan[0].NoiDung},
			{ID: cur.Doan[1].ID, NoiDung: cur.Doan[1].NoiDung},
		},
	}); err != nil {
		t.Fatalf("cập nhật Truyện đổi slug/bỏ Đoạn: %v", err)
	}
	updated, redirect, err := env.pubTruyen.Detail(env.ctx, "truyen-mau-moi")
	if err != nil || redirect != "" {
		t.Fatalf("Detail slug mới: err=%v redirect=%q", err, redirect)
	}
	if len(updated.Doan) != 2 {
		t.Fatalf("Đoạn tombstone không được trả công khai: %+v", updated.Doan)
	}
	var tombstone content.Doan
	if err := env.db.Collection(content.CollectionDoan).FindOne(env.ctx, bson.M{"_id": cur.Doan[2].ID}).Decode(&tombstone); err != nil {
		t.Fatalf("đọc Đoạn tombstone: %v", err)
	}
	if !tombstone.DaXoa {
		t.Fatalf("Đoạn bị bỏ phải được tombstone")
	}
	redirectData, redirectSlug, err := env.pubTruyen.Detail(env.ctx, "truyen-mau")
	if err != nil || redirectSlug != "truyen-mau-moi" {
		t.Fatalf("slug cũ phải redirect: err=%v redirect=%q data=%+v", err, redirectSlug, redirectData)
	}

	// Chỉ Xuất bản; redirect dừng khi bản ghi đích bị Lưu trữ.
	for _, slug := range []string{"truyen-nhap", "truyen-luu-tru", "khong-ton-tai"} {
		if _, redirect, err := env.pubTruyen.Detail(env.ctx, slug); !errors.Is(err, content.ErrNotFound) || redirect != "" {
			t.Errorf("Truyện %s phải 404, got err=%v redirect=%q", slug, err, redirect)
		}
	}
	if err := env.statusSvc.SetTrangThai(env.ctx, "Truyen", truyen.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ Truyện đích: %v", err)
	}
	if _, redirect, err := env.pubTruyen.Detail(env.ctx, "truyen-mau"); !errors.Is(err, content.ErrNotFound) || redirect != "" {
		t.Errorf("slug cũ khi đích Lưu trữ phải 404, got err=%v redirect=%q", err, redirect)
	}
	if _, _, err := env.pubTruyen.Detail(env.ctx, "truyen-mau-moi"); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Truyện Lưu trữ đọc trực tiếp phải ErrNotFound, got %v", err)
	}
}

func TestPublicThanChuDetailLinkedKinhVisibilityAndRedirect(t *testing.T) {
	env := newPublicOtherEnv(t)
	bo, err := env.boSvc.Create(env.ctx, content.BoInput{Ten: "Kinh Đại Thừa", HePhai: content.HePhaiDaiThua})
	if err != nil {
		t.Fatalf("tạo Bộ: %v", err)
	}
	kinhPub, err := env.kinhSvc.Create(env.ctx, content.KinhInput{
		Ten: "Kinh Dược Sư", Slug: "kinh-duoc-su", BoID: bo.ID, TrangThai: content.TrangThaiXuatBan,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm Một", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Kinh Dược Sư."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Xuất bản: %v", err)
	}
	kinhNhap, err := env.kinhSvc.Create(env.ctx, content.KinhInput{
		Ten: "Kinh Nháp", Slug: "kinh-nhap-lien-quan", BoID: bo.ID, TrangThai: content.TrangThaiNhap,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm Nháp", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Nháp."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Nháp: %v", err)
	}
	tag1, err := env.tagSvc.Create(env.ctx, content.TagInput{Slug: "bat-nha", Ten: "Bát Nhã"})
	if err != nil {
		t.Fatalf("tạo Tag 1: %v", err)
	}
	tag2, err := env.tagSvc.Create(env.ctx, content.TagInput{Slug: "tri-tung", Ten: "Trì tụng"})
	if err != nil {
		t.Fatalf("tạo Tag 2: %v", err)
	}

	thanChu, err := env.thanChu.Create(env.ctx, content.ThanChuInput{
		Ten: "Thần Chú Dược Sư", Slug: "than-chu-duoc-su", LoaiChu: content.LoaiChuDaLaNi,
		LoiChu: "Nam mô Dược Sư\nTụng 21 lần.", YNghiaCongDung: "Cầu an lành.", CachTung: "Tụng mỗi ngày.",
		SoLanGoiY: 21, Nguon: "Kinh Dược Sư", KinhLienQuanID: &kinhPub.ID,
		TagIDs: []bson.ObjectID{tag1.ID, tag2.ID}, TrangThai: content.TrangThaiXuatBan,
	})
	if err != nil {
		t.Fatalf("tạo Thần chú Xuất bản: %v", err)
	}
	detail, redirect, err := env.pubThanChu.Detail(env.ctx, "than-chu-duoc-su")
	if err != nil || redirect != "" {
		t.Fatalf("Detail Thần chú: err=%v redirect=%q", err, redirect)
	}
	if detail.ID != thanChu.ID.Hex() || detail.Slug != "than-chu-duoc-su" || detail.Ten != "Thần Chú Dược Sư" {
		t.Fatalf("header Thần chú sai: %+v", detail)
	}
	if detail.LoaiChu != content.LoaiChuDaLaNi || detail.LoiChu != "Nam mô Dược Sư\nTụng 21 lần." || detail.SoLanGoiY != 21 {
		t.Fatalf("field Thần chú sai: %+v", detail)
	}
	if detail.YNghiaCongDung != "Cầu an lành." || detail.CachTung != "Tụng mỗi ngày." || detail.Nguon != "Kinh Dược Sư" {
		t.Fatalf("nội dung Thần chú sai: %+v", detail)
	}
	if len(detail.Tags) != 2 || detail.Tags[0] != "bat-nha" || detail.Tags[1] != "tri-tung" {
		t.Fatalf("Tags Thần chú sai: %+v", detail.Tags)
	}
	if detail.KinhLienQuan == nil || detail.KinhLienQuan.ID != kinhPub.ID.Hex() || detail.KinhLienQuan.Slug != "kinh-duoc-su" || detail.KinhLienQuan.Ten != "Kinh Dược Sư" {
		t.Fatalf("Kinh liên quan công khai sai: %+v", detail.KinhLienQuan)
	}

	// Thần chú liên kết Kinh Nháp → ẩn Kinh liên quan.
	hidden, err := env.thanChu.Create(env.ctx, content.ThanChuInput{
		Ten: "Thần Chú Ẩn Kinh", Slug: "than-chu-an-kinh", LoiChu: "Chú.", SoLanGoiY: 3,
		KinhLienQuanID: &kinhNhap.ID, TrangThai: content.TrangThaiXuatBan,
	})
	if err != nil {
		t.Fatalf("tạo Thần chú liên kết Kinh Nháp: %v", err)
	}
	hiddenDetail, _, err := env.pubThanChu.Detail(env.ctx, "than-chu-an-kinh")
	if err != nil {
		t.Fatalf("Detail Thần chú ẩn Kinh: %v", err)
	}
	if hiddenDetail.KinhLienQuan != nil || hiddenDetail.Tags == nil {
		t.Fatalf("Kinh liên quan Nháp phải nil, Tags phải mảng rỗng: %+v", hiddenDetail)
	}
	if hide, err := env.db.Collection(content.CollectionKinh).UpdateOne(env.ctx, bson.M{"_id": kinhPub.ID}, bson.M{"$set": bson.M{"trangThai": content.TrangThaiLuuTru}}); err != nil || hide.ModifiedCount != 1 {
		t.Fatalf("Lưu trữ Kinh liên quan: err=%v modified=%d", err, hide.ModifiedCount)
	}
	afterArchive, _, err := env.pubThanChu.Detail(env.ctx, "than-chu-duoc-su")
	if err != nil {
		t.Fatalf("Detail Thần chú sau Lưu trữ Kinh: %v", err)
	}
	if afterArchive.KinhLienQuan != nil {
		t.Fatalf("Kinh liên quan bị Lưu trữ phải ẩn: %+v", afterArchive.KinhLienQuan)
	}

	// Thần chú Nháp/Lưu trữ ẩn; redirect khi đổi slug và dừng khi Lưu trữ.
	if _, err := env.thanChu.Create(env.ctx, content.ThanChuInput{
		Ten: "Thần chú Nháp", Slug: "than-chu-nhap", LoiChu: "Nháp", SoLanGoiY: 1, TrangThai: content.TrangThaiNhap,
	}); err != nil {
		t.Fatalf("tạo Thần chú Nháp: %v", err)
	}
	if _, redirect, err := env.pubThanChu.Detail(env.ctx, "than-chu-nhap"); !errors.Is(err, content.ErrNotFound) || redirect != "" {
		t.Errorf("Thần chú Nháp phải 404, got err=%v redirect=%q", err, redirect)
	}
	cur, err := env.thanChu.Get(env.ctx, thanChu.ID)
	if err != nil {
		t.Fatalf("đọc Thần chú hiện tại: %v", err)
	}
	if _, err := env.thanChu.Update(env.ctx, thanChu.ID, content.ThanChuInput{
		Ten: cur.Ten, Slug: "than-chu-duoc-su-moi", LoaiChu: cur.LoaiChu, LoiChu: cur.LoiChu,
		YNghiaCongDung: cur.YNghiaCongDung, CachTung: cur.CachTung, SoLanGoiY: cur.SoLanGoiY,
		Nguon: cur.Nguon, KinhLienQuanID: cur.KinhLienQuanID, TagIDs: cur.TagIDs,
		AnhBia: cur.AnhBia, TrangThai: cur.TrangThai, ThuTu: cur.ThuTu, PhienBan: cur.PhienBan,
	}); err != nil {
		t.Fatalf("đổi slug Thần chú: %v", err)
	}
	if _, redirect, err := env.pubThanChu.Detail(env.ctx, "than-chu-duoc-su"); err != nil || redirect != "than-chu-duoc-su-moi" {
		t.Fatalf("slug cũ Thần chú phải redirect: err=%v redirect=%q", err, redirect)
	}
	if err := env.statusSvc.SetTrangThai(env.ctx, "ThanChu", thanChu.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ Thần chú: %v", err)
	}
	if _, redirect, err := env.pubThanChu.Detail(env.ctx, "than-chu-duoc-su"); !errors.Is(err, content.ErrNotFound) || redirect != "" {
		t.Errorf("slug cũ khi Thần chú Lưu trữ phải 404, got err=%v redirect=%q", err, redirect)
	}
	if _, _, err := env.pubThanChu.Detail(env.ctx, "than-chu-duoc-su-moi"); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Thần chú Lưu trữ phải ErrNotFound, got %v", err)
	}
	_ = hidden
}
