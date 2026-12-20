//go:build integration

package outbox_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/outbox"
	"sutraapp/server/test/testutil"
)

func TestEnsureIndexes(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	q := outbox.NewQueue(db)
	if err := q.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes lỗi: %v", err)
	}
	cur, err := db.Collection("outbox").Indexes().List(ctx)
	if err != nil {
		t.Fatalf("list indexes lỗi: %v", err)
	}
	defer cur.Close(ctx)
	var names []string
	for cur.Next(ctx) {
		var idx bson.M
		if err := cur.Decode(&idx); err != nil {
			t.Fatalf("decode index lỗi: %v", err)
		}
		if n, ok := idx["name"].(string); ok {
			names = append(names, n)
		}
	}
	want := []string{"trangThai_1_lanThuSauLuc_1", "loai_1_trangThai_1", "leaseHetLuc_1"}
	for _, w := range want {
		found := false
		for _, n := range names {
			if n == w {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("thiếu index %q trong outbox; có: %v", w, names)
		}
	}
}

func TestOutboxLeaseCompleteRetryAndStaleRecovery(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	now := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	q := outbox.NewQueue(db, outbox.WithClock(clock))
	if err := q.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes lỗi: %v", err)
	}

	// 1. Enqueue → ChoXuLy.
	id, err := q.Enqueue(ctx, outbox.LoaiTimKiem, map[string]any{"noiDungId": "abc"})
	if err != nil {
		t.Fatalf("Enqueue lỗi: %v", err)
	}
	rec, err := q.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get lỗi: %v", err)
	}
	if rec.TrangThai != outbox.TrangThaiChoXuLy || rec.SoLanThu != 0 || !rec.LanThuSauLuc.Equal(now) {
		t.Fatalf("record mới sai: %+v", rec)
	}
	if rec.DuLieu["noiDungId"] != "abc" {
		t.Fatalf("duLieu = %v", rec.DuLieu)
	}

	// 2. Claim lease 30s; claim lần 2 không lấy lại khi còn lease.
	claimed, err := q.Claim(ctx, 10, 30*time.Second)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("Claim đầu = %v, err=%v", claimed, err)
	}
	lease := claimed[0]
	if lease.TrangThai != outbox.TrangThaiDangXuLy || lease.LeaseHetLuc == nil || !lease.LeaseHetLuc.Equal(now.Add(30*time.Second)) {
		t.Fatalf("lease sai: %+v", lease)
	}
	if again, err := q.Claim(ctx, 10, 30*time.Second); err != nil || len(again) != 0 {
		t.Fatalf("Claim khi lease còn hiệu lực phải rỗng, được %d err=%v", len(again), err)
	}

	// 3. Complete → Xong + hoanThanhLuc, không claim lại.
	if err := q.Complete(ctx, lease.ID); err != nil {
		t.Fatalf("Complete lỗi: %v", err)
	}
	done, _ := q.Get(ctx, lease.ID)
	if done.TrangThai != outbox.TrangThaiXong || done.HoanThanhLuc == nil || !done.HoanThanhLuc.Equal(now) || done.LeaseHetLuc != nil {
		t.Fatalf("trạng thái Xong sai: %+v", done)
	}
	if more, _ := q.Claim(ctx, 10, time.Minute); len(more) != 0 {
		t.Fatalf("record Xong không được claim lại: %+v", more)
	}

	// 4. Retry + backoff rồi hết lượt → Loi.
	if _, err := q.Enqueue(ctx, outbox.LoaiEmail, map[string]any{"loaiEmail": "XacMinhEmail"}); err != nil {
		t.Fatalf("Enqueue email lỗi: %v", err)
	}
	attempts := 0
	worker := outbox.NewWorker(q, func(ctx context.Context, rec outbox.Record) error {
		attempts++
		return errors.New("smtp tạm lỗi")
	}, outbox.WithBatchSize(5), outbox.WithMaxRetries(2), outbox.WithBackoff(func(attempt int) time.Duration {
		return time.Duration(attempt) * time.Minute
	}))

	processed, err := worker.ProcessBatch(ctx)
	if err != nil || processed != 1 || attempts != 1 {
		t.Fatalf("ProcessBatch#1 processed=%d attempts=%d err=%v", processed, attempts, err)
	}
	failedRecs, _ := q.Claim(ctx, 10, time.Minute)
	if len(failedRecs) != 0 {
		t.Fatalf("chưa tới lanThuSauLuc không được claim: %+v", failedRecs)
	}
	// Lấy trực tiếp record để kiểm tra trạng thái sau lỗi.
	var emailRec outbox.Record
	if err := db.Collection("outbox").FindOne(ctx, bson.M{"loai": outbox.LoaiEmail}).Decode(&emailRec); err != nil {
		t.Fatalf("không đọc được record email: %v", err)
	}
	if emailRec.TrangThai != outbox.TrangThaiChoXuLy || emailRec.SoLanThu != 1 || !strings.Contains(emailRec.LoiCuoi, "smtp") || !emailRec.LanThuSauLuc.Equal(now.Add(time.Minute)) {
		t.Fatalf("retry/backoff sai: %+v", emailRec)
	}

	now = now.Add(30 * time.Second)
	if recs, _ := q.Claim(ctx, 10, time.Minute); len(recs) != 0 {
		t.Fatalf("mới +30s chưa tới backoff: %+v", recs)
	}
	now = now.Add(30 * time.Second) // đúng now+1m

	processed, err = worker.ProcessBatch(ctx)
	if err != nil || processed != 1 || attempts != 2 {
		t.Fatalf("ProcessBatch#2 processed=%d attempts=%d err=%v", processed, attempts, err)
	}
	exhausted, _ := q.Get(ctx, emailRec.ID)
	if exhausted.TrangThai != outbox.TrangThaiLoi || exhausted.SoLanThu != 2 || exhausted.HoanThanhLuc != nil {
		t.Fatalf("hết lượt phải Loi: %+v", exhausted)
	}
	if recs, _ := q.Claim(ctx, 10, time.Minute); len(recs) != 0 {
		t.Fatalf("record Loi không được claim lại: %+v", recs)
	}

	// 5. Stale lease recovery: lease hết hạn được claim lại, không tăng soLanThu.
	staleID, err := q.Enqueue(ctx, outbox.LoaiTimKiem, map[string]any{"noiDungId": "stale"})
	if err != nil {
		t.Fatalf("Enqueue stale lỗi: %v", err)
	}
	first, err := q.Claim(ctx, 10, 10*time.Second)
	if err != nil || len(first) != 1 || first[0].ID != staleID {
		t.Fatalf("Claim stale lần đầu sai: %+v err=%v", first, err)
	}
	now = now.Add(11 * time.Second)
	recovered, err := q.Claim(ctx, 10, 20*time.Second)
	if err != nil || len(recovered) != 1 || recovered[0].ID != staleID {
		t.Fatalf("lease hết hạn phải được claim lại: %+v err=%v", recovered, err)
	}
	if recovered[0].TrangThai != outbox.TrangThaiDangXuLy || recovered[0].SoLanThu != 0 || !recovered[0].LeaseHetLuc.Equal(now.Add(20*time.Second)) {
		t.Fatalf("recover lease sai: %+v", recovered[0])
	}
}

func TestDefaultBackoffRange(t *testing.T) {
	cases := map[int]time.Duration{
		1: time.Second, 2: 5 * time.Second, 3: 30 * time.Second,
		4: 2 * time.Minute, 5: 10 * time.Minute, 6: 30 * time.Minute,
		7: time.Hour, 20: time.Hour,
	}
	for attempt, base := range cases {
		got := outbox.DefaultBackoff(attempt)
		if got < base*9/10 || got > base*11/10 {
			t.Errorf("DefaultBackoff(%d) = %s, muốn trong [%s,%s]", attempt, got, base*9/10, base*11/10)
		}
	}
}
