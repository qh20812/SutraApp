package ai_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"sutraapp/server/internal/ai"
	"sutraapp/server/internal/httpapi"
)

func TestMockProviderGenerateDeterministic(t *testing.T) {
	var provider ai.AIProvider = ai.NewMockProvider()
	req := ai.GenerateRequest{
		System: "Chỉ trả lời dựa trên nội dung Xuất bản.",
		Messages: []ai.ChatMessage{
			{Role: "user", Content: "Kinh Pháp Hoa nói về điều gì?"},
		},
		Temperature: 0.2,
		MaxTokens:   256,
	}

	resp1, err := provider.Generate(context.Background(), req)
	if err != nil {
		t.Fatalf("Generate lỗi: %v", err)
	}
	resp2, err := provider.Generate(context.Background(), req)
	if err != nil {
		t.Fatalf("Generate lần 2 lỗi: %v", err)
	}
	if !reflect.DeepEqual(resp1, resp2) {
		t.Fatalf("MockProvider không deterministic:\n%+v\n%+v", resp1, resp2)
	}
	if strings.TrimSpace(resp1.Text) == "" {
		t.Fatal("Generate phải trả Text cố định không rỗng")
	}
	if resp1.Model == "" {
		t.Fatal("Generate phải trả Model")
	}
	if resp1.Usage.OutputTokens <= 0 {
		t.Fatalf("Usage.OutputTokens = %d, muốn > 0", resp1.Usage.OutputTokens)
	}
}

func TestMockProviderEmbedDeterministic(t *testing.T) {
	var provider ai.AIProvider = ai.NewMockProvider()
	req := ai.EmbedRequest{Inputs: []string{"Phẩm Phổ Môn", "Bát Nhã Tâm Kinh"}, Model: "mock-embed"}

	resp1, err := provider.Embed(context.Background(), req)
	if err != nil {
		t.Fatalf("Embed lỗi: %v", err)
	}
	resp2, err := provider.Embed(context.Background(), req)
	if err != nil {
		t.Fatalf("Embed lần 2 lỗi: %v", err)
	}
	if !reflect.DeepEqual(resp1, resp2) {
		t.Fatalf("Embed không deterministic:\n%+v\n%+v", resp1, resp2)
	}
	if len(resp1.Vectors) != 2 {
		t.Fatalf("len(Vectors) = %d, muốn 2", len(resp1.Vectors))
	}
	if len(resp1.Vectors[0]) == 0 || len(resp1.Vectors[0]) != len(resp1.Vectors[1]) {
		t.Fatalf("vector chiều dài sai: %d / %d", len(resp1.Vectors[0]), len(resp1.Vectors[1]))
	}
	if reflect.DeepEqual(resp1.Vectors[0], resp1.Vectors[1]) {
		t.Fatal("hai input khác nhau phải cho vector khác nhau")
	}
	if resp1.Model == "" {
		t.Fatal("Embed phải trả Model")
	}

	empty, err := provider.Embed(context.Background(), ai.EmbedRequest{})
	if err != nil || len(empty.Vectors) != 0 {
		t.Fatalf("Embed input rỗng: vectors=%d err=%v", len(empty.Vectors), err)
	}
}

func TestNoEmbeddingRouteOrCollectionInMVP(t *testing.T) {
	router := httpapi.NewRouter()
	for _, route := range router.Routes() {
		p := strings.ToLower(route.Path)
		for _, forbidden := range []string{"hoi-dap", "embedding", "/ai", "chat"} {
			if strings.Contains(p, forbidden) {
				t.Errorf("MVP không được đăng ký route AI/embedding: %s %s", route.Method, route.Path)
			}
		}
	}

	// Không có mã tạo collection/worker embedding trong server/ (ngoài file test).
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("không xác định được đường dẫn test")
	}
	serverRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile))) // server/
	for _, dir := range []string{filepath.Join(serverRoot, "internal"), filepath.Join(serverRoot, "cmd")} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			data, readErr := os.ReadFile(p)
			if readErr != nil {
				return readErr
			}
			for _, forbidden := range []string{"doan_embedding", "LoaiEmbedding"} {
				if strings.Contains(string(data), forbidden) {
					t.Errorf("%s chứa mã embedding ngoài phạm vi MVP: %s", p, forbidden)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("quét mã nguồn lỗi: %v", err)
		}
	}
}
