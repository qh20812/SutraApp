package outbox

import (
	"context"
	"math/rand/v2"
	"time"
)

// Handler xử lý một bản ghi outbox đã được claim; lỗi trả về sẽ kích hoạt retry/backoff.
type Handler func(ctx context.Context, rec Record) error

// Worker nhận lease bản ghi outbox và gọi Handler tuần tự theo batch.
type Worker struct {
	queue      *Queue
	handler    Handler
	batchSize  int
	lease      time.Duration
	maxRetries int
	backoff    func(attempt int) time.Duration
	loai       Loai
}

type WorkerOption func(*Worker)

func WithBatchSize(n int) WorkerOption {
	return func(w *Worker) {
		if n > 0 {
			w.batchSize = n
		}
	}
}

func WithLease(d time.Duration) WorkerOption {
	return func(w *Worker) {
		if d > 0 {
			w.lease = d
		}
	}
}

func WithMaxRetries(n int) WorkerOption {
	return func(w *Worker) {
		if n > 0 {
			w.maxRetries = n
		}
	}
}

func WithBackoff(fn func(attempt int) time.Duration) WorkerOption {
	return func(w *Worker) {
		if fn != nil {
			w.backoff = fn
		}
	}
}

// WithLoai giới hạn worker chỉ claim bản ghi thuộc loại outbox này.
func WithLoai(loai Loai) WorkerOption {
	return func(w *Worker) {
		w.loai = loai
	}
}

func NewWorker(q *Queue, handler Handler, opts ...WorkerOption) *Worker {
	w := &Worker{
		queue:      q,
		handler:    handler,
		batchSize:  20,
		lease:      60 * time.Second,
		maxRetries: 10,
		backoff:    DefaultBackoff,
	}
	for _, opt := range opts {
		opt(w)
	}
	return w
}

// ProcessBatch claim một batch, xử lý và ghi nhận Xong hoặc retry/backoff/Loi.
// Trả về số bản ghi đã xử lý (thành công hoặc đã ghi nhận lỗi).
func (w *Worker) ProcessBatch(ctx context.Context) (int, error) {
	if w.handler == nil {
		return 0, nil
	}
	var records []Record
	var err error
	if w.loai != "" {
		records, err = w.queue.ClaimLoai(ctx, w.loai, w.batchSize, w.lease)
	} else {
		records, err = w.queue.Claim(ctx, w.batchSize, w.lease)
	}
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, rec := range records {
		if err := ctx.Err(); err != nil {
			return processed, err
		}
		handleErr := w.handler(ctx, rec)
		if handleErr != nil {
			attempt := rec.SoLanThu + 1
			if err := w.queue.Fail(ctx, rec.ID, attempt, handleErr.Error(), w.maxRetries, w.backoff); err != nil {
				return processed, err
			}
		} else {
			if err := w.queue.Complete(ctx, rec.ID); err != nil {
				return processed, err
			}
		}
		processed++
	}
	return processed, nil
}

// DefaultBackoff: 1s, 5s, 30s, 2m, 10m, 30m, 1h, sau đó 1h, kèm jitter ±10%.
func DefaultBackoff(attempt int) time.Duration {
	base := time.Hour
	switch {
	case attempt <= 1:
		base = time.Second
	case attempt == 2:
		base = 5 * time.Second
	case attempt == 3:
		base = 30 * time.Second
	case attempt == 4:
		base = 2 * time.Minute
	case attempt == 5:
		base = 10 * time.Minute
	case attempt == 6:
		base = 30 * time.Minute
	}
	jitter := base / 10
	if jitter <= 0 {
		return base
	}
	delta := time.Duration(rand.Int64N(int64(2*jitter) + 1))
	return base - jitter + delta
}
