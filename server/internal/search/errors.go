package search

import "errors"

// ErrSearchUnavailable bao mọi lỗi timeout/kết nối/5xx khi gọi Meilisearch để tầng API
// trả 503 SEARCH_UNAVAILABLE thân thiện, không làm gián đoạn phần đọc.
var ErrSearchUnavailable = errors.New("tìm kiếm tạm thời không khả dụng")
