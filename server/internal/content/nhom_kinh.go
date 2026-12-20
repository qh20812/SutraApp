package content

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

const CollectionNhomKinh = "nhom_kinh"

type NhomKinh struct {
	ID        bson.ObjectID   `bson:"_id,omitempty" json:"id"`
	BoID      bson.ObjectID   `bson:"boId" json:"boId"`
	ChaID     *bson.ObjectID  `bson:"chaId,omitempty" json:"chaId,omitempty"`
	Ten       string          `bson:"ten" json:"ten"`
	Slug      string          `bson:"slug" json:"slug"`
	ToTienIDs []bson.ObjectID `bson:"toTienIds" json:"toTienIds"`
	ThuTu     int             `bson:"thuTu" json:"thuTu"`
	DaXoa     bool            `bson:"daXoa" json:"daXoa"`
	DeletedAt *time.Time      `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt time.Time       `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time       `bson:"updatedAt" json:"updatedAt"`
}

type NhomKinhNode struct {
	NhomKinh
	Children []*NhomKinhNode `json:"children" bson:"children,omitempty"`
}

type NhomKinhInput struct {
	BoID  bson.ObjectID
	ChaID *bson.ObjectID
	Ten   string
	Slug  string
	ThuTu int
}

type NhomKinhService struct {
	db   *database.DB
	coll *mongo.Collection
}

func NewNhomKinhService(db *database.DB) *NhomKinhService {
	return &NhomKinhService{db: db, coll: db.Collection(CollectionNhomKinh)}
}

func (s *NhomKinhService) EnsureIndexes(ctx context.Context) error {
	_, err := s.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "boId", Value: 1}, {Key: "chaId", Value: 1}, {Key: "thuTu", Value: 1}},
			Options: options.Index().
				SetName("boId_1_chaId_1_thuTu_1").
				SetPartialFilterExpression(bson.M{"daXoa": false}),
		},
		{
			Keys: bson.D{{Key: "boId", Value: 1}, {Key: "slug", Value: 1}},
			Options: options.Index().
				SetName("boId_1_slug_1").
				SetUnique(true).
				SetPartialFilterExpression(bson.M{"daXoa": false}),
		},
		{
			Keys: bson.D{{Key: "toTienIds", Value: 1}},
			Options: options.Index().
				SetName("toTienIds_1").
				SetPartialFilterExpression(bson.M{"daXoa": false}),
		},
	})
	if err != nil {
		return fmt.Errorf("tạo index nhom_kinh: %w", err)
	}
	return nil
}

func (s *NhomKinhService) validateBo(ctx context.Context, boID bson.ObjectID) error {
	if boID.IsZero() {
		return validationErr("boId", "REQUIRED", "Thiếu Bộ.")
	}
	var bo Bo
	err := s.db.Collection(CollectionBo).FindOne(ctx, bson.M{"_id": boID, "daXoa": false}).Decode(&bo)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return validationErr("boId", "NOT_FOUND", "Bộ không tồn tại.")
	}
	if err != nil {
		return fmt.Errorf("kiểm tra Bộ: %w", err)
	}
	if bo.MauTrinhBay != MauNamTongKinhRoi {
		return validationErr("boId", "INVALID_TEMPLATE", "Nhóm kinh chỉ dùng cho Bộ Nam tông — Kinh rời.")
	}
	return nil
}

func (s *NhomKinhService) getActive(ctx context.Context, id bson.ObjectID) (NhomKinh, error) {
	var nk NhomKinh
	err := s.coll.FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&nk)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return NhomKinh{}, ErrNotFound
	}
	if err != nil {
		return NhomKinh{}, fmt.Errorf("đọc Nhóm kinh: %w", err)
	}
	return nk, nil
}

func containsID(ids []bson.ObjectID, id bson.ObjectID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func (s *NhomKinhService) Create(ctx context.Context, in NhomKinhInput) (NhomKinh, error) {
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	if in.Ten == "" {
		return NhomKinh{}, validationErr("ten", "REQUIRED", "Tên Nhóm kinh không được để trống.")
	}
	if err := s.validateBo(ctx, in.BoID); err != nil {
		return NhomKinh{}, err
	}
	toTien := make([]bson.ObjectID, 0)
	if in.ChaID != nil {
		parent, err := s.getActive(ctx, *in.ChaID)
		if errors.Is(err, ErrNotFound) {
			return NhomKinh{}, validationErr("chaId", "NOT_FOUND", "Nhóm kinh cha không tồn tại.")
		}
		if err != nil {
			return NhomKinh{}, err
		}
		if parent.BoID != in.BoID {
			return NhomKinh{}, validationErr("chaId", "CROSS_BO", "Nhóm kinh cha phải thuộc cùng Bộ.")
		}
		toTien = append(toTien, parent.ToTienIDs...)
		toTien = append(toTien, parent.ID)
	}
	slug, err := resolveSlug(ctx, s.coll, in.Slug, in.Ten, bson.M{"boId": in.BoID, "daXoa": false}, "", nil)
	if err != nil {
		return NhomKinh{}, err
	}
	now := time.Now().UTC()
	nk := NhomKinh{
		ID:        bson.NewObjectID(),
		BoID:      in.BoID,
		ChaID:     in.ChaID,
		Ten:       in.Ten,
		Slug:      slug,
		ToTienIDs: toTien,
		ThuTu:     in.ThuTu,
		DaXoa:     false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := s.coll.InsertOne(ctx, nk); err != nil {
		return NhomKinh{}, fmt.Errorf("tạo Nhóm kinh: %w", err)
	}
	return nk, nil
}

func (s *NhomKinhService) Get(ctx context.Context, id bson.ObjectID) (NhomKinh, error) {
	return s.getActive(ctx, id)
}

func (s *NhomKinhService) ListByBo(ctx context.Context, boID bson.ObjectID) ([]NhomKinh, error) {
	cur, err := s.coll.Find(ctx, bson.M{"boId": boID, "daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("liệt kê Nhóm kinh: %w", err)
	}
	defer cur.Close(ctx)
	items := make([]NhomKinh, 0)
	if err := cur.All(ctx, &items); err != nil {
		return nil, fmt.Errorf("đọc Nhóm kinh: %w", err)
	}
	return items, nil
}

func (s *NhomKinhService) Tree(ctx context.Context, boID bson.ObjectID) ([]*NhomKinhNode, error) {
	items, err := s.ListByBo(ctx, boID)
	if err != nil {
		return nil, err
	}
	nodes := make(map[bson.ObjectID]*NhomKinhNode, len(items))
	for _, item := range items {
		cp := item
		nodes[item.ID] = &NhomKinhNode{NhomKinh: cp}
	}
	roots := make([]*NhomKinhNode, 0)
	for _, item := range items {
		node := nodes[item.ID]
		if item.ChaID != nil {
			if parent, ok := nodes[*item.ChaID]; ok {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		roots = append(roots, node)
	}
	return roots, nil
}

func (s *NhomKinhService) Breadcrumb(ctx context.Context, id bson.ObjectID) ([]NhomKinh, error) {
	node, err := s.getActive(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]NhomKinh, 0, len(node.ToTienIDs)+1)
	for _, ancestorID := range node.ToTienIDs {
		anc, err := s.getActive(ctx, ancestorID)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, anc)
	}
	out = append(out, node)
	return out, nil
}

func (s *NhomKinhService) Update(ctx context.Context, id bson.ObjectID, in NhomKinhInput) (NhomKinh, error) {
	existing, err := s.getActive(ctx, id)
	if err != nil {
		return NhomKinh{}, err
	}
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	if in.Ten == "" {
		return NhomKinh{}, validationErr("ten", "REQUIRED", "Tên Nhóm kinh không được để trống.")
	}
	if in.BoID.IsZero() {
		in.BoID = existing.BoID
	}
	if in.BoID != existing.BoID {
		return NhomKinh{}, validationErr("boId", "IMMUTABLE", "Không thể chuyển Nhóm kinh sang Bộ khác.")
	}
	if err := s.validateBo(ctx, in.BoID); err != nil {
		return NhomKinh{}, err
	}

	newAncestors := make([]bson.ObjectID, 0)
	if in.ChaID != nil {
		if *in.ChaID == id {
			return NhomKinh{}, validationErr("chaId", "CYCLE", "Nhóm kinh không thể là cha của chính nó.")
		}
		parent, err := s.getActive(ctx, *in.ChaID)
		if errors.Is(err, ErrNotFound) {
			return NhomKinh{}, validationErr("chaId", "NOT_FOUND", "Nhóm kinh cha không tồn tại.")
		}
		if err != nil {
			return NhomKinh{}, err
		}
		if parent.BoID != in.BoID {
			return NhomKinh{}, validationErr("chaId", "CROSS_BO", "Nhóm kinh cha phải thuộc cùng Bộ.")
		}
		if parent.ID == id || containsID(parent.ToTienIDs, id) {
			return NhomKinh{}, validationErr("chaId", "CYCLE", "Không thể chọn nhóm con/cháu làm cha (chu trình).")
		}
		newAncestors = append(newAncestors, parent.ToTienIDs...)
		newAncestors = append(newAncestors, parent.ID)
	}

	slug, err := resolveSlug(ctx, s.coll, in.Slug, in.Ten, bson.M{"boId": in.BoID, "daXoa": false}, existing.Slug, &id)
	if err != nil {
		return NhomKinh{}, err
	}

	// Tìm con cháu (toTienIds chứa id) trước khi cập nhật để tính lại path.
	descCur, err := s.coll.Find(ctx, bson.M{"boId": in.BoID, "toTienIds": id, "daXoa": false})
	if err != nil {
		return NhomKinh{}, fmt.Errorf("tìm nhóm con cháu: %w", err)
	}
	var descendants []NhomKinh
	if err := descCur.All(ctx, &descendants); err != nil {
		descCur.Close(ctx)
		return NhomKinh{}, fmt.Errorf("đọc nhóm con cháu: %w", err)
	}
	descCur.Close(ctx)

	now := time.Now().UTC()
	var updated NhomKinh
	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		err := s.coll.FindOneAndUpdate(txCtx, bson.M{"_id": id, "daXoa": false}, bson.M{
			"$set": bson.M{
				"chaId":     in.ChaID,
				"ten":       in.Ten,
				"slug":      slug,
				"toTienIds": newAncestors,
				"thuTu":     in.ThuTu,
				"updatedAt": now,
			},
		}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&updated)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		newPrefix := make([]bson.ObjectID, 0, len(newAncestors)+1)
		newPrefix = append(newPrefix, newAncestors...)
		newPrefix = append(newPrefix, id)
		for _, d := range descendants {
			idx := -1
			for i, a := range d.ToTienIDs {
				if a == id {
					idx = i
					break
				}
			}
			if idx < 0 {
				continue
			}
			nextPath := make([]bson.ObjectID, 0, len(newPrefix)+len(d.ToTienIDs)-idx-1)
			nextPath = append(nextPath, newPrefix...)
			nextPath = append(nextPath, d.ToTienIDs[idx+1:]...)
			if _, err := s.coll.UpdateOne(txCtx, bson.M{"_id": d.ID, "daXoa": false}, bson.M{
				"$set": bson.M{"toTienIds": nextPath, "updatedAt": now},
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return NhomKinh{}, ErrNotFound
		}
		return NhomKinh{}, fmt.Errorf("cập nhật Nhóm kinh: %w", err)
	}
	return updated, nil
}

func (s *NhomKinhService) Delete(ctx context.Context, id bson.ObjectID) error {
	if _, err := s.getActive(ctx, id); err != nil {
		return err
	}
	children, err := s.coll.CountDocuments(ctx, bson.M{"chaId": id, "daXoa": false}, nil)
	if err != nil {
		return fmt.Errorf("kiểm tra nhóm con: %w", err)
	}
	if children > 0 {
		return fmt.Errorf("%w: Nhóm kinh còn %d nhóm con", ErrInUse, children)
	}
	kinhCount, err := s.db.Collection(CollectionKinh).CountDocuments(ctx, bson.M{"nhomKinhId": id, "daXoa": false}, nil)
	if err != nil {
		return fmt.Errorf("kiểm tra Kinh trong nhóm: %w", err)
	}
	if kinhCount > 0 {
		return fmt.Errorf("%w: Nhóm kinh còn %d Kinh", ErrInUse, kinhCount)
	}
	now := time.Now().UTC()
	res, err := s.coll.UpdateOne(ctx, bson.M{"_id": id, "daXoa": false},
		bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}})
	if err != nil {
		return fmt.Errorf("xoá mềm Nhóm kinh: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}
