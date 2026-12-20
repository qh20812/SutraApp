package search

import (
	"fmt"
	"time"

	"github.com/meilisearch/meilisearch-go"
)

// DefaultSettings trả settings một index `sutraapp` theo ADR 0002/0008 và research R-01:
// chuẩn hoá dấu do Charabia của Meili đảm nhiệm, distinct theo parentId.
func DefaultSettings() *meilisearch.Settings {
	distinct := "parentId"
	return &meilisearch.Settings{
		RankingRules:         []string{"words", "typo", "proximity", "attribute", "sort", "exactness"},
		SearchableAttributes: []string{"title", "context", "content"},
		FilterableAttributes: []string{"type", "hePhai", "tag", "tags", "chuDe", "loaiChu", "parentId", "boId", "nhomKinhId"},
		DistinctAttribute:    &distinct,
		StopWords:            []string{},
		Synonyms:             map[string][]string{},
	}
}

// Config cấu hình client Meilisearch.
type Config struct {
	URL       string
	MasterKey string
	IndexName string
	Timeout   time.Duration
}

func (c Config) normalized() Config {
	if c.Timeout <= 0 {
		c.Timeout = 1500 * time.Millisecond
	}
	if c.IndexName == "" {
		c.IndexName = "sutraapp"
	}
	return c
}

func validateConfig(cfg Config) error {
	if cfg.URL == "" {
		return fmt.Errorf("search: thiếu MEILI_URL")
	}
	if cfg.IndexName == "" {
		return fmt.Errorf("search: thiếu tên index")
	}
	return nil
}
