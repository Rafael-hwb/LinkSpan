package cache

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

const uipStatsKeyPrefix = "short-link:stats:uip:"

type ShortLinkUIPCache struct {
	client *redis.Client
}

func NewShortLinkUIPCache(client *redis.Client) *ShortLinkUIPCache {
	return &ShortLinkUIPCache{client: client}
}

func uipStatsKey(fullShortURL string) string {
	return uipStatsKeyPrefix + fullShortURL
}

// Add 把客户端 IP 加入这条短链的终身 UIP 集合，返回是否为新成员。首版不加 TTL。
func (c *ShortLinkUIPCache) Add(ctx context.Context, fullShortURL, ip string) (bool, error) {
	added, err := c.client.SAdd(ctx, uipStatsKey(fullShortURL), ip).Result()
	if err != nil {
		return false, fmt.Errorf("记录短链接访客IP失败: %w", err)
	}
	return added > 0, nil
}
