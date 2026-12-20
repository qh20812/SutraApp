package testutil

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"sutraapp/server/internal/database"
	"sutraapp/server/internal/ids"
)

const DefaultTestMongoURI = "mongodb://127.0.0.1:27018/sutraapp_test?replicaSet=rs0&directConnection=true"

// TestMongoURI trả URI MongoDB test từ env hoặc mặc định docker-compose.test.yml.
func TestMongoURI() string {
	if v := os.Getenv("TEST_MONGO_URI"); v != "" {
		return v
	}
	return DefaultTestMongoURI
}

// NewTestDB mở kết nối tới replica set thật với database cô lập theo test,
// ping để chắc chắn PRIMARY sẵn sàng và tự drop database khi test kết thúc.
func NewTestDB(t testing.TB) *database.DB {
	t.Helper()

	uid, err := ids.NewULID()
	if err != nil {
		t.Fatalf("không sinh được tên database test: %v", err)
	}
	dbName := "sutraapp_test_" + strings.ToLower(uid)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, TestMongoURI(), dbName)
	if err != nil {
		t.Fatalf("không kết nối được MongoDB test (%s): %v", TestMongoURI(), err)
	}
	if err := db.Ping(ctx); err != nil {
		_ = db.Disconnect(ctx)
		t.Fatalf("ping MongoDB replica set thất bại: %v", err)
	}

	t.Cleanup(func() {
		dropCtx, dropCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer dropCancel()
		_ = db.DropDatabase(dropCtx)
		_ = db.Disconnect(dropCtx)
	})

	return db
}

// CleanCollection xoá toàn bộ document của một collection (gọi trực tiếp giữa các bước kiểm thử).
func CleanCollection(t testing.TB, ctx context.Context, db *database.DB, name string) {
	t.Helper()
	if _, err := db.Collection(name).DeleteMany(ctx, map[string]any{}); err != nil {
		t.Fatalf("clean collection %s thất bại: %v", name, err)
	}
}

// ResetCollections xoá toàn bộ document trong một transaction (dùng làm reset giữa các test).
func ResetCollections(t testing.TB, ctx context.Context, db *database.DB, names ...string) {
	t.Helper()
	if err := db.WithTransaction(ctx, func(txCtx context.Context) error {
		for _, name := range names {
			if _, err := db.Collection(name).DeleteMany(txCtx, map[string]any{}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("reset collections thất bại: %v", err)
	}
}
