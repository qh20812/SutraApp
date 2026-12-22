package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sutraapp/server/internal/database"
)

const (
	CollectionNguoiDung    = "nguoi_dung"
	CollectionPhien        = "phien"
	CollectionTokenXacThuc = "token_xac_thuc"

	MuiGioMacDinh = "Asia/Ho_Chi_Minh"
)

type NguoiDung struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email          string        `bson:"email" json:"email"`
	MatKhauHash    string        `bson:"matKhauHash,omitempty" json:"-"`
	GoogleID       string        `bson:"googleId,omitempty" json:"-"`
	VaiTro         string        `bson:"vaiTro" json:"vaiTro"`
	BiKhoa         bool          `bson:"biKhoa" json:"biKhoa"`
	EmailDaXacMinh bool          `bson:"emailDaXacMinh" json:"emailDaXacMinh"`
	TenHienThi     string        `bson:"tenHienThi,omitempty" json:"tenHienThi,omitempty"`
	AnhDaiDien     string        `bson:"anhDaiDien,omitempty" json:"anhDaiDien,omitempty"`
	MuiGio         string        `bson:"muiGio" json:"muiGio"`
	CreatedAt      time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time     `bson:"updatedAt" json:"updatedAt"`
}

type Phien struct {
	ID           bson.ObjectID  `bson:"_id,omitempty"`
	NguoiDungID  bson.ObjectID  `bson:"nguoiDungId"`
	TokenHash    string         `bson:"tokenHash"`
	FamilyID     string         `bson:"familyId"`
	HetHan       time.Time      `bson:"hetHan"`
	DaThuHoi     bool           `bson:"daThuHoi"`
	ThayTheBoiID *bson.ObjectID `bson:"thayTheBoiId,omitempty"`
	ThuHoiLuc    *time.Time     `bson:"thuHoiLuc,omitempty"`
	TaoLuc       time.Time      `bson:"taoLuc"`
	LanDungCuoi  *time.Time     `bson:"lanDungCuoi,omitempty"`
	CreatedAt    time.Time      `bson:"createdAt"`
	UpdatedAt    time.Time      `bson:"updatedAt"`
}

type TokenXacThuc struct {
	ID          bson.ObjectID `bson:"_id,omitempty"`
	NguoiDungID bson.ObjectID `bson:"nguoiDungId"`
	Loai        string        `bson:"loai"`
	TokenHash   string        `bson:"tokenHash"`
	HetHan      time.Time     `bson:"hetHan"`
	DaDungLuc   *time.Time    `bson:"daDungLuc,omitempty"`
	CreatedAt   time.Time     `bson:"createdAt"`
}

type Repository struct {
	db       *database.DB
	users    *mongo.Collection
	sessions *mongo.Collection
	tokens   *mongo.Collection
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{
		db:       db,
		users:    db.Collection(CollectionNguoiDung),
		sessions: db.Collection(CollectionPhien),
		tokens:   db.Collection(CollectionTokenXacThuc),
	}
}

func (r *Repository) EnsureIndexes(ctx context.Context) error {
	if _, err := r.users.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetName("email_1").SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "googleId", Value: 1}},
			Options: options.Index().SetName("googleId_1").SetUnique(true).SetPartialFilterExpression(bson.M{"googleId": bson.M{"$type": "string"}}),
		},
		{
			Keys:    bson.D{{Key: "vaiTro", Value: 1}, {Key: "biKhoa", Value: 1}},
			Options: options.Index().SetName("vaiTro_1_biKhoa_1"),
		},
	}); err != nil {
		return fmt.Errorf("tạo index nguoi_dung: %w", err)
	}
	if _, err := r.sessions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "tokenHash", Value: 1}},
			Options: options.Index().SetName("tokenHash_1").SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "nguoiDungId", Value: 1}, {Key: "daThuHoi", Value: 1}},
			Options: options.Index().SetName("nguoiDungId_1_daThuHoi_1"),
		},
		{
			Keys:    bson.D{{Key: "familyId", Value: 1}},
			Options: options.Index().SetName("familyId_1"),
		},
		{
			Keys:    bson.D{{Key: "hetHan", Value: 1}},
			Options: options.Index().SetName("hetHan_1").SetExpireAfterSeconds(0),
		},
	}); err != nil {
		return fmt.Errorf("tạo index phien: %w", err)
	}
	if _, err := r.tokens.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "tokenHash", Value: 1}},
			Options: options.Index().SetName("tokenHash_1").SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "nguoiDungId", Value: 1}, {Key: "loai", Value: 1}},
			Options: options.Index().SetName("nguoiDungId_1_loai_1"),
		},
		{
			Keys:    bson.D{{Key: "hetHan", Value: 1}},
			Options: options.Index().SetName("hetHan_1").SetExpireAfterSeconds(0),
		},
	}); err != nil {
		return fmt.Errorf("tạo index token_xac_thuc: %w", err)
	}
	return nil
}

func (r *Repository) InsertUser(ctx context.Context, user NguoiDung) error {
	if _, err := r.users.InsertOne(ctx, user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			if strings.Contains(err.Error(), "googleId") {
				return fmt.Errorf("%w: %v", ErrGoogleConflict, err)
			}
			return fmt.Errorf("%w: %v", ErrEmailTaken, err)
		}
		return fmt.Errorf("tạo Người dùng: %w", err)
	}
	return nil
}

func (r *Repository) FindUserByEmail(ctx context.Context, email string) (NguoiDung, error) {
	var user NguoiDung
	err := r.users.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return NguoiDung{}, ErrNotFound
	}
	if err != nil {
		return NguoiDung{}, fmt.Errorf("đọc Người dùng theo email: %w", err)
	}
	return user, nil
}

func (r *Repository) FindUserByGoogleID(ctx context.Context, googleID string) (NguoiDung, error) {
	var user NguoiDung
	err := r.users.FindOne(ctx, bson.M{"googleId": googleID}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return NguoiDung{}, ErrNotFound
	}
	if err != nil {
		return NguoiDung{}, fmt.Errorf("đọc Người dùng theo googleId: %w", err)
	}
	return user, nil
}

func (r *Repository) FindUserByID(ctx context.Context, id bson.ObjectID) (NguoiDung, error) {
	var user NguoiDung
	err := r.users.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return NguoiDung{}, ErrNotFound
	}
	if err != nil {
		return NguoiDung{}, fmt.Errorf("đọc Người dùng theo id: %w", err)
	}
	return user, nil
}

func (r *Repository) UpdateUser(ctx context.Context, id bson.ObjectID, set bson.M, unset bson.M, now time.Time) error {
	if set == nil {
		set = bson.M{}
	}
	set["updatedAt"] = now
	update := bson.M{"$set": set}
	if len(unset) > 0 {
		update["$unset"] = unset
	}
	res, err := r.users.UpdateOne(ctx, bson.M{"_id": id}, update)
	if err != nil {
		return fmt.Errorf("cập nhật Người dùng: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) InsertPhien(ctx context.Context, p Phien) error {
	if _, err := r.sessions.InsertOne(ctx, p); err != nil {
		return fmt.Errorf("tạo phiên: %w", err)
	}
	return nil
}

func (r *Repository) FindPhienByTokenHash(ctx context.Context, tokenHash string) (Phien, error) {
	var p Phien
	err := r.sessions.FindOne(ctx, bson.M{"tokenHash": tokenHash}).Decode(&p)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Phien{}, ErrNotFound
	}
	if err != nil {
		return Phien{}, fmt.Errorf("đọc phiên theo tokenHash: %w", err)
	}
	return p, nil
}

func (r *Repository) FindPhienByID(ctx context.Context, id bson.ObjectID) (Phien, error) {
	var p Phien
	err := r.sessions.FindOne(ctx, bson.M{"_id": id}).Decode(&p)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Phien{}, ErrNotFound
	}
	if err != nil {
		return Phien{}, fmt.Errorf("đọc phiên theo id: %w", err)
	}
	return p, nil
}

func (r *Repository) MarkPhienRotated(ctx context.Context, oldID, successorID bson.ObjectID, now time.Time) (bool, error) {
	res, err := r.sessions.UpdateOne(ctx,
		bson.M{"_id": oldID, "daThuHoi": false, "hetHan": bson.M{"$gt": now}},
		bson.M{"$set": bson.M{
			"daThuHoi":     true,
			"thayTheBoiId": successorID,
			"thuHoiLuc":    now,
			"lanDungCuoi":  now,
			"updatedAt":    now,
		}},
	)
	if err != nil {
		return false, fmt.Errorf("đánh dấu xoay vòng phiên: %w", err)
	}
	return res.MatchedCount > 0, nil
}

func (r *Repository) RevokePhien(ctx context.Context, id bson.ObjectID, now time.Time) error {
	if _, err := r.sessions.UpdateOne(ctx,
		bson.M{"_id": id, "daThuHoi": false},
		bson.M{"$set": bson.M{"daThuHoi": true, "thuHoiLuc": now, "updatedAt": now}},
	); err != nil {
		return fmt.Errorf("thu hồi phiên: %w", err)
	}
	return nil
}

func (r *Repository) RevokeFamily(ctx context.Context, familyID string, now time.Time) error {
	if _, err := r.sessions.UpdateMany(ctx,
		bson.M{"familyId": familyID, "daThuHoi": false},
		bson.M{"$set": bson.M{"daThuHoi": true, "thuHoiLuc": now, "updatedAt": now}},
	); err != nil {
		return fmt.Errorf("thu hồi họ phiên: %w", err)
	}
	return nil
}

func (r *Repository) RevokeAllSessions(ctx context.Context, userID bson.ObjectID, now time.Time) error {
	if _, err := r.sessions.UpdateMany(ctx,
		bson.M{"nguoiDungId": userID, "daThuHoi": false},
		bson.M{"$set": bson.M{"daThuHoi": true, "thuHoiLuc": now, "updatedAt": now}},
	); err != nil {
		return fmt.Errorf("thu hồi mọi phiên: %w", err)
	}
	return nil
}

func (r *Repository) RevokeOtherSessions(ctx context.Context, userID, keepID bson.ObjectID, now time.Time) error {
	if _, err := r.sessions.UpdateMany(ctx,
		bson.M{"nguoiDungId": userID, "_id": bson.M{"$ne": keepID}, "daThuHoi": false},
		bson.M{"$set": bson.M{"daThuHoi": true, "thuHoiLuc": now, "updatedAt": now}},
	); err != nil {
		return fmt.Errorf("thu hồi các phiên khác: %w", err)
	}
	return nil
}

func (r *Repository) TouchPhien(ctx context.Context, id bson.ObjectID, now time.Time) error {
	if _, err := r.sessions.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"lanDungCuoi": now, "updatedAt": now}},
	); err != nil {
		return fmt.Errorf("cập nhật phiên: %w", err)
	}
	return nil
}

func (r *Repository) InsertToken(ctx context.Context, token TokenXacThuc) error {
	if _, err := r.tokens.InsertOne(ctx, token); err != nil {
		return fmt.Errorf("tạo token xác thực: %w", err)
	}
	return nil
}

// ReplaceToken vô hiệu hoá các token chưa dùng cùng loại của Người dùng rồi lưu token mới.
func (r *Repository) ReplaceToken(ctx context.Context, token TokenXacThuc) error {
	return r.db.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := r.InvalidateUnusedTokens(txCtx, token.NguoiDungID, token.Loai); err != nil {
			return err
		}
		return r.InsertToken(txCtx, token)
	})
}

func (r *Repository) InvalidateUnusedTokens(ctx context.Context, userID bson.ObjectID, loai string) error {
	if _, err := r.tokens.DeleteMany(ctx,
		bson.M{"nguoiDungId": userID, "loai": loai, "daDungLuc": bson.M{"$exists": false}},
	); err != nil {
		return fmt.Errorf("vô hiệu hoá token cũ: %w", err)
	}
	return nil
}

func (r *Repository) ConsumeToken(ctx context.Context, loai, tokenHash string, now time.Time) (TokenXacThuc, error) {
	var tok TokenXacThuc
	err := r.tokens.FindOneAndUpdate(ctx,
		bson.M{
			"tokenHash": tokenHash,
			"loai":      loai,
			"daDungLuc": bson.M{"$exists": false},
			"hetHan":    bson.M{"$gt": now},
		},
		bson.M{"$set": bson.M{"daDungLuc": now}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&tok)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return TokenXacThuc{}, ErrTokenInvalid
	}
	if err != nil {
		return TokenXacThuc{}, fmt.Errorf("tiêu thụ token xác thực: %w", err)
	}
	return tok, nil
}
