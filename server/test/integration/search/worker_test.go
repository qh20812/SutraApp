//go:build integration

package search_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/outbox"
	"sutraapp/server/internal/search"
	"sutraapp/server/test/testutil"
)

func TestSearchOutboxSyncerUpsertCleanupDeleteRetryAndLease(t *testing.T) {
	db := testutil.NewTestDB(t)
	url, key := meiliTestConfig(t)
	uid := strings.ToLower("sutraapp_worker_test_" + mustULID(t))

	client, err := search.NewClient(search.Config{URL: url, MasterKey: key, IndexName: uid, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("NewClient lỗi: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := client.EnsureIndex(ctx); err != nil {
		t.Fatalf("EnsureIndex lỗi: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		_ = client.DeleteIndex(cleanupCtx, uid)
	})

	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	queue := outbox.NewQueue(db, outbox.WithClock(clock))
	if err := queue.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes outbox lỗi: %v", err)
	}

	// Seed: một document stale cùng parent abc và một document parent khác phải được giữ nguyên.
	if err := client.AddDocuments(ctx, []search.Document{
		{ID: "doan_stale", Type: "kinh", ParentID: "kinh_abc", Title: "Cũ", Content: "Cũ", Href: "/kinh/abc#doan_stale"},
		{ID: "kinh_other-1", Type: "kinh", ParentID: "kinh_other", Title: "Kinh khác", Content: "Khác", Href: "/kinh/khac#kinh_other-1"},
	}); err != nil {
		t.Fatalf("seed Meili lỗi: %v", err)
	}

	currentABC := []search.Document{
		{ID: "doan_1", Type: "kinh", ParentID: "kinh_abc", Title: "Kinh Pháp Hoa", Content: "Phẩm Phổ Môn", Href: "/kinh/phap-hoa#doan_1"},
		{ID: "doan_2", Type: "kinh", ParentID: "kinh_abc", Title: "Kinh Pháp Hoa", Content: "Phẩm Phương Tiện", Href: "/kinh/phap-hoa#doan_2"},
	}
	builder := func(ctx context.Context, duLieu map[string]any) ([]search.Document, bool, error) {
		id, _ := duLieu["noiDungId"].(string)
		switch id {
		case "abc":
			return currentABC, true, nil
		case "xyz":
			return nil, false, nil
		default:
			return nil, false, fmt.Errorf("unexpected noiDungId %q", id)
		}
	}
	newSyncer := func(c *search.Client) *search.Syncer {
		return search.NewSyncer(queue, c, builder,
			search.WithSyncerBatchSize(10),
			search.WithSyncerLease(15*time.Second),
			search.WithSyncerMaxRetries(3),
			search.WithSyncerBackoff(func(attempt int) time.Duration { return time.Duration(attempt) * time.Second }),
		)
	}
	syncer := newSyncer(client)

	// 1. Upsert: thêm document mới, xoá stale cùng parent, giữ parent khác.
	upsertID, err := queue.Enqueue(ctx, outbox.LoaiTimKiem, map[string]any{
		"loaiNoiDung": "Kinh", "noiDungId": "abc", "hanhDong": "Upsert",
	})
	if err != nil {
		t.Fatalf("Enqueue lỗi: %v", err)
	}
	processed, err := syncer.ProcessBatch(ctx)
	if err != nil || processed != 1 {
		t.Fatalf("ProcessBatch upsert processed=%d err=%v", processed, err)
	}
	if rec, _ := queue.Get(ctx, upsertID); rec.TrangThai != outbox.TrangThaiXong {
		t.Fatalf("outbox chưa Xong: %+v", rec)
	}
	assertDocExists(t, ctx, client, "doan_1", true)
	assertDocExists(t, ctx, client, "doan_2", true)
	assertDocExists(t, ctx, client, "doan_stale", false)
	assertDocExists(t, ctx, client, "kinh_other-1", true)

	// 2. Upsert lại sau khi nội dung đổi: doan_1 không còn → bị xoá khỏi index, doan_2 cập nhật.
	currentABC = []search.Document{
		{ID: "doan_2", Type: "kinh", ParentID: "kinh_abc", Title: "Kinh Pháp Hoa", Content: "Nội dung đã sửa", Href: "/kinh/phap-hoa#doan_2"},
	}
	if _, err := queue.Enqueue(ctx, outbox.LoaiTimKiem, map[string]any{
		"loaiNoiDung": "Kinh", "noiDungId": "abc", "hanhDong": "Upsert",
	}); err != nil {
		t.Fatalf("Enqueue lần 2 lỗi: %v", err)
	}
	if processed, err := syncer.ProcessBatch(ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch update processed=%d err=%v", processed, err)
	}
	assertDocExists(t, ctx, client, "doan_1", false)
	assertDocExists(t, ctx, client, "doan_2", true)
	var doc struct {
		Content string `json:"content"`
	}
	if err := client.Index().GetDocument(ctx, "doan_2", nil, &doc); err != nil || doc.Content != "Nội dung đã sửa" {
		t.Fatalf("doan_2 chưa cập nhật: doc=%+v err=%v", doc, err)
	}

	// 3. Delete theo outbox: xoá toàn bộ document của parent, giữ parent khác.
	if _, err := queue.Enqueue(ctx, outbox.LoaiTimKiem, map[string]any{
		"loaiNoiDung": "Kinh", "noiDungId": "abc", "hanhDong": "Delete",
	}); err != nil {
		t.Fatalf("Enqueue delete lỗi: %v", err)
	}
	if processed, err := syncer.ProcessBatch(ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch delete processed=%d err=%v", processed, err)
	}
	assertDocExists(t, ctx, client, "doan_2", false)
	assertDocExists(t, ctx, client, "kinh_other-1", true)

	// 4. Builder trả published=false (nội dung bị Lưu trữ/xoá mềm) → xoá document của parent.
	if err := client.AddDocuments(ctx, []search.Document{
		{ID: "thanchu_xyz", Type: "thanchu", ParentID: "thanchu_xyz", Title: "Thần chú", Content: "Lời chú", Href: "/than-chu/xyz"},
	}); err != nil {
		t.Fatalf("seed thanchu lỗi: %v", err)
	}
	if _, err := queue.Enqueue(ctx, outbox.LoaiTimKiem, map[string]any{
		"loaiNoiDung": "ThanChu", "noiDungId": "xyz", "hanhDong": "Upsert",
	}); err != nil {
		t.Fatalf("Enqueue unpublished lỗi: %v", err)
	}
	if processed, err := syncer.ProcessBatch(ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch unpublished processed=%d err=%v", processed, err)
	}
	assertDocExists(t, ctx, client, "thanchu_xyz", false)

	// 5. Retry khi Meili từ chối (sai master key): outbox ChoXuLy + backoff; lần sau xanh.
	currentABC = []search.Document{
		{ID: "doan_1", Type: "kinh", ParentID: "kinh_abc", Title: "Kinh Pháp Hoa", Content: "Phẩm Phổ Môn", Href: "/kinh/phap-hoa#doan_1"},
	}
	badClient, err := search.NewClient(search.Config{URL: url, MasterKey: "sai-master-key", IndexName: uid, Timeout: time.Second})
	if err != nil {
		t.Fatalf("NewClient bad lỗi: %v", err)
	}
	if _, err := queue.Enqueue(ctx, outbox.LoaiTimKiem, map[string]any{
		"loaiNoiDung": "Kinh", "noiDungId": "abc", "hanhDong": "Upsert",
	}); err != nil {
		t.Fatalf("Enqueue retry lỗi: %v", err)
	}
	if processed, err := newSyncer(badClient).ProcessBatch(ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch bad processed=%d err=%v", processed, err)
	}
	var retryRec outbox.Record
	if err := db.Collection(outbox.CollectionName).FindOne(ctx, bson.M{"trangThai": outbox.TrangThaiChoXuLy}).Decode(&retryRec); err != nil {
		t.Fatalf("không tìm thấy record chờ retry: %v", err)
	}
	if retryRec.SoLanThu != 1 || retryRec.LoiCuoi == "" || !retryRec.LanThuSauLuc.Equal(now.Add(time.Second)) {
		t.Fatalf("retry state sai: %+v", retryRec)
	}
	assertDocExists(t, ctx, client, "doan_1", false)

	now = now.Add(time.Second)
	if processed, err := syncer.ProcessBatch(ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch retry lần 2 processed=%d err=%v", processed, err)
	}
	if rec, _ := queue.Get(ctx, retryRec.ID); rec.TrangThai != outbox.TrangThaiXong || rec.SoLanThu != 1 {
		t.Fatalf("record sau retry chưa Xong: %+v", rec)
	}
	assertDocExists(t, ctx, client, "doan_1", true)

	// 6. Lease còn hiệu lực không bị claim; hết hạn mới xử lý.
	leaseEnd := now.Add(30 * time.Second)
	leasedID := bson.NewObjectID()
	if _, err := db.Collection(outbox.CollectionName).InsertOne(ctx, outbox.Record{
		ID:           leasedID,
		Loai:         outbox.LoaiTimKiem,
		TrangThai:    outbox.TrangThaiDangXuLy,
		DuLieu:       map[string]any{"loaiNoiDung": "Kinh", "noiDungId": "abc", "hanhDong": "Upsert"},
		SoLanThu:     0,
		LanThuSauLuc: now,
		LeaseHetLuc:  &leaseEnd,
		CreatedAt:    now,
		UpdatedAt:    now,
	}); err != nil {
		t.Fatalf("seed record leased lỗi: %v", err)
	}
	if processed, err := syncer.ProcessBatch(ctx); err != nil || processed != 0 {
		t.Fatalf("lease còn hiệu lực không được claim: processed=%d err=%v", processed, err)
	}
	now = now.Add(31 * time.Second)
	if processed, err := syncer.ProcessBatch(ctx); err != nil || processed != 1 {
		t.Fatalf("lease hết hạn phải được xử lý: processed=%d err=%v", processed, err)
	}
	if rec, _ := queue.Get(ctx, leasedID); rec.TrangThai != outbox.TrangThaiXong {
		t.Fatalf("record lease hết hạn chưa Xong: %+v", rec)
	}
}

func assertDocExists(t *testing.T, ctx context.Context, client *search.Client, id string, want bool) {
	t.Helper()
	var doc map[string]any
	err := client.Index().GetDocument(ctx, id, nil, &doc)
	exists := err == nil
	if exists != want {
		t.Fatalf("document %q exists=%v, muốn %v (err=%v)", id, exists, want, err)
	}
}
