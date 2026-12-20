package search

import (
	"context"
	"errors"
	"fmt"

	"github.com/meilisearch/meilisearch-go"
)

// EnsureIndex tạo index nếu chưa có (primary key `id`) và cập nhật DefaultSettings idempotent,
// chờ task Meilisearch xong.
func (c *Client) EnsureIndex(ctx context.Context) error {
	if _, err := c.svc.GetIndex(ctx, c.cfg.IndexName); err != nil {
		var meiliErr *meilisearch.Error
		if errors.As(err, &meiliErr) && meiliErr.HasCode(meilisearch.APIErrCodeIndexNotFound) {
			task, createErr := c.svc.CreateIndex(ctx, &meilisearch.IndexConfig{
				Uid:        c.cfg.IndexName,
				PrimaryKey: "id",
			})
			if createErr != nil {
				return fmt.Errorf("search: tạo index %s: %w", c.cfg.IndexName, c.mapError(createErr))
			}
			if waitErr := c.waitTask(ctx, task.TaskUID); waitErr != nil {
				return waitErr
			}
		} else {
			return fmt.Errorf("search: kiểm tra index %s: %w", c.cfg.IndexName, c.mapError(err))
		}
	}

	task, err := c.Index().UpdateSettings(ctx, DefaultSettings())
	if err != nil {
		return fmt.Errorf("search: cập nhật settings index %s: %w", c.cfg.IndexName, c.mapError(err))
	}
	if err := c.waitTask(ctx, task.TaskUID); err != nil {
		return fmt.Errorf("search: chờ settings index %s: %w", c.cfg.IndexName, err)
	}
	return nil
}
