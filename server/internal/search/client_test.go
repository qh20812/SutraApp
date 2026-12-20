package search_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sutraapp/server/internal/search"
)

func TestSearchTimeoutMapsToErrSearchUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(500 * time.Millisecond):
		case <-r.Context().Done():
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client, err := search.NewClient(search.Config{
		URL:       srv.URL,
		MasterKey: "test-key",
		IndexName: "idx",
		Timeout:   60 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient lỗi: %v", err)
	}

	start := time.Now()
	resp, err := client.Search(context.Background(), "kinh pháp hoa", nil)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatalf("Search phải timeout, nhận response=%+v", resp)
	}
	if !errors.Is(err, search.ErrSearchUnavailable) {
		t.Fatalf("err = %v, muốn ErrSearchUnavailable", err)
	}
	if elapsed > 400*time.Millisecond {
		t.Fatalf("timeout query mất %v, quá chậm (DisableRetries/timeout không hoạt động?)", elapsed)
	}
}

func TestSearchHTTPErrorMapsToErrSearchUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"message":"meili đang tắt","code":"service_unavailable"}`))
	}))
	defer srv.Close()

	client, err := search.NewClient(search.Config{URL: srv.URL, MasterKey: "k", IndexName: "idx", Timeout: time.Second})
	if err != nil {
		t.Fatalf("NewClient lỗi: %v", err)
	}
	if _, err := client.Search(context.Background(), "x", nil); !errors.Is(err, search.ErrSearchUnavailable) {
		t.Fatalf("err = %v, muốn ErrSearchUnavailable", err)
	}
}

func TestSearchSuccessAndRequestShape(t *testing.T) {
	var gotPath, gotAuth, gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"hits":[],"estimatedTotalHits":0,"query":"x","limit":20,"offset":0,"processingTimeMs":1}`))
	}))
	defer srv.Close()

	client, err := search.NewClient(search.Config{URL: srv.URL, MasterKey: "master-key", IndexName: "sutraapp", Timeout: time.Second})
	if err != nil {
		t.Fatalf("NewClient lỗi: %v", err)
	}
	resp, err := client.Search(context.Background(), "x", nil)
	if err != nil {
		t.Fatalf("Search lỗi: %v", err)
	}
	if resp == nil || resp.EstimatedTotalHits != 0 {
		t.Fatalf("response sai: %+v", resp)
	}
	if gotPath != "/indexes/sutraapp/search" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotAuth != "Bearer master-key" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q, muốn POST", gotMethod)
	}
}
