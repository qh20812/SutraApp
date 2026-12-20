package search

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/outbox"
)

// DocumentBuilder dựng danh sách document hiện tại cho một sự kiện outbox TimKiem.
// published=false nghĩa là nội dung không còn Xuất bản (hoặc đã xoá mềm) → worker xoá index.
type DocumentBuilder func(ctx context.Context, duLieu map[string]any) (docs []Document, published bool, err error)

// Syncer tiêu thụ outbox loai=TimKiem, đồng bộ tài liệu sang Meilisearch idempotent.
type Syncer struct {
	queue      *outbox.Queue
	client     *Client
	builder    DocumentBuilder
	batchSize  int
	lease      time.Duration
	maxRetries int
	backoff    func(attempt int) time.Duration
}

type SyncerOption func(*Syncer)

func WithSyncerBatchSize(n int) SyncerOption {
	return func(s *Syncer) {
		if n > 0 {
			s.batchSize = n
		}
	}
}

func WithSyncerLease(d time.Duration) SyncerOption {
	return func(s *Syncer) {
		if d > 0 {
			s.lease = d
		}
	}
}

func WithSyncerMaxRetries(n int) SyncerOption {
	return func(s *Syncer) {
		if n > 0 {
			s.maxRetries = n
		}
	}
}

func WithSyncerBackoff(fn func(attempt int) time.Duration) SyncerOption {
	return func(s *Syncer) {
		if fn != nil {
			s.backoff = fn
		}
	}
}

func NewSyncer(queue *outbox.Queue, client *Client, builder DocumentBuilder, opts ...SyncerOption) *Syncer {
	s := &Syncer{
		queue:      queue,
		client:     client,
		builder:    builder,
		batchSize:  20,
		lease:      60 * time.Second,
		maxRetries: 10,
		backoff:    outbox.DefaultBackoff,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Syncer) worker() *outbox.Worker {
	return outbox.NewWorker(s.queue, s.handle,
		outbox.WithLoai(outbox.LoaiTimKiem),
		outbox.WithBatchSize(s.batchSize),
		outbox.WithLease(s.lease),
		outbox.WithMaxRetries(s.maxRetries),
		outbox.WithBackoff(s.backoff),
	)
}

// ProcessBatch claim và xử lý một batch outbox TimKiem (lease/retry do outbox.Worker đảm nhiệm).
func (s *Syncer) ProcessBatch(ctx context.Context) (int, error) {
	if s == nil || s.queue == nil || s.client == nil || s.builder == nil {
		return 0, fmt.Errorf("search: syncer chưa được cấu hình đầy đủ")
	}
	return s.worker().ProcessBatch(ctx)
}

func dataString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case bson.ObjectID:
		return t.Hex()
	default:
		return fmt.Sprint(t)
	}
}

func (s *Syncer) handle(ctx context.Context, rec outbox.Record) error {
	loaiNoiDung := dataString(rec.DuLieu, "loaiNoiDung")
	noiDungID := dataString(rec.DuLieu, "noiDungId")
	parentID := ParentIDFor(loaiNoiDung, noiDungID)
	if parentID == "" {
		return fmt.Errorf("search: outbox TimKiem thiếu loaiNoiDung/noiDungId hợp lệ: %v", rec.DuLieu)
	}

	hanhDong := dataString(rec.DuLieu, "hanhDong")
	if hanhDong == "Delete" {
		return s.client.DeleteDocumentsByFilter(ctx, ParentFilter(parentID))
	}

	docs, published, err := s.builder(ctx, rec.DuLieu)
	if err != nil {
		return err
	}
	if !published {
		return s.client.DeleteDocumentsByFilter(ctx, ParentFilter(parentID))
	}

	// Chuẩn hoá ParentID bắt buộc và validate trước khi ghi.
	for i := range docs {
		if docs[i].ParentID == "" {
			docs[i].ParentID = parentID
		}
		if err := docs[i].Validate(); err != nil {
			return err
		}
	}
	if len(docs) > 0 {
		if err := s.client.AddDocuments(ctx, docs); err != nil {
			return err
		}
	}

	existing, err := s.client.ListDocumentIDsByParent(ctx, parentID)
	if err != nil {
		return err
	}
	keep := make(map[string]struct{}, len(docs))
	for _, d := range docs {
		keep[d.ID] = struct{}{}
	}
	var stale []string
	for _, id := range existing {
		if _, ok := keep[id]; !ok {
			stale = append(stale, id)
		}
	}
	if len(stale) > 0 {
		return s.client.DeleteDocuments(ctx, stale)
	}
	return nil
}
