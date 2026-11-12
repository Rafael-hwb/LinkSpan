package toolkit

import "time"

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