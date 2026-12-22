package users

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
)

var (
	ErrNotFound           = errors.New("users: không tìm thấy Người dùng")
	ErrLastAdminProtected = errors.New("users: Admin hoạt động cuối cùng được bảo vệ")
	ErrInvalidVaiTro      = errors.New("users: vai trò không hợp lệ")
	ErrInvalidFilter      = errors.New("users: bộ lọc không hợp lệ")
)

// ListFilter bộ lọc danh sách Người dùng.
type ListFilter struct {
	Q        string
	VaiTro   string
	BiKhoa   *bool
	Page     int
	PageSize int
}

// ContentCounts đếm nội dung theo trạng thái (không tính bản ghi đã xoá mềm).
type ContentCounts struct {
	Tong    int `json:"tong"`
	Nhap    int `json:"nhap"`
	XuatBan int `json:"xuatBan"`
	LuuTru  int `json:"luuTru"`
}

// UserCounts đếm Người dùng theo trạng thái khoá.
type UserCounts struct {
	Tong         int `json:"tong"`
	DangHoatDong int `json:"dangHoatDong"`
	BiKhoa       int `json:"biKhoa"`
}

// Overview số liệu Tổng quan Admin.
type Overview struct {
	Kinh      ContentCounts `json:"kinh"`
	Truyen    ContentCounts `json:"truyen"`
	ThanChu   ContentCounts `json:"thanChu"`
	NguoiDung UserCounts    `json:"nguoiDung"`
}

// Service nghiệp vụ quản trị Người dùng và Tổng quan.
type Service struct {
	db       *database.DB
	users    *mongo.Collection
	sessions *mongo.Collection
}

func NewService(db *database.DB) *Service {
	return &Service{
		db:       db,
		users:    db.Collection(auth.CollectionNguoiDung),
		sessions: db.Collection(auth.CollectionPhien),
	}
}

func (s *Service) findUser(ctx context.Context, id bson.ObjectID) (auth.NguoiDung, error) {
	var u auth.NguoiDung
	err := s.users.FindOne(ctx, bson.M{"_id": id}).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return auth.NguoiDung{}, ErrNotFound
	}
	if err != nil {
		return auth.NguoiDung{}, fmt.Errorf("đọc Người dùng: %w", err)
	}
	return u, nil
}

// List trả danh sách Người dùng theo tìm kiếm email/tên, lọc vai trò/trạng thái khoá và phân trang.
func (s *Service) List(ctx context.Context, f ListFilter) ([]auth.NguoiDung, int64, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
	vaiTro := strings.TrimSpace(f.VaiTro)
	if vaiTro != "" && vaiTro != auth.VaiTroAdmin && vaiTro != auth.VaiTroUser {
		return nil, 0, ErrInvalidVaiTro
	}
	filter := bson.M{}
	if vaiTro != "" {
		filter["vaiTro"] = vaiTro
	}
	if f.BiKhoa != nil {
		filter["biKhoa"] = *f.BiKhoa
	}
	if q := strings.TrimSpace(f.Q); q != "" {
		pattern := bson.M{"$regex": regexp.QuoteMeta(q), "$options": "i"}
		filter["$or"] = []bson.M{{"email": pattern}, {"tenHienThi": pattern}}
	}
	total, err := s.users.CountDocuments(ctx, filter, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("đếm Người dùng: %w", err)
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip(int64((f.Page - 1) * f.PageSize)).
		SetLimit(int64(f.PageSize))
	cur, err := s.users.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("liệt kê Người dùng: %w", err)
	}
	defer cur.Close(ctx)
	items := make([]auth.NguoiDung, 0)
	if err := cur.All(ctx, &items); err != nil {
		return nil, 0, fmt.Errorf("decode danh sách Người dùng: %w", err)
	}
	return items, total, nil
}

// SetLocked khoá/mở khoá Người dùng. Khoá thu hồi ngay mọi phiên; không cho khoá Admin
// hoạt động cuối cùng. Không xoá dữ liệu Người dùng.
func (s *Service) SetLocked(ctx context.Context, id bson.ObjectID, biKhoa bool) (auth.NguoiDung, error) {
	target, err := s.findUser(ctx, id)
	if err != nil {
		return auth.NguoiDung{}, err
	}
	if target.BiKhoa == biKhoa {
		return target, nil
	}
	if biKhoa && target.VaiTro == auth.VaiTroAdmin {
		n, err := s.users.CountDocuments(ctx, bson.M{
			"vaiTro": auth.VaiTroAdmin, "biKhoa": false, "_id": bson.M{"$ne": id},
		})
		if err != nil {
			return auth.NguoiDung{}, fmt.Errorf("đếm Admin hoạt động: %w", err)
		}
		if n == 0 {
			return auth.NguoiDung{}, ErrLastAdminProtected
		}
	}
	now := time.Now().UTC()
	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.users.UpdateOne(txCtx,
			bson.M{"_id": id},
			bson.M{"$set": bson.M{"biKhoa": biKhoa, "updatedAt": now}},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return ErrNotFound
		}
		if biKhoa {
			if _, err := s.sessions.UpdateMany(txCtx,
				bson.M{"nguoiDungId": id, "daThuHoi": false},
				bson.M{"$set": bson.M{"daThuHoi": true, "thuHoiLuc": now, "updatedAt": now}},
			); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return auth.NguoiDung{}, ErrNotFound
		}
		return auth.NguoiDung{}, fmt.Errorf("cập nhật trạng thái khoá Người dùng: %w", err)
	}
	target.BiKhoa = biKhoa
	target.UpdatedAt = now
	return target, nil
}

// SetRole đổi vai trò user ↔ admin; từ chối nếu làm mất Admin hoạt động cuối cùng.
func (s *Service) SetRole(ctx context.Context, id bson.ObjectID, vaiTro string) (auth.NguoiDung, error) {
	vaiTro = strings.TrimSpace(vaiTro)
	if vaiTro != auth.VaiTroAdmin && vaiTro != auth.VaiTroUser {
		return auth.NguoiDung{}, ErrInvalidVaiTro
	}
	target, err := s.findUser(ctx, id)
	if err != nil {
		return auth.NguoiDung{}, err
	}
	if target.VaiTro == vaiTro {
		return target, nil
	}
	if target.VaiTro == auth.VaiTroAdmin && !target.BiKhoa && vaiTro != auth.VaiTroAdmin {
		n, err := s.users.CountDocuments(ctx, bson.M{
			"vaiTro": auth.VaiTroAdmin, "biKhoa": false, "_id": bson.M{"$ne": id},
		})
		if err != nil {
			return auth.NguoiDung{}, fmt.Errorf("đếm Admin hoạt động: %w", err)
		}
		if n == 0 {
			return auth.NguoiDung{}, ErrLastAdminProtected
		}
	}
	now := time.Now().UTC()
	res, err := s.users.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"vaiTro": vaiTro, "updatedAt": now}},
	)
	if err != nil {
		return auth.NguoiDung{}, fmt.Errorf("đổi vai trò Người dùng: %w", err)
	}
	if res.MatchedCount == 0 {
		return auth.NguoiDung{}, ErrNotFound
	}
	target.VaiTro = vaiTro
	target.UpdatedAt = now
	return target, nil
}

func (s *Service) countContent(ctx context.Context, coll string) (ContentCounts, error) {
	cur, err := s.db.Collection(coll).Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"daXoa": false}}},
		{{Key: "$group", Value: bson.M{"_id": "$trangThai", "n": bson.M{"$sum": 1}}}},
	})
	if err != nil {
		return ContentCounts{}, fmt.Errorf("đếm %s theo trạng thái: %w", coll, err)
	}
	var rows []struct {
		ID string `bson:"_id"`
		N  int    `bson:"n"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return ContentCounts{}, fmt.Errorf("decode đếm %s: %w", coll, err)
	}
	var out ContentCounts
	for _, r := range rows {
		out.Tong += r.N
		switch r.ID {
		case content.TrangThaiNhap:
			out.Nhap += r.N
		case content.TrangThaiXuatBan:
			out.XuatBan += r.N
		case content.TrangThaiLuuTru:
			out.LuuTru += r.N
		}
	}
	return out, nil
}

func (s *Service) countUsers(ctx context.Context) (UserCounts, error) {
	cur, err := s.users.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$group", Value: bson.M{"_id": "$biKhoa", "n": bson.M{"$sum": 1}}}},
	})
	if err != nil {
		return UserCounts{}, fmt.Errorf("đếm Người dùng: %w", err)
	}
	var rows []struct {
		ID bool `bson:"_id"`
		N  int  `bson:"n"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return UserCounts{}, fmt.Errorf("decode đếm Người dùng: %w", err)
	}
	var out UserCounts
	for _, r := range rows {
		out.Tong += r.N
		if r.ID {
			out.BiKhoa += r.N
		} else {
			out.DangHoatDong += r.N
		}
	}
	return out, nil
}

// GetOverview trả số liệu nội dung theo trạng thái và Người dùng hoạt động/bị khoá.
func (s *Service) GetOverview(ctx context.Context) (Overview, error) {
	var ov Overview
	var err error
	if ov.Kinh, err = s.countContent(ctx, content.CollectionKinh); err != nil {
		return Overview{}, err
	}
	if ov.Truyen, err = s.countContent(ctx, content.CollectionTruyen); err != nil {
		return Overview{}, err
	}
	if ov.ThanChu, err = s.countContent(ctx, content.CollectionThanChu); err != nil {
		return Overview{}, err
	}
	if ov.NguoiDung, err = s.countUsers(ctx); err != nil {
		return Overview{}, err
	}
	return ov, nil
}
