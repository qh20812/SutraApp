package outbox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sutraapp/server/internal/database"
)

const CollectionName = "outbox"

type Loai string

const (
	LoaiTimKiem Loai = "TimKiem"
	LoaiEmail   Loai = "Email"
)

type TrangThai string

const (
	TrangThaiChoXuLy  TrangThai = "ChoXuLy"
	TrangThaiDangXuLy TrangThai = "DangXuLy"
	TrangThaiXong     TrangThai = "Xong"
	TrangThaiLoi      TrangThai = "Loi"
)

// Record ánh xạ collection outbox (data-model.md: outbox.*).
type Record struct {
	ID           bson.ObjectID  `bson:"_id,omitempty"`
	Loai         Loai           `bson:"loai"`
	TrangThai    TrangThai      `bson:"trangThai"`
	DuLieu       map[string]any `bson:"duLieu"`
	SoLanThu     int            `bson:"soLanThu"`
	LanThuSauLuc time.Time      `bson:"lanThuSauLuc"`
	LeaseHetLuc  *time.Time     `bson:"leaseHetLuc,omitempty"`
	LoiCuoi      string         `bson:"loiCuoi,omitempty"`
	HoanThanhLuc *time.Time     `bson:"hoanThanhLuc,omitempty"`
	CreatedAt    time.Time      `bson:"createdAt"`
	UpdatedAt    time.Time      `bson:"updatedAt"`
}

var (
	ErrLeaseLost = errors.New("outbox: bản ghi không còn ở trạng thái đang xử lý")
	ErrNotFound  = errors.New("outbox: không tìm thấy bản ghi")
)

// Option cấu hình Queue.
type Option func(*Queue)

// WithClock inject đồng hồ cho test (mặc định time.Now).
func WithClock(now func() time.Time) Option {
	return func(q *Queue) {
		if now != nil {
			q.now = now
		}
	}
}

// Queue thao tác collection outbox; Enqueue dùng được trong transaction context.
type Queue struct {
	db   *database.DB
	coll *mongo.Collection
	now  func() time.Time
}

func NewQueue(db *database.DB, opts ...Option) *Queue {
	q := &Queue{
		db:   db,
		coll: db.Collection(CollectionName),
		now:  time.Now,
	}
	for _, opt := range opts {
		opt(q)
	}
	return q
}

func (q *Queue) Collection() *mongo.Collection { return q.coll }

// EnsureIndexes tạo các index vận hành outbox (idempotent).
func (q *Queue) EnsureIndexes(ctx context.Context) error {
	_, err := q.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "trangThai", Value: 1}, {Key: "lanThuSauLuc", Value: 1}}},
		{Keys: bson.D{{Key: "loai", Value: 1}, {Key: "trangThai", Value: 1}}},
		{
			Keys: bson.D{{Key: "leaseHetLuc", Value: 1}},
			Options: options.Index().
				SetName("leaseHetLuc_1").
				SetPartialFilterExpression(bson.M{"trangThai": TrangThaiDangXuLy}),
		},
	})
	if err != nil {
		return fmt.Errorf("tạo index outbox: %w", err)
	}
	return nil
}

// Enqueue ghi một sự kiện ChoXuLy với lanThuSauLuc = now. Nếu ctx là transaction context,
// lệnh ghi nằm trong cùng transaction với thay đổi nghiệp vụ.
func (q *Queue) Enqueue(ctx context.Context, loai Loai, duLieu map[string]any) (bson.ObjectID, error) {
	now := q.now().UTC()
	if duLieu == nil {
		duLieu = map[string]any{}
	}
	rec := Record{
		ID:           bson.NewObjectID(),
		Loai:         loai,
		TrangThai:    TrangThaiChoXuLy,
		DuLieu:       duLieu,
		SoLanThu:     0,
		LanThuSauLuc: now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := q.coll.InsertOne(ctx, rec); err != nil {
		return bson.NilObjectID, fmt.Errorf("enqueue outbox: %w", err)
	}
	return rec.ID, nil
}

// Get đọc một bản ghi outbox theo _id.
func (q *Queue) Get(ctx context.Context, id bson.ObjectID) (Record, error) {
	var rec Record
	err := q.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&rec)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Record{}, ErrNotFound
	}
	if err != nil {
		return Record{}, fmt.Errorf("đọc outbox: %w", err)
	}
	return rec, nil
}

// Claim nhận tối đa limit bản ghi cần xử lý: ChoXuLy tới hạn hoặc DangXuLy có lease hết hạn.
func (q *Queue) Claim(ctx context.Context, limit int, lease time.Duration) ([]Record, error) {
	return q.claim(ctx, "", limit, lease)
}

// ClaimLoai như Claim nhưng chỉ nhận bản ghi thuộc loại outbox cụ thể.
func (q *Queue) ClaimLoai(ctx context.Context, loai Loai, limit int, lease time.Duration) ([]Record, error) {
	return q.claim(ctx, loai, limit, lease)
}

func (q *Queue) claim(ctx context.Context, loai Loai, limit int, lease time.Duration) ([]Record, error) {
	if limit <= 0 {
		return nil, nil
	}
	if lease <= 0 {
		lease = 60 * time.Second
	}
	now := q.now().UTC()
	claimed := make([]Record, 0, limit)

	for len(claimed) < limit {
		filter := bson.M{
			"$or": []bson.M{
				{"trangThai": TrangThaiChoXuLy, "lanThuSauLuc": bson.M{"$lte": now}},
				{"trangThai": TrangThaiDangXuLy, "leaseHetLuc": bson.M{"$lte": now}},
			},
		}
		if loai != "" {
			filter["loai"] = loai
		}
		update := bson.M{
			"$set": bson.M{
				"trangThai":   TrangThaiDangXuLy,
				"leaseHetLuc": now.Add(lease),
				"updatedAt":   now,
			},
		}
		var rec Record
		err := q.coll.FindOneAndUpdate(
			ctx,
			filter,
			update,
			options.FindOneAndUpdate().
				SetSort(bson.D{{Key: "lanThuSauLuc", Value: 1}, {Key: "_id", Value: 1}}).
				SetReturnDocument(options.After),
		).Decode(&rec)
		if errors.Is(err, mongo.ErrNoDocuments) {
			break
		}
		if err != nil {
			return claimed, fmt.Errorf("claim outbox: %w", err)
		}
		claimed = append(claimed, rec)
	}
	return claimed, nil
}

// Complete chuyển một bản ghi DangXuLy thành Xong.
func (q *Queue) Complete(ctx context.Context, id bson.ObjectID) error {
	now := q.now().UTC()
	res, err := q.coll.UpdateOne(
		ctx,
		bson.M{"_id": id, "trangThai": TrangThaiDangXuLy},
		bson.M{
			"$set": bson.M{
				"trangThai":    TrangThaiXong,
				"hoanThanhLuc": now,
				"updatedAt":    now,
			},
			"$unset": bson.M{"leaseHetLuc": "", "loiCuoi": ""},
		},
	)
	if err != nil {
		return fmt.Errorf("complete outbox: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrLeaseLost
	}
	return nil
}

// Fail ghi nhận lượt thử thất bại: tăng soLanThu, lưu loiCuoi; nếu còn lượt thì ChoXuLy
// với lanThuSauLuc = now + backoff(soLanThu), hết lượt thì Loi.
func (q *Queue) Fail(ctx context.Context, id bson.ObjectID, soLanThu int, errMsg string, maxRetries int, backoff func(attempt int) time.Duration) error {
	now := q.now().UTC()
	set := bson.M{
		"soLanThu":  soLanThu,
		"loiCuoi":   errMsg,
		"updatedAt": now,
	}
	unset := bson.M{"leaseHetLuc": ""}
	if maxRetries < 1 {
		maxRetries = 1
	}
	if soLanThu >= maxRetries {
		set["trangThai"] = TrangThaiLoi
	} else {
		if backoff == nil {
			backoff = DefaultBackoff
		}
		delay := backoff(soLanThu)
		if delay < 0 {
			delay = 0
		}
		set["trangThai"] = TrangThaiChoXuLy
		set["lanThuSauLuc"] = now.Add(delay)
	}

	res, err := q.coll.UpdateOne(
		ctx,
		bson.M{"_id": id, "trangThai": TrangThaiDangXuLy},
		bson.M{"$set": set, "$unset": unset},
	)
	if err != nil {
		return fmt.Errorf("fail outbox: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrLeaseLost
	}
	return nil
}
