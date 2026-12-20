package search

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/meilisearch/meilisearch-go"
)

// Client bọc meilisearch-go v0.37.0 với timeout ngắn, DisableRetries cho truy vấn tương tác
// và ánh xạ lỗi về ErrSearchUnavailable.
type Client struct {
	cfg Config
	svc meilisearch.ServiceManager
}

func NewClient(cfg Config) (*Client, error) {
	cfg = cfg.normalized()
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	httpTimeout := cfg.Timeout
	if httpTimeout < 10*time.Second {
		httpTimeout = 10 * time.Second
	}
	httpClient := &http.Client{Timeout: httpTimeout}
	svc := meilisearch.New(
		cfg.URL,
		meilisearch.WithAPIKey(cfg.MasterKey),
		meilisearch.WithCustomClient(httpClient),
		meilisearch.DisableRetries(),
	)
	return &Client{cfg: cfg, svc: svc}, nil
}

func (c *Client) Config() Config                      { return c.cfg }
func (c *Client) Service() meilisearch.ServiceManager { return c.svc }
func (c *Client) Index() meilisearch.IndexManager     { return c.svc.Index(c.cfg.IndexName) }

func (c *Client) mapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrSearchUnavailable) {
		return err
	}
	return fmt.Errorf("%w: %v", ErrSearchUnavailable, err)
}

// Search gọi Meilisearch với timeout tương tác ngắn (cấu hình, mặc định 1.5s) và map lỗi.
func (c *Client) Search(ctx context.Context, query string, req *meilisearch.SearchRequest) (*meilisearch.SearchResponse, error) {
	if req == nil {
		req = &meilisearch.SearchRequest{}
	}
	searchCtx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	resp, err := c.Index().Search(searchCtx, query, req)
	if err != nil {
		return nil, c.mapError(err)
	}
	return resp, nil
}

func (c *Client) waitTask(ctx context.Context, taskUID int64) error {
	task, err := c.svc.WaitForTask(ctx, taskUID, 10*time.Millisecond)
	if err != nil {
		return c.mapError(err)
	}
	if task.Status != meilisearch.TaskStatusSucceeded {
		return fmt.Errorf("%w: task %d trạng thái %s", ErrSearchUnavailable, taskUID, task.Status)
	}
	return nil
}

// AddDocuments thêm/cập nhật tài liệu và chờ task xong.
func (c *Client) AddDocuments(ctx context.Context, docs any) error {
	task, err := c.Index().AddDocuments(ctx, docs, nil)
	if err != nil {
		return c.mapError(err)
	}
	return c.waitTask(ctx, task.TaskUID)
}

// DeleteDocuments xoá tài liệu theo danh sách id và chờ task xong.
func (c *Client) DeleteDocuments(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	task, err := c.Index().DeleteDocuments(ctx, ids, nil)
	if err != nil {
		return c.mapError(err)
	}
	return c.waitTask(ctx, task.TaskUID)
}

// DeleteDocumentsByFilter xoá tài liệu theo bộ lọc Meilisearch và chờ task xong.
func (c *Client) DeleteDocumentsByFilter(ctx context.Context, filter any) error {
	task, err := c.Index().DeleteDocumentsByFilter(ctx, filter, nil)
	if err != nil {
		return c.mapError(err)
	}
	return c.waitTask(ctx, task.TaskUID)
}

// ListDocumentIDsByParent liệt kê toàn bộ id document hiện có của một parentId trong index.
func (c *Client) ListDocumentIDsByParent(ctx context.Context, parentID string) ([]string, error) {
	const pageLimit int64 = 1000
	var ids []string
	var offset int64
	for {
		var res meilisearch.DocumentsResult
		query := &meilisearch.DocumentsQuery{
			Offset: offset,
			Limit:  pageLimit,
			Filter: ParentFilter(parentID),
			Fields: []string{"id"},
		}
		if err := c.Index().GetDocuments(ctx, query, &res); err != nil {
			return nil, c.mapError(err)
		}
		for _, hit := range res.Results {
			var doc struct {
				ID string `json:"id"`
			}
			if err := hit.DecodeInto(&doc); err != nil {
				return nil, fmt.Errorf("%w: decode id document: %v", ErrSearchUnavailable, err)
			}
			if doc.ID != "" {
				ids = append(ids, doc.ID)
			}
		}
		offset += int64(len(res.Results))
		if len(res.Results) == 0 || offset >= res.Total {
			break
		}
	}
	return ids, nil
}

// DeleteIndex xoá index (chủ yếu dọn dẹp test/rebuild).
func (c *Client) DeleteIndex(ctx context.Context, uid string) error {
	task, err := c.svc.DeleteIndex(ctx, uid)
	if err != nil {
		return c.mapError(err)
	}
	return c.waitTask(ctx, task.TaskUID)
}
