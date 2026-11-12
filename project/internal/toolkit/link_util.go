package toolkit

import "time"

// DefaultCacheValidTime 是永久短链接默认缓存有效时间，默认一个月（2626560000 毫秒，正好 30.4 天）
const DefaultCacheValidTime = 2626560000 * time.Millisecond


func LinkCacheValidTime(validDate *time.Time) time.Duration {
	if validDate == nil {
		return DefaultCacheValidTime
	}
	ttl := time.Until(*validDate)
	if ttl < 0 {
		return -ttl
	}
	return ttl
}