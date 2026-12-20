package content

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// MucCon ánh xạ collection muc_con (Phẩm, Tụng phẩm hoặc Toàn văn).
type MucCon struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	KinhID    bson.ObjectID `bson:"kinhId" json:"kinhId"`
	Loai      string        `bson:"loai" json:"loai"`
	Ten       string        `bson:"ten" json:"ten"`
	NhanGhiDe string        `bson:"nhanGhiDe,omitempty" json:"nhanGhiDe,omitempty"`
	Slug      *string       `bson:"slug,omitempty" json:"slug,omitempty"`
	ThuTu     int           `bson:"thuTu" json:"thuTu"`
	DaXoa     bool          `bson:"daXoa" json:"daXoa"`
	DeletedAt *time.Time    `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt" json:"updatedAt"`
}

type MucConInput struct {
	ID        bson.ObjectID
	Loai      string
	Ten       string
	NhanGhiDe string
	Slug      string
	ThuTu     int
	Doan      []DoanInput
}

type MucConDetail struct {
	MucCon
	Doan []Doan `json:"doan"`
}
