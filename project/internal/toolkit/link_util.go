package toolkit

import (
	"net"
	"net/http"
	"strings"
	"time"
)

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

// ActualIP 对照原版 Java LinkUtil.getActualIp 优先级提取客户端 IP，
// 仅用于课程统计：头不可信时可被客户端伪造；Go RemoteAddr 会剥离端口号。
func ActualIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	headers := []string{
		"X-Forwarded-For",
		"Proxy-Client-IP",
		"WL-Proxy-Client-IP",
		"HTTP_CLIENT_IP",
		"HTTP_X_FORWARDED_FOR",
	}
	for _, h := range headers {
		if ip := strings.TrimSpace(r.Header.Get(h)); !isInvalidIP(ip) {
			return ip
		}
	}
	remote := strings.TrimSpace(r.RemoteAddr)
	if remote == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(remote); err == nil {
		return host
	}
	return remote
}

func isInvalidIP(ip string) bool {
	return ip == "" || strings.EqualFold(ip, "unknown")
}
