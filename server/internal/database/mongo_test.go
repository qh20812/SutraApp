//go:build integration

package database_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/database"
	"sutraapp/server/test/testutil"
)

func TestConnectPingAndCollections(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.Ping(ctx); err != nil {
		t.Fatalf("Ping() lỗi: %v", err)
	}

	// Replica set phải chạy ở chế độ PRIMARY và hỗ trợ transaction.
	hello, err := db.Database.RunCommand(ctx, bson.D{{Key: "hello", Value: 1}}).Raw()
	if err != nil {
		t.Fatalf("hello lỗi: %v", err)
	}
	primary, ok := bson.Raw(hello).Lookup("isWritablePrimary").BooleanOK()
	if !ok || !primary {
		t.Fatalf("MongoDB test không phải PRIMARY: %s", string(hello))
	}

	coll := db.Collection("probe")
	if _, err := coll.InsertOne(ctx, bson.M{"_id": "a", "v": 1}); err != nil {
		t.Fatalf("InsertOne lỗi: %v", err)
	}
	var got struct {
		ID string `bson:"_id"`
		V  int    `bson:"v"`
	}
	if err := coll.FindOne(ctx, bson.M{"_id": "a"}).Decode(&got); err != nil {
		t.Fatalf("FindOne lỗi: %v", err)
	}
	if got.V != 1 {
		t.Fatalf("v = %d, muốn 1", got.V)
	}
}

func TestWithTransactionCommitAndRollback(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	coll := db.Collection("tx_probe")

	err := db.WithTransaction(ctx, func(txCtx context.Context) error {
		if _, err := coll.InsertOne(txCtx, bson.M{"_id": "commit", "v": 1}); err != nil {
			return err
		}
		if _, err := coll.InsertOne(txCtx, bson.M{"_id": "commit-2", "v": 2}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatalf("transaction commit lỗi: %v", err)
	}

	// Đọc thấy đủ bản ghi đã commit.
	count, err := coll.CountDocuments(ctx, bson.M{})
	if err != nil || count != 2 {
		t.Fatalf("sau commit count = %d, err = %v; muốn 2", count, err)
	}

	// Rollback: trả lỗi nghiệp vụ sau khi ghi → không bản ghi nào xuất hiện.
	sentinel := errors.New("rollback")
	err = db.WithTransaction(ctx, func(txCtx context.Context) error {
		if _, err := coll.InsertOne(txCtx, bson.M{"_id": "rolled-back", "v": 3}); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("WithTransaction() err = %v, muốn %v", err, sentinel)
	}
	if n, err := coll.CountDocuments(ctx, bson.M{"_id": "rolled-back"}); err != nil || n != 0 {
		t.Fatalf("bản ghi rollback vẫn tồn tại: count=%d err=%v", n, err)
	}
}

func TestResetCollectionsCleansAll(t *testing.T) {
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	for _, name := range []string{"sutraapp_test_a", "sutraapp_test_b"} {
		if _, err := db.Collection(name).InsertOne(ctx, bson.M{"v": 1}); err != nil {
			t.Fatalf("seed %s lỗi: %v", name, err)
		}
	}

	testutil.ResetCollections(t, ctx, db, "sutraapp_test_a", "sutraapp_test_b")

	for _, name := range []string{"sutraapp_test_a", "sutraapp_test_b"} {
		if n, err := db.Collection(name).CountDocuments(ctx, bson.M{}); err != nil || n != 0 {
			t.Fatalf("collection %s chưa được reset: count=%d err=%v", name, n, err)
		}
	}

	// CleanCollection cũng xoá sạch một collection riêng lẻ.
	if _, err := db.Collection("sutraapp_test_a").InsertOne(ctx, bson.M{"v": 2}); err != nil {
		t.Fatalf("seed lại lỗi: %v", err)
	}
	testutil.CleanCollection(t, ctx, db, "sutraapp_test_a")
	if n, _ := db.Collection("sutraapp_test_a").CountDocuments(ctx, bson.M{}); n != 0 {
		t.Fatalf("CleanCollection chưa xoá sạch: count=%d", n)
	}
}

func TestConnectFailsFastForInvalidURI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	db, err := database.Connect(ctx, "mongodb://127.0.0.1:1/?serverSelectionTimeoutMS=300", "sutraapp_test")
	if err == nil {
		_ = db.Disconnect(ctx)
		t.Fatal("Connect() phải ping và trả lỗi khi MongoDB không sẵn sàng")
	}
}
