package content

import (
	"context"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"sutraapp/server/internal/ids"
)

func filterWithExclude(base bson.M, excludeID *bson.ObjectID) bson.M {
	out := make(bson.M, len(base)+1)
	for k, v := range base {
		out[k] = v
	}
	if excludeID != nil {
		out["_id"] = bson.M{"$ne": *excludeID}
	}
	return out
}

func slugExists(ctx context.Context, coll *mongo.Collection, slug string, baseFilter bson.M, excludeID *bson.ObjectID) (bool, error) {
	filter := filterWithExclude(baseFilter, excludeID)
	filter["slug"] = slug
	n, err := coll.CountDocuments(ctx, filter, nil)
	if err != nil {
		return false, fmt.Errorf("kiểm tra slug: %w", err)
	}
	return n > 0, nil
}

func withSlugSuffix(base string, n int) string {
	suffix := fmt.Sprintf("-%d", n)
	maxBase := ids.MaxSlugLen - len(suffix)
	if maxBase < 1 {
		return suffix
	}
	if len(base) > maxBase {
		base = strings.TrimRight(base[:maxBase], "-")
	}
	return base + suffix
}

// resolveSlug xử lý slug: rỗng → tự sinh từ tên (create) hoặc giữ slug cũ (update);
// Admin nhập tay → validate; trùng thì ErrSlugTaken.
func resolveSlug(ctx context.Context, coll *mongo.Collection, rawSlug, ten string, baseFilter bson.M, existingSlug string, excludeID *bson.ObjectID) (string, error) {
	raw := strings.TrimSpace(rawSlug)
	if raw == "" {
		if existingSlug != "" {
			return existingSlug, nil
		}
		base := ids.Slugify(ten)
		if base == "" {
			return "", validationErr("slug", "INVALID_SLUG", "Không thể sinh slug từ tên; hãy nhập slug.")
		}
		unique := base
		for n := 2; ; n++ {
			exists, err := slugExists(ctx, coll, unique, baseFilter, nil)
			if err != nil {
				return "", err
			}
			if !exists {
				return unique, nil
			}
			unique = withSlugSuffix(base, n)
		}
	}
	if !ids.IsValidSlug(raw) {
		return "", validationErr("slug", "INVALID_SLUG", "Slug chỉ gồm chữ thường không dấu, số và dấu gạch ngang, tối đa 100 ký tự.")
	}
	exists, err := slugExists(ctx, coll, raw, baseFilter, excludeID)
	if err != nil {
		return "", err
	}
	if exists {
		return "", fmt.Errorf("%w: %s", ErrSlugTaken, raw)
	}
	return raw, nil
}
