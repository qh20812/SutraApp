//go:build integration

package search_test

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"sutraapp/server/internal/ids"
	"sutraapp/server/internal/search"
)

func meiliTestConfig(t *testing.T) (url, key string) {
	t.Helper()
	url = os.Getenv("TEST_MEILI_URL")
	if url == "" {
		url = "http://127.0.0.1:7701"
	}
	key = os.Getenv("TEST_MEILI_MASTER_KEY")
	if key == "" {
		key = "test-master-key-123456"
	}
	return url, key
}

func TestEnsureIndexAndDefaultSettings(t *testing.T) {
	url, key := meiliTestConfig(t)
	uid := strings.ToLower("sutraapp_index_test_" + mustULID(t))

	client, err := search.NewClient(search.Config{
		URL:       url,
		MasterKey: key,
		IndexName: uid,
		Timeout:   2 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient lỗi: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.DeleteIndex(ctx, uid)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := client.EnsureIndex(ctx); err != nil {
		t.Fatalf("EnsureIndex lỗi: %v", err)
	}
	// Idempotent khi gọi lần 2.
	if err := client.EnsureIndex(ctx); err != nil {
		t.Fatalf("EnsureIndex lần 2 lỗi: %v", err)
	}

	settings, err := client.Index().GetSettings(ctx)
	if err != nil {
		t.Fatalf("GetSettings lỗi: %v", err)
	}
	wantSearchable := []string{"title", "context", "content"}
	if !slices.Equal(settings.SearchableAttributes, wantSearchable) {
		t.Errorf("searchableAttributes = %v, muốn %v", settings.SearchableAttributes, wantSearchable)
	}
	if settings.DistinctAttribute == nil || *settings.DistinctAttribute != "parentId" {
		t.Errorf("distinctAttribute = %v, muốn parentId", settings.DistinctAttribute)
	}
	for _, attr := range []string{"type", "hePhai", "tag", "chuDe", "loaiChu", "parentId", "boId", "nhomKinhId"} {
		if !slices.Contains(settings.FilterableAttributes, attr) {
			t.Errorf("filterableAttributes thiếu %q: %v", attr, settings.FilterableAttributes)
		}
	}
	if len(settings.StopWords) != 0 {
		t.Errorf("stopWords = %v, muốn rỗng", settings.StopWords)
	}
	if len(settings.Synonyms) != 0 {
		t.Errorf("synonyms = %v, muốn rỗng", settings.Synonyms)
	}

	// Ghi thử một document có dấu để xác nhận index dùng được ngay.
	docs := []map[string]any{{
		"id": "doan_test", "type": "kinh", "parentId": "kinh_abc", "title": "Kinh Pháp Hoa",
		"content": "Phẩm Phổ Môn", "context": "Đại thừa", "href": "/kinh/phap-hoa#doan_test",
	}}
	if err := client.AddDocuments(ctx, docs); err != nil {
		t.Fatalf("AddDocuments lỗi: %v", err)
	}
	resp, err := client.Search(ctx, "kinh phap hoa", nil)
	if err != nil {
		t.Fatalf("Search lỗi: %v", err)
	}
	if len(resp.Hits) == 0 {
		t.Fatalf("Search không thấy document vừa thêm: %+v", resp)
	}
}

func mustULID(t *testing.T) string {
	t.Helper()
	id, err := ids.NewULID()
	if err != nil {
		t.Fatalf("sinh ULID lỗi: %v", err)
	}
	return id
}
