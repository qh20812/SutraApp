package content

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
)

// ValidTransition kiểm tra luồng trạng thái nội dung:
// Nhap → XuatBan → LuuTru → XuatBan (không có Nhap ↔ LuuTru trực tiếp).
func ValidTransition(tu, den string) bool {
	switch {
	case tu == TrangThaiNhap && den == TrangThaiXuatBan:
		return true
	case tu == TrangThaiXuatBan && den == TrangThaiLuuTru:
		return true
	case tu == TrangThaiLuuTru && den == TrangThaiXuatBan:
		return true
	default:
		return false
	}
}

type StatusOption func(*StatusService)

func WithStatusClock(now func() time.Time) StatusOption {
	return func(s *StatusService) {
		if now != nil {
			s.now = now
		}
	}
}

// StatusService cung cấp helper chuyển trạng thái/xoá mềm dùng chung cho Kinh/Truyện/Thần chú.
type StatusService struct {
	db    *database.DB
	queue *outbox.Queue
	now   func() time.Time
}

func NewStatusService(db *database.DB, q *outbox.Queue, opts ...StatusOption) *StatusService {
	if q == nil {
		q = outbox.NewQueue(db)
	}
	s := &StatusService{db: db, queue: q, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func contentCollection(db *database.DB, loai string) (*mongo.Collection, error) {
	switch loai {
	case "Kinh":
		return db.Collection(CollectionKinh), nil
	case "Truyen":
		return db.Collection("truyen"), nil
	case "ThanChu":
		return db.Collection("than_chu"), nil
	default:
		return nil, validationErr("loaiNoiDung", "INVALID_ENUM", "Loại nội dung phải là Kinh, Truyen hoặc ThanChu.")
	}
}

type statusSnapshot struct {
	TrangThai  string     `bson:"trangThai"`
	PhienBan   int        `bson:"phienBan"`
	XuatBanLuc *time.Time `bson:"xuatBanLuc,omitempty"`
}

func loadStatusSnapshot(ctx context.Context, coll *mongo.Collection, id bson.ObjectID) (statusSnapshot, error) {
	var snap statusSnapshot
	err := coll.FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&snap)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return statusSnapshot{}, ErrNotFound
	}
	if err != nil {
		return statusSnapshot{}, fmt.Errorf("đọc trạng thái nội dung: %w", err)
	}
	return snap, nil
}

// SetTrangThai đổi trạng thái nội dung, tăng phienBan, đặt xuatBanLuc mỗi lần chuyển sang
// XuatBan và ghi outbox TimKiem trong cùng transaction.
func (s *StatusService) SetTrangThai(ctx context.Context, loaiNoiDung string, id bson.ObjectID, trangThai string) error {
	coll, err := contentCollection(s.db, loaiNoiDung)
	if err != nil {
		return err
	}
	if !validTrangThai(trangThai) {
		return validationErr("trangThai", "INVALID_ENUM", "Trạng thái phải là Nhap, XuatBan hoặc LuuTru.")
	}
	snap, err := loadStatusSnapshot(ctx, coll, id)
	if err != nil {
		return err
	}
	if snap.TrangThai == trangThai {
		return nil
	}
	if !ValidTransition(snap.TrangThai, trangThai) {
		return validationErr("trangThai", "INVALID_TRANSITION",
			fmt.Sprintf("Không thể chuyển từ %s sang %s.", snap.TrangThai, trangThai))
	}
	now := s.now().UTC()
	set := bson.M{
		"trangThai": trangThai,
		"phienBan":  snap.PhienBan + 1,
		"updatedAt": now,
	}
	if trangThai == TrangThaiXuatBan {
		set["xuatBanLuc"] = now
	}
	hanhDong := "Delete"
	if trangThai == TrangThaiXuatBan {
		hanhDong = "Upsert"
	}
	return s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		res, err := coll.UpdateOne(txCtx,
			bson.M{"_id": id, "daXoa": false, "phienBan": snap.PhienBan},
			bson.M{"$set": set},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return fmt.Errorf("%w: nội dung đã bị thay đổi đồng thời", ErrConflict)
		}
		_, err = s.queue.Enqueue(txCtx, outbox.LoaiTimKiem, map[string]any{
			"loaiNoiDung": loaiNoiDung,
			"noiDungId":   id.Hex(),
			"hanhDong":    hanhDong,
		})
		if err != nil {
			return err
		}
		return nil
	})
}

// SoftDelete đánh dấu daXoa/deletedAt, tăng phienBan, tombstone con của Kinh và ghi outbox Delete.
func (s *StatusService) SoftDelete(ctx context.Context, loaiNoiDung string, id bson.ObjectID) error {
	coll, err := contentCollection(s.db, loaiNoiDung)
	if err != nil {
		return err
	}
	snap, err := loadStatusSnapshot(ctx, coll, id)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	return s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		res, err := coll.UpdateOne(txCtx,
			bson.M{"_id": id, "daXoa": false, "phienBan": snap.PhienBan},
			bson.M{"$set": bson.M{
				"daXoa": true, "deletedAt": now, "phienBan": snap.PhienBan + 1, "updatedAt": now,
			}},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return fmt.Errorf("%w: nội dung đã bị thay đổi đồng thời", ErrConflict)
		}
		if loaiNoiDung == "Kinh" {
			if _, err := s.db.Collection(CollectionMucCon).UpdateMany(txCtx,
				bson.M{"kinhId": id, "daXoa": false},
				bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}},
			); err != nil {
				return err
			}
			if _, err := s.db.Collection(CollectionDoan).UpdateMany(txCtx,
				bson.M{"kinhId": id, "daXoa": false},
				bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}},
			); err != nil {
				return err
			}
		}
		_, err = s.queue.Enqueue(txCtx, outbox.LoaiTimKiem, map[string]any{
			"loaiNoiDung": loaiNoiDung,
			"noiDungId":   id.Hex(),
			"hanhDong":    "Delete",
		})
		return err
	})
}
