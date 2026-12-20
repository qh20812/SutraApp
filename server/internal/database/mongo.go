package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// DB bọc driver MongoDB v2 với database đang dùng.
type DB struct {
	Client   *mongo.Client
	Database *mongo.Database
}

// Connect mở kết nối tới MongoDB, xác nhận replica set PRIMARY sẵn sàng bằng ping.
func Connect(ctx context.Context, uri, dbName string) (*DB, error) {
	if uri == "" {
		return nil, fmt.Errorf("MONGO_URI rỗng")
	}
	if dbName == "" {
		return nil, fmt.Errorf("tên database rỗng")
	}

	opts := options.Client().
		ApplyURI(uri).
		SetServerSelectionTimeout(5 * time.Second).
		SetConnectTimeout(5 * time.Second)

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("tạo MongoDB client: %w", err)
	}

	db := &DB{Client: client, Database: client.Database(dbName)}
	if err := db.Ping(ctx); err != nil {
		disconnectCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = client.Disconnect(disconnectCtx)
		return nil, fmt.Errorf("ping MongoDB: %w", err)
	}
	return db, nil
}

// Ping kiểm tra kết nối (ưu tiên server theo read preference mặc định/PRIMARY).
func (d *DB) Ping(ctx context.Context) error {
	return d.Client.Ping(ctx, nil)
}

// Collection trả về handle collection theo tên.
func (d *DB) Collection(name string) *mongo.Collection {
	return d.Database.Collection(name)
}

// DropDatabase xoá toàn bộ database hiện tại (dùng cho test/khôi phục).
func (d *DB) DropDatabase(ctx context.Context) error {
	return d.Database.Drop(ctx)
}

// Disconnect đóng client và giải phóng pool kết nối.
func (d *DB) Disconnect(ctx context.Context) error {
	if d == nil || d.Client == nil {
		return nil
	}
	return d.Client.Disconnect(ctx)
}
