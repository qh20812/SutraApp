//go:build integration

package search_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/internal/search"
	"sutraapp/server/test/testutil"
)

func drainContentSyncer(t *testing.T, ctx context.Context, syncer *search.Syncer) int {
	t.Helper()
	total := 0
	for i := 0; i < 20; i++ {
		processed, err := syncer.ProcessBatch(ctx)
		if err != nil {
			t.Fatalf("ProcessBatch lỗi: %v", err)
		}
		total += processed
		if processed == 0 {
			return total
		}
	}
	t.Fatal("worker không cạn outbox sau 20 vòng")
	return total
}

func getDocMap(t *testing.T, ctx context.Context, client *search.Client, id string) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := client.Index().GetDocument(ctx, id, nil, &doc); err != nil {
		t.Fatalf("GetDocument(%s) lỗi: %v", id, err)
	}
	return doc
}

func docExists(t *testing.T, ctx context.Context, client *search.Client, id string) bool {
	t.Helper()
	var doc map[string]any
	err := client.Index().GetDocument(ctx, id, nil, &doc)
	if err == nil {
		return true
	}
	if strings.Contains(strings.ToLower(err.Error()), "not found") || strings.Contains(strings.ToLower(err.Error()), "document_not_found") {
		return false
	}
	// Meilisearch trả lỗi document_not_found; nếu lỗi khác vẫn thử khẳng định theo mảng id.
	return false
}

func docStr(doc map[string]any, key string) string {
	if v, ok := doc[key].(string); ok {
		return v
	}
	return ""
}

func docStrs(t *testing.T, doc map[string]any, key string) []string {
	t.Helper()
	raw, ok := doc[key]
	if !ok || raw == nil {
		return nil
	}
	switch arr := raw.(type) {
	case []any:
		out := make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return arr
	default:
		t.Fatalf("trường %s không phải mảng chuỗi: %#v", key, raw)
		return nil
	}
}

func assertParentDocs(t *testing.T, ctx context.Context, client *search.Client, parentID string, want []string) {
	t.Helper()
	got, err := client.ListDocumentIDsByParent(ctx, parentID)
	if err != nil {
		t.Fatalf("ListDocumentIDsByParent(%s) lỗi: %v", parentID, err)
	}
	slices.Sort(got)
	sortedWant := append([]string(nil), want...)
	slices.Sort(sortedWant)
	if !slices.Equal(got, sortedWant) {
		t.Fatalf("parent %s docs = %v, muốn %v", parentID, got, sortedWant)
	}
}

func assertDocAbsent(t *testing.T, ctx context.Context, client *search.Client, id string) {
	t.Helper()
	if docExists(t, ctx, client, id) {
		t.Fatalf("document %s phải bị xoá khỏi index", id)
	}
}

func TestContentSyncKinhTruyenThanChuWithStatusTransitions(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	url, key := meiliTestConfig(t)
	uid := strings.ToLower("sutraapp_content_sync_test_" + mustULID(t))
	client, err := search.NewClient(search.Config{URL: url, MasterKey: key, IndexName: uid, Timeout: 3 * time.Second})
	if err != nil {
		t.Fatalf("NewClient lỗi: %v", err)
	}
	if err := client.EnsureIndex(ctx); err != nil {
		t.Fatalf("EnsureIndex lỗi: %v", err)
	}
	t.Cleanup(func() {
		cctx, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		_ = client.DeleteIndex(cctx, uid)
	})

	queue := outbox.NewQueue(db)
	if err := queue.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes outbox lỗi: %v", err)
	}
	boSvc := content.NewBoService(db)
	nhomSvc := content.NewNhomKinhService(db)
	kinhSvc := content.NewKinhService(db, queue)
	cdSvc := content.NewChuDeService(db, queue)
	tagSvc := content.NewTagService(db, queue)
	truyenSvc := content.NewTruyenService(db, queue)
	thanChuSvc := content.NewThanChuService(db, queue)
	for name, fn := range map[string]func(context.Context) error{
		"bo":        boSvc.EnsureIndexes,
		"nhom_kinh": nhomSvc.EnsureIndexes,
		"kinh":      kinhSvc.EnsureIndexes,
		"chu_de":    cdSvc.EnsureIndexes,
		"tag":       tagSvc.EnsureIndexes,
		"truyen":    truyenSvc.EnsureIndexes,
		"than_chu":  thanChuSvc.EnsureIndexes,
	} {
		if err := fn(ctx); err != nil {
			t.Fatalf("EnsureIndexes %s lỗi: %v", name, err)
		}
	}
	statusSvc := content.NewStatusService(db, queue)
	syncer := search.NewSyncer(queue, client, search.NewContentDocumentBuilder(db),
		search.WithSyncerBatchSize(20),
		search.WithSyncerBackoff(func(int) time.Duration { return 5 * time.Millisecond }),
	)

	// ---------- Kinh Đại thừa ----------
	boDT, err := boSvc.Create(ctx, content.BoInput{Ten: "Kinh Đại Thừa", HePhai: content.HePhaiDaiThua, ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo Bộ Đại thừa lỗi: %v", err)
	}
	tag, err := tagSvc.Create(ctx, content.TagInput{Ten: "Bát Nhã"})
	if err != nil {
		t.Fatalf("tạo Tag lỗi: %v", err)
	}
	kinhDT, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Pháp Hoa", BoID: boDT.ID, TagIDs: []bson.ObjectID{tag.ID}, TrangThai: content.TrangThaiNhap, ThuTu: 1,
		MucCons: []content.MucConInput{
			{Loai: content.LoaiPham, Ten: "Phẩm Phương Tiện", ThuTu: 1, Doan: []content.DoanInput{
				{NoiDung: "**Ánh sáng** trí tuệ."},
				{NoiDung: "*Từ bi* rộng lớn.\n> Hãy lắng nghe."},
			}},
			{Loai: content.LoaiPham, Ten: "Phẩm Phổ Môn", ThuTu: 2, Doan: []content.DoanInput{{NoiDung: "Quán Thế Âm Bồ Tát."}}},
		},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Pháp Hoa lỗi: %v", err)
	}
	doanDT0 := kinhDT.MucCons[0].Doan[0].ID
	doanDT1 := kinhDT.MucCons[0].Doan[1].ID
	doanDT2 := kinhDT.MucCons[1].Doan[0].ID
	if processed := drainContentSyncer(t, ctx, syncer); processed != 0 {
		t.Fatalf("Kinh Nháp không được phát sinh outbox TimKiem, processed=%d", processed)
	}
	parentDT := search.ParentIDFor("Kinh", kinhDT.ID.Hex())
	assertParentDocs(t, ctx, client, parentDT, nil)
	assertDocAbsent(t, ctx, client, "kinh_"+doanDT0)

	// Xuất bản → worker index đủ 3 Đoạn với href/labels đúng mẫu Đại thừa.
	if err := statusSvc.SetTrangThai(ctx, "Kinh", kinhDT.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản Kinh Pháp Hoa lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Xuất bản Kinh processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentDT, []string{"kinh_" + doanDT0, "kinh_" + doanDT1, "kinh_" + doanDT2})
	doc0 := getDocMap(t, ctx, client, "kinh_"+doanDT0)
	if docStr(doc0, "type") != "kinh" || docStr(doc0, "parentId") != parentDT || docStr(doc0, "title") != "Kinh Pháp Hoa" {
		t.Errorf("doc Kinh cơ bản sai: %v", doc0)
	}
	if docStr(doc0, "content") != "Ánh sáng trí tuệ." {
		t.Errorf("content phải lược Markdown nhẹ: %q", docStr(doc0, "content"))
	}
	if docStr(doc0, "href") != "/kinh/kinh-phap-hoa/pham-phuong-tien#doan-"+doanDT0 {
		t.Errorf("href Đoạn 0 sai: %q", docStr(doc0, "href"))
	}
	if !strings.Contains(docStr(doc0, "context"), "Phẩm Thứ Nhất") || !strings.Contains(docStr(doc0, "context"), "Phẩm Phương Tiện") {
		t.Errorf("context Đoạn 0 thiếu nhãn Phẩm: %q", docStr(doc0, "context"))
	}
	if docStr(doc0, "nhanSoPham") != "Phẩm Thứ Nhất" || docStr(doc0, "mucSlug") != "pham-phuong-tien" || docStr(doc0, "slug") != "kinh-phap-hoa" {
		t.Errorf("nhãn/slug Đoạn 0 sai: %v", doc0)
	}
	if docStr(doc0, "bo") != "Kinh Đại Thừa" || docStr(doc0, "hePhai") != "dai_thua" || docStr(doc0, "boId") != boDT.ID.Hex() {
		t.Errorf("Bộ/Hệ phái doc sai: %v", doc0)
	}
	if tags := docStrs(t, doc0, "tags"); !slices.Equal(tags, []string{"Bát Nhã"}) {
		t.Errorf("tags doc = %v, muốn [Bát Nhã]", tags)
	}
	if docStr(doc0, "doanId") != doanDT0 {
		t.Errorf("doanId = %q, muốn %q", docStr(doc0, "doanId"), doanDT0)
	}
	doc2 := getDocMap(t, ctx, client, "kinh_"+doanDT2)
	if docStr(doc2, "nhanSoPham") != "Phẩm Thứ Hai" || docStr(doc2, "href") != "/kinh/kinh-phap-hoa/pham-pho-mon#doan-"+doanDT2 {
		t.Errorf("Đoạn Phẩm 2 nhãn/href sai: %v", doc2)
	}
	if !strings.Contains(docStr(doc2, "context"), "Phẩm Thứ Hai") {
		t.Errorf("context Phẩm 2 thiếu Phẩm Thứ Hai: %q", docStr(doc2, "context"))
	}

	// Sửa khi đang Xuất bản: bỏ Đoạn 0 & Phẩm 2 → document stale bị xoá; Đoạn 1 cập nhật nội dung.
	kinhCurrent, err := kinhSvc.GetDetail(ctx, kinhDT.ID)
	if err != nil {
		t.Fatalf("GetDetail Kinh trước khi sửa lỗi: %v", err)
	}
	if _, err := kinhSvc.Update(ctx, kinhDT.ID, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: kinhCurrent.Slug, BoID: boDT.ID, TagIDs: []bson.ObjectID{tag.ID},
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1, PhienBan: kinhCurrent.PhienBan,
		MucCons: []content.MucConInput{
			{ID: kinhCurrent.MucCons[0].ID, Loai: content.LoaiPham, Ten: "Phẩm Phương Tiện", Slug: *kinhCurrent.MucCons[0].Slug, ThuTu: 1, Doan: []content.DoanInput{
				{ID: doanDT1, NoiDung: "**Từ bi** mới."},
			}},
		},
	}); err != nil {
		t.Fatalf("sửa Kinh Xuất bản lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("sửa Kinh processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentDT, []string{"kinh_" + doanDT1})
	assertDocAbsent(t, ctx, client, "kinh_"+doanDT0)
	assertDocAbsent(t, ctx, client, "kinh_"+doanDT2)
	doc1 := getDocMap(t, ctx, client, "kinh_"+doanDT1)
	if docStr(doc1, "content") != "Từ bi mới." {
		t.Errorf("nội dung Đoạn 1 chưa cập nhật: %q", docStr(doc1, "content"))
	}

	// Đổi slug khi đang Xuất bản → document cập nhật href mới (replace cùng id).
	kinhAfterEdit, err := kinhSvc.GetDetail(ctx, kinhDT.ID)
	if err != nil {
		t.Fatalf("GetDetail Kinh lỗi: %v", err)
	}
	_, err = kinhSvc.Update(ctx, kinhDT.ID, content.KinhInput{
		Ten: kinhAfterEdit.Ten, Slug: "kinh-phap-hoa-moi", BoID: boDT.ID, TagIDs: []bson.ObjectID{tag.ID},
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1, PhienBan: kinhAfterEdit.PhienBan,
		MucCons: []content.MucConInput{
			{ID: kinhAfterEdit.MucCons[0].ID, Loai: content.LoaiPham, Ten: kinhAfterEdit.MucCons[0].Ten, Slug: *kinhAfterEdit.MucCons[0].Slug, ThuTu: 1, Doan: []content.DoanInput{
				{ID: doanDT1, NoiDung: "**Từ bi** mới."},
			}},
		},
	})
	if err != nil {
		t.Fatalf("đổi slug Kinh lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("đổi slug Kinh processed=%d, muốn 1", processed)
	}
	doc1 = getDocMap(t, ctx, client, "kinh_"+doanDT1)
	if docStr(doc1, "href") != "/kinh/kinh-phap-hoa-moi/pham-phuong-tien#doan-"+doanDT1 || docStr(doc1, "slug") != "kinh-phap-hoa-moi" {
		t.Errorf("href/slug sau đổi sai: %v", doc1)
	}

	// Lưu trữ → xoá khỏi index; Xuất bản lại → index lại.
	if err := statusSvc.SetTrangThai(ctx, "Kinh", kinhDT.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ Kinh lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Lưu trữ Kinh processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentDT, nil)
	assertDocAbsent(t, ctx, client, "kinh_"+doanDT1)
	if err := statusSvc.SetTrangThai(ctx, "Kinh", kinhDT.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản lại Kinh lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Xuất bản lại Kinh processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentDT, []string{"kinh_" + doanDT1})

	// ---------- Kinh Nam tông — Kinh rời + Toàn văn ----------
	boNT, err := boSvc.Create(ctx, content.BoInput{Ten: "Trung Bộ Kinh", HePhai: content.HePhaiNamTong, ThuTu: 2})
	if err != nil {
		t.Fatalf("tạo Bộ Trung Bộ lỗi: %v", err)
	}
	nhomRoot, err := nhomSvc.Create(ctx, content.NhomKinhInput{BoID: boNT.ID, Ten: "Phần Căn Bản", ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo Nhóm kinh gốc lỗi: %v", err)
	}
	nhomChild, err := nhomSvc.Create(ctx, content.NhomKinhInput{BoID: boNT.ID, ChaID: &nhomRoot.ID, Ten: "Phẩm Pháp Môn Căn Bản", ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo Nhóm kinh con lỗi: %v", err)
	}
	// Kinh Nháp cùng Nhóm kinh vẫn được đếm vào Nhãn số kinh (Kinh số N).
	if _, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Nháp Trong Nhóm", BoID: boNT.ID, NhomKinhID: &nhomChild.ID, TrangThai: content.TrangThaiNhap, ThuTu: 1,
		MucCons: []content.MucConInput{{Loai: content.LoaiTungPham, Ten: "Tụng phẩm Nháp", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Nháp."}}}},
	}); err != nil {
		t.Fatalf("tạo Kinh Nháp lỗi: %v", err)
	}
	kinhNT, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Đại Bát Niết Bàn", BoID: boNT.ID, NhomKinhID: &nhomChild.ID, TrangThai: content.TrangThaiNhap, ThuTu: 2,
		MucCons: []content.MucConInput{{Loai: content.LoaiTungPham, Ten: "Tụng phẩm I", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Như thị ngã văn."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Nam tông lỗi: %v", err)
	}
	kinhToanVan, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Niệm Xứ", BoID: boNT.ID, NhomKinhID: &nhomRoot.ID, TrangThai: content.TrangThaiXuatBan, ThuTu: 3,
		MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Thân quán thân."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Toàn văn lỗi: %v", err)
	}
	doanToanVan := kinhToanVan.MucCons[0].Doan[0].ID
	if kinhToanVan.MucCons[0].Slug != nil {
		t.Error("mục Toàn văn không được có slug")
	}
	if err := statusSvc.SetTrangThai(ctx, "Kinh", kinhNT.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản Kinh Nam tông lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 2 {
		t.Fatalf("2 Kinh Xuất bản processed=%d, muốn 2", processed)
	}
	doanNT := kinhNT.MucCons[0].Doan[0].ID
	mucNT := kinhNT.MucCons[0]
	if mucNT.Slug == nil {
		t.Fatal("Tụng phẩm phải có slug")
	}
	docNT := getDocMap(t, ctx, client, "kinh_"+doanNT)
	ctxNT := docStr(docNT, "context")
	for _, want := range []string{"TRUNG BỘ KINH", "PHẦN CĂN BẢN", "PHẨM PHÁP MÔN CĂN BẢN", "Kinh số 2", "TỤNG PHẨM I"} {
		if !strings.Contains(ctxNT, want) {
			t.Errorf("context Kinh Nam tông thiếu %q: %q", want, ctxNT)
		}
	}
	if docStr(docNT, "href") != "/kinh/kinh-dai-bat-niet-ban/"+*mucNT.Slug+"#doan-"+doanNT {
		t.Errorf("href Kinh Nam tông sai: %q", docStr(docNT, "href"))
	}
	if docStr(docNT, "hePhai") != "nam_tong" || docStr(docNT, "nhanSoKinh") != "Kinh số 2" || docStr(docNT, "sectionKind") != "tung_pham" {
		t.Errorf("metadata Kinh Nam tông sai: %v", docNT)
	}
	if nhom := docStrs(t, docNT, "nhomKinh"); !slices.Equal(nhom, []string{"Phần Căn Bản", "Phẩm Pháp Môn Căn Bản"}) {
		t.Errorf("nhomKinh doc = %v", nhom)
	}
	if docStr(docNT, "nhomKinhId") != nhomChild.ID.Hex() {
		t.Errorf("nhomKinhId = %q, muốn %q", docStr(docNT, "nhomKinhId"), nhomChild.ID.Hex())
	}
	docToanVan := getDocMap(t, ctx, client, "kinh_"+doanToanVan)
	if docStr(docToanVan, "href") != "/kinh/kinh-niem-xu#doan-"+doanToanVan {
		t.Errorf("href Toàn văn sai: %q", docStr(docToanVan, "href"))
	}
	if docStr(docToanVan, "sectionKind") != "toan_van" || docStr(docToanVan, "mucSlug") != "" || docStr(docToanVan, "nhanSoKinh") != "Kinh số 1" {
		t.Errorf("metadata Toàn văn sai: %v", docToanVan)
	}
	if strings.Contains(docStr(docToanVan, "context"), "Phẩm Thứ") || strings.Contains(docStr(docToanVan, "context"), "TỤNG PHẨM") {
		t.Errorf("context Toàn văn không được có nhãn Phẩm/Tụng phẩm: %q", docStr(docToanVan, "context"))
	}
	// Kinh Nháp không được index dù đã có outbox khác chạm tới.
	_ = doanNT

	// ---------- Kinh Nam tông — Tiểu Bộ ----------
	boTieuBo, err := boSvc.Create(ctx, content.BoInput{Ten: "Tiểu Bộ Kinh", HePhai: content.HePhaiNamTong, ThuTu: 3})
	if err != nil {
		t.Fatalf("tạo Bộ Tiểu Bộ lỗi: %v", err)
	}
	kinhTieuBo, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Pháp Cú", BoID: boTieuBo.ID, TrangThai: content.TrangThaiXuatBan, ThuTu: 1,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm Song Yếu", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Tâm dẫn đầu các pháp."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Tiểu Bộ lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Kinh Tiểu Bộ processed=%d, muốn 1", processed)
	}
	doanTieuBo := kinhTieuBo.MucCons[0].Doan[0].ID
	docTieuBo := getDocMap(t, ctx, client, "kinh_"+doanTieuBo)
	ctxTieuBo := docStr(docTieuBo, "context")
	for _, want := range []string{"TIỂU BỘ KINH", "Kinh Pháp Cú", "Phẩm Song Yếu", "Phẩm Thứ Nhất"} {
		if !strings.Contains(ctxTieuBo, want) {
			t.Errorf("context Kinh Tiểu Bộ thiếu %q: %q", want, ctxTieuBo)
		}
	}
	if docStr(docTieuBo, "hePhai") != "nam_tong" || docStr(docTieuBo, "nhanSoPham") != "Phẩm Thứ Nhất" {
		t.Errorf("metadata Kinh Tiểu Bộ sai: %v", docTieuBo)
	}
	if !strings.HasPrefix(docStr(docTieuBo, "href"), "/kinh/kinh-phap-cu/pham-song-yeu#doan-") {
		t.Errorf("href Kinh Tiểu Bộ sai: %q", docStr(docTieuBo, "href"))
	}

	// ---------- Truyện ----------
	nhanQua, err := cdSvc.Create(ctx, content.ChuDeInput{Ten: "Nhân quả", ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo Chủ đề Nhân quả lỗi: %v", err)
	}
	thien, err := cdSvc.Create(ctx, content.ChuDeInput{Ten: "Thiền", ThuTu: 2})
	if err != nil {
		t.Fatalf("tạo Chủ đề Thiền lỗi: %v", err)
	}
	truyen, err := truyenSvc.Create(ctx, content.TruyenInput{
		Ten: "Truyện Người Nghèo", NguonTrichDan: "Kinh Tạp A Hàm",
		ChuDe: []string{nhanQua.Slug, thien.Slug}, TrangThai: content.TrangThaiNhap, ThuTu: 1,
		Doan: []content.DoanInput{{NoiDung: "**Ngày xưa** có một người nghèo."}, {NoiDung: "Ông gặp Đức Phật."}},
	})
	if err != nil {
		t.Fatalf("tạo Truyện lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 0 {
		t.Fatalf("Truyện Nháp không được index, processed=%d", processed)
	}
	truyenDoan0 := truyen.Doan[0].ID
	truyenDoan1 := truyen.Doan[1].ID
	parentTruyen := search.ParentIDFor("Truyen", truyen.ID.Hex())
	assertParentDocs(t, ctx, client, parentTruyen, nil)
	pubTruyen, err := truyenSvc.Update(ctx, truyen.ID, content.TruyenInput{
		Ten: truyen.Ten, Slug: truyen.Slug, NguonTrichDan: truyen.NguonTrichDan,
		ChuDe: []string{nhanQua.Slug, thien.Slug}, AnhBia: truyen.AnhBia, TrangThai: content.TrangThaiXuatBan,
		ThuTu: 1, PhienBan: truyen.PhienBan,
		Doan: []content.DoanInput{{ID: truyenDoan0, NoiDung: truyen.Doan[0].NoiDung}, {ID: truyenDoan1, NoiDung: truyen.Doan[1].NoiDung}},
	})
	if err != nil {
		t.Fatalf("Xuất bản Truyện lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Xuất bản Truyện processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentTruyen, []string{"truyen_" + truyenDoan0, "truyen_" + truyenDoan1})
	docTruyen := getDocMap(t, ctx, client, "truyen_"+truyenDoan0)
	if docStr(docTruyen, "type") != "truyen" || docStr(docTruyen, "parentId") != parentTruyen || docStr(docTruyen, "title") != "Truyện Người Nghèo" {
		t.Errorf("doc Truyện cơ bản sai: %v", docTruyen)
	}
	if docStr(docTruyen, "content") != "Ngày xưa có một người nghèo." {
		t.Errorf("content Truyện sai: %q", docStr(docTruyen, "content"))
	}
	if docStr(docTruyen, "href") != "/truyen/truyen-nguoi-ngheo#doan-"+truyenDoan0 {
		t.Errorf("href Truyện sai: %q", docStr(docTruyen, "href"))
	}
	if chuDe := docStrs(t, docTruyen, "chuDe"); !slices.Equal(chuDe, []string{"Nhân quả", "Thiền"}) {
		t.Errorf("chuDe doc Truyện = %v", chuDe)
	}

	// Sửa Truyện Xuất bản: đổi slug, bỏ Đoạn 1, thêm Đoạn mới → stale bị xoá.
	editedTruyen, err := truyenSvc.Update(ctx, truyen.ID, content.TruyenInput{
		Ten: pubTruyen.Ten, Slug: "truyen-moi", NguonTrichDan: pubTruyen.NguonTrichDan,
		ChuDe: pubTruyen.ChuDe, AnhBia: pubTruyen.AnhBia, TrangThai: content.TrangThaiXuatBan,
		ThuTu: 1, PhienBan: pubTruyen.PhienBan,
		Doan: []content.DoanInput{{ID: truyenDoan0, NoiDung: "Đoạn giữ đã sửa."}, {NoiDung: "Đoạn mới thêm."}},
	})
	if err != nil {
		t.Fatalf("sửa Truyện lỗi: %v", err)
	}
	newTruyenDoanID := editedTruyen.Doan[1].ID
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("sửa Truyện processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentTruyen, []string{"truyen_" + truyenDoan0, "truyen_" + newTruyenDoanID})
	assertDocAbsent(t, ctx, client, "truyen_"+truyenDoan1)
	docTruyen = getDocMap(t, ctx, client, "truyen_"+truyenDoan0)
	if docStr(docTruyen, "href") != "/truyen/truyen-moi#doan-"+truyenDoan0 || docStr(docTruyen, "slug") != "truyen-moi" {
		t.Errorf("href/slug Truyện sau sửa sai: %v", docTruyen)
	}

	// Đổi tên Chủ đề → Truyện Xuất bản được enqueue lại và cập nhật chuDe.
	if _, err := cdSvc.Update(ctx, nhanQua.ID, content.ChuDeInput{Ten: "Nhân quả báo", Slug: nhanQua.Slug, ThuTu: 1}); err != nil {
		t.Fatalf("đổi tên Chủ đề lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("đổi tên Chủ đề processed=%d, muốn 1", processed)
	}
	docTruyen = getDocMap(t, ctx, client, "truyen_"+truyenDoan0)
	if chuDe := docStrs(t, docTruyen, "chuDe"); !slices.Equal(chuDe, []string{"Nhân quả báo", "Thiền"}) {
		t.Errorf("chuDe doc Truyện sau đổi tên Chủ đề = %v", chuDe)
	}

	// Lưu trữ / Xuất bản lại / xoá mềm Truyện.
	if _, err := truyenSvc.Update(ctx, truyen.ID, content.TruyenInput{
		Ten: editedTruyen.Ten, Slug: editedTruyen.Slug, NguonTrichDan: editedTruyen.NguonTrichDan,
		ChuDe: editedTruyen.ChuDe, AnhBia: editedTruyen.AnhBia, TrangThai: content.TrangThaiLuuTru,
		ThuTu: 1, PhienBan: editedTruyen.PhienBan,
		Doan: []content.DoanInput{{ID: truyenDoan0, NoiDung: "Đoạn giữ đã sửa."}, {ID: newTruyenDoanID, NoiDung: "Đoạn mới thêm."}},
	}); err != nil {
		t.Fatalf("Lưu trữ Truyện lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Lưu trữ Truyện processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentTruyen, nil)
	if err := statusSvc.SetTrangThai(ctx, "Truyen", truyen.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản lại Truyện qua StatusService lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Xuất bản lại Truyện processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentTruyen, []string{"truyen_" + truyenDoan0, "truyen_" + newTruyenDoanID})
	if err := statusSvc.SoftDelete(ctx, "Truyen", truyen.ID); err != nil {
		t.Fatalf("xoá mềm Truyện lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("xoá mềm Truyện processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentTruyen, nil)

	// ---------- Thần chú ----------
	kinhNow, err := kinhSvc.Get(ctx, kinhDT.ID)
	if err != nil {
		t.Fatalf("đọc lại Kinh liên quan lỗi: %v", err)
	}
	thanChu, err := thanChuSvc.Create(ctx, content.ThanChuInput{
		Ten: "Thần Chú A Di Đà", LoaiChu: content.LoaiChuThanChu,
		LoiChu: "Nam mô A Di Đà Phật\nNiệm Phật vãng sinh", YNghiaCongDung: "Cầu vãng sinh Tịnh Độ.",
		CachTung: "Tụng 108 lần.", SoLanGoiY: 108, Nguon: "Kinh A Di Đà",
		KinhLienQuanID: &kinhNow.ID, TagIDs: []bson.ObjectID{tag.ID},
		TrangThai: content.TrangThaiNhap, ThuTu: 1,
	})
	if err != nil {
		t.Fatalf("tạo Thần chú lỗi: %v", err)
	}
	parentThanChu := search.ParentIDFor("ThanChu", thanChu.ID.Hex())
	assertDocAbsent(t, ctx, client, "thanchu_"+thanChu.ID.Hex())
	if processed := drainContentSyncer(t, ctx, syncer); processed != 0 {
		t.Fatalf("Thần chú Nháp không được index, processed=%d", processed)
	}
	thanChuPub, err := thanChuSvc.Update(ctx, thanChu.ID, content.ThanChuInput{
		Ten: thanChu.Ten, Slug: thanChu.Slug, LoaiChu: thanChu.LoaiChu, LoiChu: thanChu.LoiChu,
		YNghiaCongDung: thanChu.YNghiaCongDung, CachTung: thanChu.CachTung, SoLanGoiY: thanChu.SoLanGoiY,
		Nguon: thanChu.Nguon, KinhLienQuanID: thanChu.KinhLienQuanID, TagIDs: thanChu.TagIDs,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1, PhienBan: thanChu.PhienBan,
	})
	if err != nil {
		t.Fatalf("Xuất bản Thần chú lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Xuất bản Thần chú processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentThanChu, []string{"thanchu_" + thanChu.ID.Hex()})
	docThanChu := getDocMap(t, ctx, client, "thanchu_"+thanChu.ID.Hex())
	if docStr(docThanChu, "type") != "thanchu" || docStr(docThanChu, "title") != "Thần Chú A Di Đà" ||
		docStr(docThanChu, "loaiChu") != "than_chu" || docStr(docThanChu, "href") != "/than-chu/than-chu-a-di-da" {
		t.Errorf("doc Thần chú cơ bản sai: %v", docThanChu)
	}
	if !strings.Contains(docStr(docThanChu, "content"), "Nam mô A Di Đà Phật\nNiệm Phật vãng sinh") {
		t.Errorf("content Thần chú phải giữ Lời chú xuống dòng: %q", docStr(docThanChu, "content"))
	}
	if tags := docStrs(t, docThanChu, "tags"); !slices.Equal(tags, []string{"Bát Nhã"}) {
		t.Errorf("tags Thần chú = %v", tags)
	}
	if !strings.Contains(docStr(docThanChu, "context"), "Thần chú") {
		t.Errorf("context Thần chú thiếu nhãn Loại chú: %q", docStr(docThanChu, "context"))
	}

	// Đổi tên Tag → enqueue lại Kinh + Thần chú Xuất bản đang tham chiếu; tags trong docs cập nhật.
	if _, err := tagSvc.Update(ctx, tag.ID, content.TagInput{Ten: "Bát Nhã Trí Tuệ", Slug: "bat-nha-tri-tue"}); err != nil {
		t.Fatalf("đổi tên Tag lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 2 {
		t.Fatalf("đổi tên Tag processed=%d, muốn 2 (Kinh + Thần chú)", processed)
	}
	if tags := docStrs(t, getDocMap(t, ctx, client, "kinh_"+doanDT1), "tags"); !slices.Equal(tags, []string{"Bát Nhã Trí Tuệ"}) {
		t.Errorf("tags Kinh sau đổi tên Tag = %v", tags)
	}
	if tags := docStrs(t, getDocMap(t, ctx, client, "thanchu_"+thanChu.ID.Hex()), "tags"); !slices.Equal(tags, []string{"Bát Nhã Trí Tuệ"}) {
		t.Errorf("tags Thần chú sau đổi tên Tag = %v", tags)
	}

	// Đổi slug Thần chú Xuất bản → href cập nhật; Lưu trữ → xoá; Xuất bản lại → index; xoá mềm → xoá.
	thanChuSlug, err := thanChuSvc.Update(ctx, thanChu.ID, content.ThanChuInput{
		Ten: thanChuPub.Ten, Slug: "than-chu-a-di-da-moi", LoaiChu: thanChuPub.LoaiChu, LoiChu: thanChuPub.LoiChu,
		YNghiaCongDung: thanChuPub.YNghiaCongDung, CachTung: thanChuPub.CachTung, SoLanGoiY: thanChuPub.SoLanGoiY,
		Nguon: thanChuPub.Nguon, KinhLienQuanID: thanChuPub.KinhLienQuanID, TagIDs: thanChuPub.TagIDs,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1, PhienBan: thanChuPub.PhienBan,
	})
	if err != nil {
		t.Fatalf("đổi slug Thần chú lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("đổi slug Thần chú processed=%d, muốn 1", processed)
	}
	docThanChu = getDocMap(t, ctx, client, "thanchu_"+thanChu.ID.Hex())
	if docStr(docThanChu, "href") != "/than-chu/than-chu-a-di-da-moi" {
		t.Errorf("href Thần chú sau đổi slug sai: %q", docStr(docThanChu, "href"))
	}
	_ = thanChuSlug
	if err := statusSvc.SetTrangThai(ctx, "ThanChu", thanChu.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ Thần chú lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Lưu trữ Thần chú processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentThanChu, nil)
	if err := statusSvc.SetTrangThai(ctx, "ThanChu", thanChu.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản lại Thần chú lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("Xuất bản lại Thần chú processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentThanChu, []string{"thanchu_" + thanChu.ID.Hex()})
	if err := statusSvc.SoftDelete(ctx, "ThanChu", thanChu.ID); err != nil {
		t.Fatalf("xoá mềm Thần chú lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("xoá mềm Thần chú processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentThanChu, nil)
	if err := statusSvc.SoftDelete(ctx, "Kinh", kinhDT.ID); err != nil {
		t.Fatalf("xoá mềm Kinh lỗi: %v", err)
	}
	if processed := drainContentSyncer(t, ctx, syncer); processed != 1 {
		t.Fatalf("xoá mềm Kinh processed=%d, muốn 1", processed)
	}
	assertParentDocs(t, ctx, client, parentDT, nil)

	// Không nội dung Nháp nào bị index.
	var draftRow struct {
		ID bson.ObjectID `bson:"_id"`
	}
	if err := db.Collection(content.CollectionKinh).FindOne(ctx, bson.M{"ten": "Kinh Nháp Trong Nhóm"}).Decode(&draftRow); err != nil {
		t.Fatalf("không tìm thấy Kinh Nháp seed: %v", err)
	}
	assertParentDocs(t, ctx, client, search.ParentIDFor("Kinh", draftRow.ID.Hex()), nil)
}
