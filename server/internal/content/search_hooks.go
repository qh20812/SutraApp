package content

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/outbox"
)

// Hành động đồng bộ chỉ mục tìm kiếm trong outbox TimKiem.
const (
	HanhDongUpsert = "Upsert"
	HanhDongDelete = "Delete"
)

// enqueueSearchOutbox ghi một sự kiện đồng bộ tìm kiếm cho nội dung cha.
// Dùng trong cùng transaction với thay đổi nghiệp vụ để worker đọc lại trạng thái chuẩn.
func enqueueSearchOutbox(ctx context.Context, q *outbox.Queue, loaiNoiDung string, noiDungID bson.ObjectID, hanhDong string) error {
	if q == nil || noiDungID.IsZero() {
		return nil
	}
	if hanhDong == "" {
		hanhDong = HanhDongUpsert
	}
	if _, err := q.Enqueue(ctx, outbox.LoaiTimKiem, map[string]any{
		"loaiNoiDung": loaiNoiDung,
		"noiDungId":   noiDungID.Hex(),
		"hanhDong":    hanhDong,
	}); err != nil {
		return fmt.Errorf("enqueue TimKiem %s: %w", loaiNoiDung, err)
	}
	return nil
}
