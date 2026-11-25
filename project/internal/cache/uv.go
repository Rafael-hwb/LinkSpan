package cache

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

const uvStatsKeyPrefix = "short-link:stats:uv:"

type ShortLinkUVCache struct {
	client *redis.Client
}

func NewShortLinkUVCache(client *redis.Client) *ShortLinkUVCache {
	return &ShortLinkUVCache{client: client}
}

func uvStatsKey(fullShortURL string) string {
	return uvStatsKeyPrefix + fullShortURL
}

// Add 把访客标识加入这条短链的终身 UV 集合，返回是否为新成员。首版不加 TTL。
func (c *ShortLinkUVCache) Add(ctx context.Context, fullShortURL, uv string) (bool, error) {
	added, err := c.client.SAdd(ctx, uvStatsKey(fullShortURL), uv).Result()
	if err != nil {
		return false, fmt.Errorf("记录短链接访客标识失败: %w", err)
	}
	return added > 0, nil
}
