package database

import (
	"context"
	"fmt"
)

// WithTransaction chạy fn trong một transaction MongoDB ngắn (session mặc định,
// driver tự retry transient transaction errors). Lỗi từ fn sẽ rollback và được trả nguyên.
func (d *DB) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if fn == nil {
		return fmt.Errorf("transaction callback rỗng")
	}
	session, err := d.Client.StartSession()
	if err != nil {
		return fmt.Errorf("bắt đầu session: %w", err)
	}
	defer session.EndSession(context.Background())

	_, err = session.WithTransaction(ctx, func(txCtx context.Context) (any, error) {
		return nil, fn(txCtx)
	})
	if err != nil {
		return err
	}
	return nil
}
