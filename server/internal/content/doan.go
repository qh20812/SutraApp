package content

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	LoaiNoiDungKinh   = "Kinh"
	LoaiNoiDungTruyen = "Truyen"

	MaxMucConPerKinh = 500
	MaxDoanPerMucCon = 5000
	MaxDoanChars     = 20000
)

// Doan ánh xạ collection doan; _id là ULID ổn định (anchor #doan-<id>).
type Doan struct {
	ID          string         `bson:"_id" json:"id"`
	LoaiNoiDung string         `bson:"loaiNoiDung" json:"loaiNoiDung"`
	KinhID      *bson.ObjectID `bson:"kinhId,omitempty" json:"kinhId,omitempty"`
	MucConID    *bson.ObjectID `bson:"mucConId,omitempty" json:"mucConId,omitempty"`
	TruyenID    *bson.ObjectID `bson:"truyenId,omitempty" json:"truyenId,omitempty"`
	ThuTu       int            `bson:"thuTu" json:"thuTu"`
	NoiDung     string         `bson:"noiDung" json:"noiDung"`
	DaXoa       bool           `bson:"daXoa" json:"daXoa"`
	DeletedAt   *time.Time     `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt   time.Time      `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time      `bson:"updatedAt" json:"updatedAt"`
}

type DoanInput struct {
	ID      string
	NoiDung string
}
