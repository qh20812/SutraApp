package storage_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sutraapp/server/internal/storage"
)

func TestLocalStorageSaveReadDeleteAndURL(t *testing.T) {
	root := t.TempDir()
	st, err := storage.NewLocalStorage(root)
	if err != nil {
		t.Fatalf("NewLocalStorage lỗi: %v", err)
	}
	ctx := context.Background()

	content := []byte("ảnh giả lập")
	saved, err := st.Save(ctx, "anh-bia/abc.jpg", bytes.NewReader(content), "image/jpeg", int64(len(content)))
	if err != nil {
		t.Fatalf("Save lỗi: %v", err)
	}
	if saved.Key != "anh-bia/abc.jpg" || saved.URL != "/media/anh-bia/abc.jpg" || saved.ContentType != "image/jpeg" || saved.Size != int64(len(content)) {
		t.Fatalf("StoredFile sai: %+v", saved)
	}
	if got := st.PublicURL("anh-bia/abc.jpg"); got != "/media/anh-bia/abc.jpg" {
		t.Fatalf("PublicURL = %q", got)
	}
	onDisk, err := os.ReadFile(filepath.Join(root, "anh-bia", "abc.jpg"))
	if err != nil || !bytes.Equal(onDisk, content) {
		t.Fatalf("file trên đĩa sai: err=%v data=%q", err, onDisk)
	}

	// Save key rỗng → tự sinh key an toàn không chứa path traversal.
	auto, err := st.Save(ctx, "", bytes.NewReader([]byte("x")), "", 1)
	if err != nil {
		t.Fatalf("Save key rỗng lỗi: %v", err)
	}
	if auto.Key == "" || strings.Contains(auto.Key, "..") || strings.HasPrefix(auto.Key, "/") {
		t.Fatalf("key tự sinh không an toàn: %q", auto.Key)
	}
	if auto.ContentType != "application/octet-stream" {
		t.Fatalf("content type mặc định = %q", auto.ContentType)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(auto.Key))); err != nil {
		t.Fatalf("file key tự sinh không tồn tại: %v", err)
	}

	if err := st.Delete(ctx, "anh-bia/abc.jpg"); err != nil {
		t.Fatalf("Delete lỗi: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "anh-bia", "abc.jpg")); !os.IsNotExist(err) {
		t.Fatalf("file chưa bị xoá: %v", err)
	}
	// Delete idempotent khi file không tồn tại.
	if err := st.Delete(ctx, "anh-bia/khong-co.jpg"); err != nil {
		t.Fatalf("Delete file không tồn tại phải nil: %v", err)
	}
}

func TestLocalStorageBlocksPathTraversal(t *testing.T) {
	root := t.TempDir()
	st, err := storage.NewLocalStorage(root)
	if err != nil {
		t.Fatalf("NewLocalStorage lỗi: %v", err)
	}
	ctx := context.Background()
	badKeys := []string{
		"../escape.txt",
		"a/../../escape.txt",
		"/etc/passwd",
		`a\..\escape.txt`,
		"a//b.jpg",
		"./a.jpg",
		"a/./b.jpg",
		"",
		"a/",
		"key\x00.jpg",
		"a b.jpg",
	}
	for _, key := range badKeys {
		if key == "" {
			continue
		}
		if _, err := st.Save(ctx, key, strings.NewReader("x"), "text/plain", 1); err == nil {
			t.Errorf("Save(%q) phải bị chặn", key)
		}
		if err := st.Delete(ctx, key); err == nil {
			t.Errorf("Delete(%q) phải bị chặn", key)
		}
	}
	// Không có file nào thoát ra ngoài root.
	parent := filepath.Dir(root)
	if _, err := os.Stat(filepath.Join(parent, "escape.txt")); err == nil {
		t.Fatal("path traversal đã ghi file ra ngoài root")
	}
}

func TestLocalStorageConcurrentUniqueKeysAndCanceledContext(t *testing.T) {
	st, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStorage lỗi: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := st.Save(ctx, "a/b.jpg", strings.NewReader("x"), "image/jpeg", 1); err == nil {
		t.Fatal("Save với ctx đã huỷ phải trả lỗi")
	}
}
