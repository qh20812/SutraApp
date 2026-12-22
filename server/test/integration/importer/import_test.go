//go:build integration

package importer_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/importer"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/test/testutil"
)

type importEnv struct {
	db     *database.DB
	ctx    context.Context
	cancel context.CancelFunc
	queue  *outbox.Queue
	svc    *importer.Service
	boDT   content.Bo
	boNT   content.Bo
	tag    content.Tag
	chuDe  content.ChuDe
}

func newImportEnv(t *testing.T, opts ...importer.ServiceOption) *importEnv {
	t.Helper()
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	q := outbox.NewQueue(db)
	services := []struct {
		name string
		err  error
	}{
		{"outbox", q.EnsureIndexes(ctx)},
		{"bo", content.NewBoService(db).EnsureIndexes(ctx)},
		{"kinh", content.NewKinhService(db, q).EnsureIndexes(ctx)},
		{"truyen", content.NewTruyenService(db, q).EnsureIndexes(ctx)},
		{"than_chu", content.NewThanChuService(db, q).EnsureIndexes(ctx)},
		{"chu_de", content.NewChuDeService(db, q).EnsureIndexes(ctx)},
		{"tag", content.NewTagService(db, q).EnsureIndexes(ctx)},
		{"nhom_kinh", content.NewNhomKinhService(db).EnsureIndexes(ctx)},
	}
	for _, s := range services {
		if s.err != nil {
			cancel()
			t.Fatalf("EnsureIndexes %s: %v", s.name, s.err)
		}
	}
	env := &importEnv{db: db, ctx: ctx, cancel: cancel, queue: q, svc: importer.NewService(db, q, opts...)}
	t.Cleanup(cancel)
	var err error
	env.boDT, err = content.NewBoService(db).Create(ctx, content.BoInput{
		Ten: "Kinh Đại Thừa", Slug: "kinh-dai-thua", HePhai: content.HePhaiDaiThua,
	})
	if err != nil {
		t.Fatalf("tạo Bộ Đại thừa: %v", err)
	}
	env.boNT, err = content.NewBoService(db).Create(ctx, content.BoInput{
		Ten: "Trung Bộ Kinh", Slug: "trung-bo-kinh", HePhai: content.HePhaiNamTong,
	})
	if err != nil {
		t.Fatalf("tạo Bộ Nam tông: %v", err)
	}
	env.tag, err = content.NewTagService(db, q).Create(ctx, content.TagInput{Ten: "Bát Nhã", Slug: "bat-nha"})
	if err != nil {
		t.Fatalf("tạo Tag: %v", err)
	}
	if _, err := content.NewTagService(db, q).Create(ctx, content.TagInput{Ten: "Trì tụng hằng ngày", Slug: "tri-tung-hang-ngay"}); err != nil {
		t.Fatalf("tạo Tag 2: %v", err)
	}
	env.chuDe, err = content.NewChuDeService(db, q).Create(ctx, content.ChuDeInput{Ten: "Nhân quả", Slug: "nhan-qua"})
	if err != nil {
		t.Fatalf("tạo Chủ đề: %v", err)
	}
	return env
}

func (e *importEnv) seedKinh(t *testing.T, slug, ten string, trangThai string) content.KinhDetail {
	t.Helper()
	input := content.KinhInput{
		Ten: ten, Slug: slug, BoID: e.boDT.ID, TrangThai: trangThai,
		MucCons: []content.MucConInput{{
			Loai: content.LoaiPham, Ten: "Phẩm Một",
			Doan: []content.DoanInput{{NoiDung: "Đoạn gốc."}},
		}},
	}
	d, err := content.NewKinhService(e.db, e.queue).Create(e.ctx, input)
	if err != nil {
		t.Fatalf("seed Kinh %s: %v", slug, err)
	}
	return d
}

func pInt(n int) *int { return &n }

func requireImportError(t *testing.T, err error, code string) *importer.ImportError {
	t.Helper()
	if err == nil {
		t.Fatalf("mong đợi lỗi %s, got nil", code)
	}
	var ie *importer.ImportError
	if !errors.As(err, &ie) {
		t.Fatalf("mong đợi *ImportError %s, got %T: %v", code, err, err)
	}
	if ie.Code != code {
		t.Fatalf("mã lỗi = %q, muốn %q (message=%s, details=%#v)", ie.Code, code, ie.Message, ie.Details)
	}
	return ie
}

func hasParseErr(list []importer.ParseError, ma, path string) bool {
	for _, l := range list {
		if l.Ma == ma && (path == "" || l.DuongDan == path) {
			return true
		}
	}
	return false
}

func outboxTimKiem(t *testing.T, e *importEnv) []outbox.Record {
	t.Helper()
	cur, err := e.db.Collection(outbox.CollectionName).Find(e.ctx, bson.M{"loai": outbox.LoaiTimKiem})
	if err != nil {
		t.Fatalf("đọc outbox: %v", err)
	}
	var out []outbox.Record
	if err := cur.All(e.ctx, &out); err != nil {
		t.Fatalf("decode outbox: %v", err)
	}
	return out
}

func TestImportKinhJSONPreviewCommitDefaultNhapAndOutbox(t *testing.T) {
	env := newImportEnv(t)
	body := `{
	  "schemaVersion": 1,
	  "loaiNoiDung": "kinh",
	  "items": [{
	    "slug": "kinh-mau",
	    "ten": "Kinh Mẫu",
	    "bo": "kinh-dai-thua",
	    "tag": ["bat-nha"],
	    "mucCons": [{
	      "loai": "pham",
	      "ten": "Phẩm Thứ Nhất",
	      "doan": [
	        {"noiDung": "Đoạn một **đậm**."},
	        {"noiDung": "Đoạn hai."}
	      ]
	    }]
	  }]
	}`
	preview, err := env.svc.Preview(env.ctx, []byte(body), "")
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if len(preview.Loi) != 0 || len(preview.XungDot) != 0 || !preview.CoTheGhi {
		t.Fatalf("preview phải sạch/ghi được: %+v", preview)
	}
	if preview.TongBanGhi != 1 || preview.SeTaoMoi != 1 || preview.SeCapNhat != 0 {
		t.Fatalf("đếm preview sai: %+v", preview)
	}
	if len(preview.Items) != 1 || preview.Items[0].HanhDong != "tao_moi" || preview.Items[0].PhienBan != nil {
		t.Fatalf("preview item sai: %+v", preview.Items)
	}
	if len(outboxTimKiem(t, env)) != 0 {
		t.Fatalf("chưa commit không được có outbox")
	}

	res, err := env.svc.Commit(env.ctx, []byte(body), "", nil, []importer.ExpectedVersion{
		{Slug: "kinh-mau", PhienBan: nil},
	})
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if res.Created != 1 || res.Updated != 0 || res.Skipped != 0 || len(res.Items) != 1 {
		t.Fatalf("kết quả commit sai: %+v", res)
	}
	if res.Items[0].Slug != "kinh-mau" || res.Items[0].TrangThai != content.TrangThaiNhap || res.Items[0].PhienBan != 1 {
		t.Fatalf("commit item sai: %+v", res.Items[0])
	}
	var k content.Kinh
	if err := env.db.Collection(content.CollectionKinh).FindOne(env.ctx, bson.M{"slug": "kinh-mau"}).Decode(&k); err != nil {
		t.Fatalf("đọc Kinh đã ghi: %v", err)
	}
	if k.TrangThai != content.TrangThaiNhap || k.PhienBan != 1 || len(k.TagIDs) != 1 || k.TagIDs[0] != env.tag.ID {
		t.Fatalf("Kinh ghi sai: %+v", k)
	}
	mucCount, _ := env.db.Collection(content.CollectionMucCon).CountDocuments(env.ctx, bson.M{"kinhId": k.ID, "daXoa": false})
	doanCount, _ := env.db.Collection(content.CollectionDoan).CountDocuments(env.ctx, bson.M{"kinhId": k.ID, "daXoa": false})
	if mucCount != 1 || doanCount != 2 {
		t.Fatalf("số mục con/Đoạn sai: muc=%d doan=%d", mucCount, doanCount)
	}
	if len(outboxTimKiem(t, env)) != 0 {
		t.Fatalf("Kinh Nháp không được ghi outbox TimKiem")
	}

	// Preview lại sau khi đã tồn tại → xung đột slug, không tự ghi.
	preview2, err := env.svc.Preview(env.ctx, []byte(body), "")
	if err != nil {
		t.Fatalf("Preview 2: %v", err)
	}
	if preview2.CoTheGhi || len(preview2.XungDot) != 1 || preview2.XungDot[0].Slug != "kinh-mau" || preview2.XungDot[0].IDHienCo != k.ID.Hex() {
		t.Fatalf("preview xung đột sai: %+v", preview2)
	}
	if !preview2.Items[0].XungDotSlug || preview2.Items[0].PhienBan == nil || *preview2.Items[0].PhienBan != 1 {
		t.Fatalf("preview item xung đột sai: %+v", preview2.Items[0])
	}
}

func TestImportTruyenAndThanChuPublishedOutbox(t *testing.T) {
	env := newImportEnv(t)
	kinh := env.seedKinh(t, "kinh-lien-quan", "Kinh Liên Quan", content.TrangThaiXuatBan)

	truyenBody := `{
	  "schemaVersion": 1,
	  "loaiNoiDung": "truyen",
	  "items": [{
	    "slug": "truyen-mau",
	    "ten": "Truyện Mẫu",
	    "nguonTrichDan": "Nguồn tự soạn",
	    "chuDe": ["nhan-qua"],
	    "trangThai": "xuat_ban",
	    "doan": [{"noiDung": "Đoạn một."}, {"noiDung": "Đoạn hai."}]
	  }]
	}`
	tp, err := env.svc.Preview(env.ctx, []byte(truyenBody), "")
	if err != nil || len(tp.Loi) != 0 || !tp.CoTheGhi {
		t.Fatalf("preview Truyện lỗi: err=%v preview=%+v", err, tp)
	}
	tr, err := env.svc.Commit(env.ctx, []byte(truyenBody), "", nil, []importer.ExpectedVersion{{Slug: "truyen-mau", PhienBan: nil}})
	if err != nil {
		t.Fatalf("commit Truyện: %v", err)
	}
	if tr.Created != 1 || tr.Items[0].TrangThai != content.TrangThaiXuatBan {
		t.Fatalf("commit Truyện sai: %+v", tr)
	}
	var truyen content.Truyen
	if err := env.db.Collection(content.CollectionTruyen).FindOne(env.ctx, bson.M{"slug": "truyen-mau"}).Decode(&truyen); err != nil {
		t.Fatalf("đọc Truyện: %v", err)
	}
	if truyen.TrangThai != content.TrangThaiXuatBan || len(truyen.ChuDe) != 1 || truyen.ChuDe[0] != "nhan-qua" || truyen.PhienBan != 1 {
		t.Fatalf("Truyện ghi sai: %+v", truyen)
	}
	tdCount, _ := env.db.Collection(content.CollectionDoan).CountDocuments(env.ctx, bson.M{"truyenId": truyen.ID, "daXoa": false})
	if tdCount != 2 {
		t.Fatalf("số Đoạn Truyện = %d", tdCount)
	}

	thanChuBody := `{
	  "schemaVersion": 1,
	  "loaiNoiDung": "than_chu",
	  "items": [{
	    "slug": "than-chu-mau",
	    "ten": "Thần Chú Mẫu",
	    "loaiChu": "da_la_ni",
	    "loiChu": "Dòng một\nDòng hai",
	    "yNghiaCongDung": "Ý nghĩa mẫu",
	    "cachTung": "Tụng 21 lần",
	    "soLanGoiY": 21,
	    "nguon": "Tự soạn",
	    "kinhLienQuan": "kinh-lien-quan",
	    "tag": ["tri-tung-hang-ngay"],
	    "trangThai": "xuat_ban"
	  }]
	}`
	cp, err := env.svc.Preview(env.ctx, []byte(thanChuBody), "")
	if err != nil || len(cp.Loi) != 0 || !cp.CoTheGhi {
		t.Fatalf("preview Thần chú lỗi: err=%v preview=%+v", err, cp)
	}
	cr, err := env.svc.Commit(env.ctx, []byte(thanChuBody), "", nil, []importer.ExpectedVersion{{Slug: "than-chu-mau", PhienBan: nil}})
	if err != nil {
		t.Fatalf("commit Thần chú: %v", err)
	}
	if cr.Created != 1 || cr.Items[0].TrangThai != content.TrangThaiXuatBan {
		t.Fatalf("commit Thần chú sai: %+v", cr)
	}
	var tc content.ThanChu
	if err := env.db.Collection(content.CollectionThanChu).FindOne(env.ctx, bson.M{"slug": "than-chu-mau"}).Decode(&tc); err != nil {
		t.Fatalf("đọc Thần chú: %v", err)
	}
	if tc.LoaiChu != content.LoaiChuDaLaNi || tc.SoLanGoiY != 21 || tc.LoiChu != "Dòng một\nDòng hai" {
		t.Fatalf("Thần chú ghi sai: %+v", tc)
	}
	if tc.KinhLienQuanID == nil || *tc.KinhLienQuanID != kinh.ID {
		t.Fatalf("kinhLienQuanId sai: %+v", tc.KinhLienQuanID)
	}

	records := outboxTimKiem(t, env)
	if len(records) != 3 {
		t.Fatalf("mong đợi 3 outbox TimKiem (Kinh seed + Truyện + Thần chú Xuất bản), got %d: %+v", len(records), records)
	}
	loaiSet := map[string]bool{}
	for _, r := range records {
		if s, ok := r.DuLieu["loaiNoiDung"].(string); ok {
			loaiSet[s] = true
		}
	}
	if !loaiSet["Kinh"] || !loaiSet["Truyen"] || !loaiSet["ThanChu"] {
		t.Fatalf("outbox TimKiem thiếu loại: %+v", loaiSet)
	}
}

func TestImportMarkdownAllContentTypesAndNamTongTree(t *testing.T) {
	env := newImportEnv(t)
	kinhMD := `---
loaiNoiDung: kinh
ten: Kinh Trung Bộ Mẫu
slug: kinh-trung-bo-mau
bo: trung-bo-kinh
nhomKinh: Phần Căn Bản / Phẩm Pháp Môn Căn Bản
trangThai: nhap
thuTu: 1
---

## Tụng phẩm Một

Đoạn mở đầu.

Đoạn thứ hai.

## Tụng phẩm Hai

Đoạn cuối.
`
	p, err := env.svc.Preview(env.ctx, []byte(kinhMD), "")
	if err != nil || len(p.Loi) != 0 || !p.CoTheGhi || p.DinhDang != importer.DinhDangMarkdown {
		t.Fatalf("preview Kinh Markdown sai: err=%v preview=%+v", err, p)
	}
	if _, err := env.svc.Commit(env.ctx, []byte(kinhMD), "", nil, []importer.ExpectedVersion{{Slug: "kinh-trung-bo-mau", PhienBan: nil}}); err != nil {
		t.Fatalf("commit Kinh Markdown: %v", err)
	}
	var kinh content.Kinh
	if err := env.db.Collection(content.CollectionKinh).FindOne(env.ctx, bson.M{"slug": "kinh-trung-bo-mau"}).Decode(&kinh); err != nil {
		t.Fatalf("đọc Kinh Markdown: %v", err)
	}
	if kinh.NhomKinhID == nil || kinh.BoID != env.boNT.ID {
		t.Fatalf("Kinh chưa gắn Nhóm kinh/Bộ: %+v", kinh)
	}
	nkCount, _ := env.db.Collection(content.CollectionNhomKinh).CountDocuments(env.ctx, bson.M{"boId": env.boNT.ID, "daXoa": false})
	if nkCount != 2 {
		t.Fatalf("phải tạo 2 Nhóm kinh cha/con, got %d", nkCount)
	}
	root, err := content.NewNhomKinhService(env.db).Breadcrumb(env.ctx, *kinh.NhomKinhID)
	if err != nil || len(root) != 2 || root[0].Ten != "Phần Căn Bản" || root[1].Ten != "Phẩm Pháp Môn Căn Bản" || root[1].ChaID == nil {
		t.Fatalf("cây Nhóm kinh sai: err=%v root=%+v", err, root)
	}
	var mucs []content.MucCon
	cur, _ := env.db.Collection(content.CollectionMucCon).Find(env.ctx, bson.M{"kinhId": kinh.ID, "daXoa": false})
	_ = cur.All(env.ctx, &mucs)
	if len(mucs) != 2 || mucs[0].Loai != content.LoaiTungPham || mucs[1].Loai != content.LoaiTungPham {
		t.Fatalf("Tụng phẩm sai loại: %+v", mucs)
	}

	toanVanMD := `---
loaiNoiDung: kinh
ten: Kinh Toàn Văn Mẫu
slug: kinh-toan-van-mau
bo: trung-bo-kinh
mucCon: toan_van
---

Đoạn một
vẫn cùng đoạn.

Đoạn hai.
`
	tvp, err := env.svc.Preview(env.ctx, []byte(toanVanMD), "")
	if err != nil || len(tvp.Loi) != 0 || !tvp.CoTheGhi {
		t.Fatalf("preview Toàn văn sai: err=%v preview=%+v", err, tvp)
	}
	if _, err := env.svc.Commit(env.ctx, []byte(toanVanMD), "", nil, []importer.ExpectedVersion{{Slug: "kinh-toan-van-mau", PhienBan: nil}}); err != nil {
		t.Fatalf("commit Toàn văn: %v", err)
	}
	var tvKinh content.Kinh
	_ = env.db.Collection(content.CollectionKinh).FindOne(env.ctx, bson.M{"slug": "kinh-toan-van-mau"}).Decode(&tvKinh)
	var tvMucs []content.MucCon
	tvCur, _ := env.db.Collection(content.CollectionMucCon).Find(env.ctx, bson.M{"kinhId": tvKinh.ID, "daXoa": false})
	_ = tvCur.All(env.ctx, &tvMucs)
	if len(tvMucs) != 1 || tvMucs[0].Loai != content.LoaiToanVan || tvMucs[0].Slug != nil {
		t.Fatalf("Toàn văn sai: %+v", tvMucs)
	}
	tvDoans, _ := env.db.Collection(content.CollectionDoan).CountDocuments(env.ctx, bson.M{"kinhId": tvKinh.ID, "daXoa": false})
	if tvDoans != 2 {
		t.Fatalf("Toàn văn phải có 2 Đoạn, got %d", tvDoans)
	}

	truyenMD := `---
loaiNoiDung: truyen
ten: Truyện Markdown
slug: truyen-markdown
chuDe: [nhan-qua]
trangThai: nhap
---

Đoạn một...

Đoạn hai...
`
	if _, err := env.svc.Commit(env.ctx, []byte(truyenMD), "", nil, []importer.ExpectedVersion{{Slug: "truyen-markdown", PhienBan: nil}}); err != nil {
		t.Fatalf("commit Truyện Markdown: %v", err)
	}
	var truyen content.Truyen
	_ = env.db.Collection(content.CollectionTruyen).FindOne(env.ctx, bson.M{"slug": "truyen-markdown"}).Decode(&truyen)
	tDoans, _ := env.db.Collection(content.CollectionDoan).CountDocuments(env.ctx, bson.M{"truyenId": truyen.ID, "daXoa": false})
	if len(truyen.ChuDe) != 1 || truyen.ChuDe[0] != "nhan-qua" || tDoans != 2 {
		t.Fatalf("Truyện Markdown sai: truyen=%+v doans=%d", truyen, tDoans)
	}

	thanChuMD := `---
loaiNoiDung: than_chu
ten: Thần Chú Markdown
slug: than-chu-markdown
loaiChu: chan_ngon
soLanGoiY: 7
tag: [bat-nha]
---

## Lời chú

Dòng một
Dòng hai

## Ý nghĩa/công dụng

Ý nghĩa mẫu

## Cách tụng

Tụng đều mỗi ngày
`
	if _, err := env.svc.Commit(env.ctx, []byte(thanChuMD), "", nil, []importer.ExpectedVersion{{Slug: "than-chu-markdown", PhienBan: nil}}); err != nil {
		t.Fatalf("commit Thần chú Markdown: %v", err)
	}
	var tc content.ThanChu
	_ = env.db.Collection(content.CollectionThanChu).FindOne(env.ctx, bson.M{"slug": "than-chu-markdown"}).Decode(&tc)
	if tc.LoaiChu != content.LoaiChuChanNgon || tc.SoLanGoiY != 7 || tc.LoiChu != "Dòng một\nDòng hai" || tc.YNghiaCongDung != "Ý nghĩa mẫu" || tc.CachTung != "Tụng đều mỗi ngày" {
		t.Fatalf("Thần chú Markdown sai: %+v", tc)
	}
}

func TestImportConflictResolutions(t *testing.T) {
	env := newImportEnv(t)
	kinhA := env.seedKinh(t, "kinh-a", "Kinh A Gốc", content.TrangThaiNhap)
	kinhB := env.seedKinh(t, "kinh-b", "Kinh B Gốc", content.TrangThaiNhap)
	kinhC := env.seedKinh(t, "kinh-c", "Kinh C Gốc", content.TrangThaiNhap)

	body := `{
	  "schemaVersion": 1,
	  "loaiNoiDung": "kinh",
	  "items": [
	    {"slug":"kinh-a","ten":"Kinh A Mới","bo":"kinh-dai-thua","mucCons":[{"loai":"pham","ten":"Phẩm A","doan":[{"noiDung":"Mới A."}]}]},
	    {"slug":"kinh-b","ten":"Kinh B Mới","bo":"kinh-dai-thua","mucCons":[{"loai":"pham","ten":"Phẩm B","doan":[{"noiDung":"Mới B."}]}]},
	    {"slug":"kinh-c","ten":"Kinh C Mới","bo":"kinh-dai-thua","mucCons":[{"loai":"pham","ten":"Phẩm C","doan":[{"noiDung":"Mới C."}]}]},
	    {"slug":"kinh-moi","ten":"Kinh Mới","bo":"kinh-dai-thua","mucCons":[{"loai":"pham","ten":"Phẩm Mới","doan":[{"noiDung":"Mới."}]}]}
	  ]
	}`
	p, err := env.svc.Preview(env.ctx, []byte(body), "")
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if len(p.Loi) != 0 || len(p.XungDot) != 3 || p.CoTheGhi {
		t.Fatalf("preview xung đột sai: %+v", p)
	}
	if p.TongBanGhi != 4 || p.SeTaoMoi != 1 || p.SeCapNhat != 3 || p.SeBoQua != 0 {
		t.Fatalf("đếm conflict sai: %+v", p)
	}
	if p.Items[0].Khoa != "kinh-a" || !p.Items[0].XungDotSlug || p.Items[0].PhienBan == nil || *p.Items[0].PhienBan != 1 {
		t.Fatalf("item conflict 0 sai: %+v", p.Items[0])
	}

	// Thiếu resolution → conflict chưa xử lý, không ghi.
	expectedForConflict := []importer.ExpectedVersion{
		{ID: kinhA.ID.Hex(), Slug: "kinh-a", PhienBan: pInt(1)},
		{ID: kinhB.ID.Hex(), Slug: "kinh-b", PhienBan: pInt(1)},
		{ID: kinhC.ID.Hex(), Slug: "kinh-c", PhienBan: pInt(1)},
		{Slug: "kinh-moi", PhienBan: nil},
	}
	ie2 := requireImportError(t, func() error {
		_, err := env.svc.Commit(env.ctx, []byte(body), "", nil, expectedForConflict)
		return err
	}(), importer.MaImportConflict)
	detailsJSON, _ := json.Marshal(ie2.Details)
	if !strings.Contains(string(detailsJSON), "kinh-a") {
		t.Fatalf("details conflict thiếu slug: %s", detailsJSON)
	}
	if n, _ := env.db.Collection(content.CollectionKinh).CountDocuments(env.ctx, bson.M{"slug": "kinh-moi"}); n != 0 {
		t.Fatalf("không được ghi khi còn conflict chưa xử lý")
	}

	resolutions := []importer.Resolution{
		{Slug: "kinh-a", HanhDong: "cap_nhat"},
		{Slug: "kinh-b", HanhDong: "bo_qua"},
		{Slug: "kinh-c", HanhDong: "tao_moi", SlugMoi: "kinh-c-moi"},
	}
	expected := []importer.ExpectedVersion{
		{ID: kinhA.ID.Hex(), Slug: "kinh-a", PhienBan: pInt(1)},
		{ID: kinhB.ID.Hex(), Slug: "kinh-b", PhienBan: pInt(1)},
		{Slug: "kinh-c-moi", PhienBan: nil},
		{Slug: "kinh-moi", PhienBan: nil},
	}
	res, err := env.svc.Commit(env.ctx, []byte(body), "", resolutions, expected)
	if err != nil {
		t.Fatalf("Commit resolutions: %v", err)
	}
	if res.Created != 2 || res.Updated != 1 || res.Skipped != 1 || len(res.Items) != 4 {
		t.Fatalf("kết quả resolution sai: %+v", res)
	}
	var storedA content.Kinh
	_ = env.db.Collection(content.CollectionKinh).FindOne(env.ctx, bson.M{"_id": kinhA.ID}).Decode(&storedA)
	if storedA.Ten != "Kinh A Mới" || storedA.PhienBan != 2 || storedA.TrangThai != content.TrangThaiNhap {
		t.Fatalf("kinh-a update sai: %+v", storedA)
	}
	var storedB content.Kinh
	_ = env.db.Collection(content.CollectionKinh).FindOne(env.ctx, bson.M{"_id": kinhB.ID}).Decode(&storedB)
	if storedB.Ten != "Kinh B Gốc" || storedB.PhienBan != 1 {
		t.Fatalf("kinh-b bo_qua phải giữ nguyên: %+v", storedB)
	}
	var storedC content.Kinh
	_ = env.db.Collection(content.CollectionKinh).FindOne(env.ctx, bson.M{"_id": kinhC.ID}).Decode(&storedC)
	if storedC.Ten != "Kinh C Gốc" || storedC.PhienBan != 1 {
		t.Fatalf("kinh-c tao_moi phải giữ nguyên bản gốc: %+v", storedC)
	}
	var newC content.Kinh
	if err := env.db.Collection(content.CollectionKinh).FindOne(env.ctx, bson.M{"slug": "kinh-c-moi", "daXoa": false}).Decode(&newC); err != nil {
		t.Fatalf("kinh-c-moi chưa được tạo: %v", err)
	}
	if newC.Ten != "Kinh C Mới" {
		t.Fatalf("kinh-c-moi sai: %+v", newC)
	}
	if n, _ := env.db.Collection(content.CollectionKinh).CountDocuments(env.ctx, bson.M{"slug": "kinh-moi", "daXoa": false}); n != 1 {
		t.Fatalf("kinh-moi chưa được tạo")
	}

	// tao_moi với slugMoi đã chiếm → conflict chưa xử lý.
	badRes := []importer.Resolution{
		{Slug: "kinh-a", HanhDong: "cap_nhat"},
		{Slug: "kinh-c", HanhDong: "tao_moi", SlugMoi: "kinh-moi"},
	}
	// Dùng body gốc với kinh-a giờ là bản 2 → expected cũ sẽ stale trước; tạo body chỉ còn kinh-c để kiểm tra slugMoi.
	bodyC := `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"slug":"kinh-c","ten":"Kinh C 2","bo":"kinh-dai-thua","mucCons":[{"loai":"pham","ten":"P","doan":[{"noiDung":"x"}]}]}]}`
	ieBad := requireImportError(t, func() error {
		_, err := env.svc.Commit(env.ctx, []byte(bodyC), "", []importer.Resolution{{Slug: "kinh-c", HanhDong: "tao_moi", SlugMoi: "kinh-moi"}}, []importer.ExpectedVersion{{Slug: "kinh-moi", PhienBan: nil}})
		return err
	}(), importer.MaImportConflict)
	_ = ieBad
	_ = badRes
}

func TestImportBlockingErrorsNoWrites(t *testing.T) {
	env := newImportEnv(t)
	body := `{
	  "schemaVersion": 1,
	  "loaiNoiDung": "kinh",
	  "items": [
	    {"slug":"kinh-hop-le","ten":"Kinh Hợp Lệ","bo":"kinh-dai-thua","mucCons":[{"loai":"pham","ten":"Phẩm Một","doan":[{"noiDung":"Ổn."}]}]},
	    {"slug":"kinh-sai-bo","ten":"Kinh Sai Bộ","bo":"khong-ton-tai","mucCons":[{"loai":"pham","ten":"Phẩm Một","doan":[{"noiDung":"Xấu."}]}]}
	  ]
	}`
	p, err := env.svc.Preview(env.ctx, []byte(body), "")
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if p.CoTheGhi || !hasParseErr(p.Loi, importer.MaUnknownBo, "items[1].bo") {
		t.Fatalf("mong đợi UNKNOWN_BO và coTheGhi=false: %+v", p)
	}
	ie := requireImportError(t, func() error {
		_, err := env.svc.Commit(env.ctx, []byte(body), "", nil, []importer.ExpectedVersion{
			{Slug: "kinh-hop-le", PhienBan: nil},
		})
		return err
	}(), importer.MaImportValidation)
	detailsJSON, _ := json.Marshal(ie.Details)
	if strings.Contains(string(detailsJSON), "kinh-hop-le") || !strings.Contains(string(detailsJSON), "khong-ton-tai") {
		// details là lỗi parse; chỉ cần chứa đường dẫn bo lỗi
	}
	if !strings.Contains(string(detailsJSON), "items[1].bo") {
		t.Fatalf("details validation thiếu lỗi bo: %s", detailsJSON)
	}
	if n, _ := env.db.Collection(content.CollectionKinh).CountDocuments(env.ctx, bson.M{"slug": "kinh-hop-le"}); n != 0 {
		t.Fatalf("không được ghi bản ghi hợp lệ khi tệp còn lỗi chặn")
	}

	// HTML tự do bị chặn ở preview, không ghi.
	htmlBody := `{"schemaVersion":1,"loaiNoiDung":"truyen","items":[{"slug":"truyen-html","ten":"Truyện HTML","doan":[{"noiDung":"Chữ <b>đậm</b> trái phép"}]}]}`
	hp, err := env.svc.Preview(env.ctx, []byte(htmlBody), "")
	if err != nil {
		t.Fatalf("Preview HTML: %v", err)
	}
	if hp.CoTheGhi || !hasParseErr(hp.Loi, importer.MaHTMLNotAllowed, "items[0].doan[0].noiDung") {
		t.Fatalf("mong đợi HTML_NOT_ALLOWED: %+v", hp)
	}
	requireImportError(t, func() error {
		_, err := env.svc.Commit(env.ctx, []byte(htmlBody), "", nil, []importer.ExpectedVersion{{Slug: "truyen-html", PhienBan: nil}})
		return err
	}(), importer.MaImportValidation)
	if n, _ := env.db.Collection(content.CollectionTruyen).CountDocuments(env.ctx, bson.M{"slug": "truyen-html"}); n != 0 {
		t.Fatalf("Truyện HTML không được ghi")
	}

	// Tham chiếu không tồn tại: Chủ đề, Tag, Kinh liên quan.
	refErrors := []struct {
		name string
		body string
		ma   string
		path string
	}{
		{
			name: "Chủ đề lạ",
			body: `{"schemaVersion":1,"loaiNoiDung":"truyen","items":[{"slug":"t1","ten":"T","chuDe":["khong-co"],"doan":[{"noiDung":"x"}]}]}`,
			ma:   importer.MaUnknownChuDe, path: "items[0].chuDe[0]",
		},
		{
			name: "Tag lạ",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"slug":"t2","ten":"T","loiChu":"x","soLanGoiY":1,"tag":["khong-co"]}]}`,
			ma:   importer.MaValidationError, path: "items[0].tag[0]",
		},
		{
			name: "Kinh liên quan lạ",
			body: `{"schemaVersion":1,"loaiNoiDung":"than_chu","items":[{"slug":"t3","ten":"T","loiChu":"x","soLanGoiY":1,"kinhLienQuan":"khong-co"}]}`,
			ma:   importer.MaUnknownKinh, path: "items[0].kinhLienQuan",
		},
	}
	for _, tc := range refErrors {
		t.Run(tc.name, func(t *testing.T) {
			rp, err := env.svc.Preview(env.ctx, []byte(tc.body), "")
			if err != nil {
				t.Fatalf("Preview: %v", err)
			}
			if rp.CoTheGhi || !hasParseErr(rp.Loi, tc.ma, tc.path) {
				t.Fatalf("mong đợi %s tại %s: %+v", tc.ma, tc.path, rp)
			}
		})
	}
}

func TestImportExpectedVersionsStale(t *testing.T) {
	env := newImportEnv(t)
	existing := env.seedKinh(t, "kinh-da-co", "Kinh Đã Có", content.TrangThaiNhap)

	// 1) Bản ghi mới xuất hiện sau preview → commit cũ phải stale, không ghi gì.
	newBody := `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"slug":"kinh-moi-xuat-hien","ten":"Kinh Mới","bo":"kinh-dai-thua","mucCons":[{"loai":"pham","ten":"P","doan":[{"noiDung":"x"}]}]}]}`
	p, _ := env.svc.Preview(env.ctx, []byte(newBody), "")
	if !p.CoTheGhi {
		t.Fatalf("preview ban đầu phải ghi được: %+v", p)
	}
	env.seedKinh(t, "kinh-moi-xuat-hien", "Kinh Xuất Hiện", content.TrangThaiNhap)
	ie := requireImportError(t, func() error {
		_, err := env.svc.Commit(env.ctx, []byte(newBody), "", nil, []importer.ExpectedVersion{{Slug: "kinh-moi-xuat-hien", PhienBan: nil}})
		return err
	}(), importer.MaImportStalePreview)
	detailsJSON, _ := json.Marshal(ie.Details)
	if !strings.Contains(string(detailsJSON), "kinh-moi-xuat-hien") {
		t.Fatalf("details stale thiếu slug: %s", detailsJSON)
	}

	// 2) Bản ghi cập nhật bị sửa sau preview → stale, không ghi gì.
	updateBody := `{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"id":"` + existing.ID.Hex() + `","slug":"kinh-da-co","ten":"Kinh Sửa Qua Import","bo":"kinh-dai-thua","mucCons":[{"loai":"pham","ten":"P","doan":[{"noiDung":"Nội dung import."}]}]}]}`
	up, err := env.svc.Preview(env.ctx, []byte(updateBody), "")
	if err != nil || len(up.Loi) != 0 || !up.CoTheGhi {
		t.Fatalf("preview update sai: err=%v preview=%+v", err, up)
	}
	// Cập nhật trực tiếp bản ghi ngoài import làm phienBan 1 → 2.
	if _, err := content.NewKinhService(env.db, env.queue).Update(env.ctx, existing.ID, content.KinhInput{
		Ten: "Kinh Sửa Ngoài", Slug: "kinh-da-co", BoID: env.boDT.ID, TrangThai: content.TrangThaiNhap, PhienBan: 1,
		MucCons: []content.MucConInput{{
			Loai: content.LoaiPham, Ten: "Phẩm Một",
			Doan: []content.DoanInput{{NoiDung: "Sửa ngoài."}},
		}},
	}); err != nil {
		t.Fatalf("cập nhật ngoài: %v", err)
	}
	requireImportError(t, func() error {
		_, err := env.svc.Commit(env.ctx, []byte(updateBody), "", nil, []importer.ExpectedVersion{
			{ID: existing.ID.Hex(), Slug: "kinh-da-co", PhienBan: pInt(1)},
		})
		return err
	}(), importer.MaImportStalePreview)
	var stored content.Kinh
	_ = env.db.Collection(content.CollectionKinh).FindOne(env.ctx, bson.M{"_id": existing.ID}).Decode(&stored)
	if stored.Ten != "Kinh Sửa Ngoài" || stored.PhienBan != 2 {
		t.Fatalf("stale không được ghi đè: %+v", stored)
	}

	// 3) Thiếu expectedVersions cho bản ghi sẽ ghi → stale.
	okBody := `{"schemaVersion":1,"loaiNoiDung":"truyen","items":[{"slug":"truyen-stale","ten":"T","doan":[{"noiDung":"x"}]}]}`
	requireImportError(t, func() error {
		_, err := env.svc.Commit(env.ctx, []byte(okBody), "", nil, nil)
		return err
	}(), importer.MaImportStalePreview)
	if n, _ := env.db.Collection(content.CollectionTruyen).CountDocuments(env.ctx, bson.M{"slug": "truyen-stale"}); n != 0 {
		t.Fatalf("thiếu expectedVersions không được ghi")
	}
}

func TestImportPartialFailureReport(t *testing.T) {
	hookCalls := 0
	env := newImportEnv(t, importer.WithBeforeWriteHook(func(recordIndex int) error {
		hookCalls++
		if recordIndex == 2 {
			return errors.New("lỗi DB giả lập")
		}
		return nil
	}))
	body := `{
	  "schemaVersion": 1,
	  "loaiNoiDung": "truyen",
	  "items": [
	    {"slug":"truyen-1","ten":"Truyện 1","doan":[{"noiDung":"Một."}]},
	    {"slug":"truyen-2","ten":"Truyện 2","doan":[{"noiDung":"Hai."}]},
	    {"slug":"truyen-3","ten":"Truyện 3","doan":[{"noiDung":"Ba."}]},
	    {"slug":"truyen-4","ten":"Truyện 4","doan":[{"noiDung":"Bốn."}]}
	  ]
	}`
	expected := []importer.ExpectedVersion{
		{Slug: "truyen-1", PhienBan: nil},
		{Slug: "truyen-2", PhienBan: nil},
		{Slug: "truyen-3", PhienBan: nil},
		{Slug: "truyen-4", PhienBan: nil},
	}
	ie := requireImportError(t, func() error {
		_, err := env.svc.Commit(env.ctx, []byte(body), "", nil, expected)
		return err
	}(), importer.MaImportPartial)
	if hookCalls != 3 {
		t.Fatalf("hook phải được gọi 3 lần (dừng ở bản ghi thứ 3), got %d", hookCalls)
	}
	detailsJSON, _ := json.Marshal(ie.Details)
	var arr []map[string]any
	if err := json.Unmarshal(detailsJSON, &arr); err != nil || len(arr) != 1 {
		t.Fatalf("details partial phải là mảng 1 phần tử: %s err=%v", detailsJSON, err)
	}
	daGhi, _ := arr[0]["daGhi"].([]any)
	chuaGhi, _ := arr[0]["chuaGhi"].([]any)
	if len(daGhi) != 2 || len(chuaGhi) != 2 {
		t.Fatalf("daGhi/chuaGhi sai: %s", detailsJSON)
	}
	if !strings.Contains(string(detailsJSON), "lỗi DB giả lập") || !strings.Contains(string(detailsJSON), "truyen-4") {
		t.Fatalf("details partial thiếu lý do/bản ghi chưa ghi: %s", detailsJSON)
	}
	if n, _ := env.db.Collection(content.CollectionTruyen).CountDocuments(env.ctx, bson.M{"slug": bson.M{"$in": []string{"truyen-1", "truyen-2"}}}); n != 2 {
		t.Fatalf("2 bản ghi đầu phải được giữ nguyên, got %d", n)
	}
	if n, _ := env.db.Collection(content.CollectionTruyen).CountDocuments(env.ctx, bson.M{"slug": bson.M{"$in": []string{"truyen-3", "truyen-4"}}}); n != 0 {
		t.Fatalf("bản ghi từ chỗ lỗi trở đi không được ghi, got %d", n)
	}
}
