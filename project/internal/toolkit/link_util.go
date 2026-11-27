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

// OS 对照原版 Java LinkUtil.getOs 的子串顺序判断操作系统。
// 常见移动 UA 会被误判：Android 含 linux，结果是 Linux；iPhone/iPad 含 mac，结果是 Mac OS。
// 空或全空白返回 Unknown，避免 Java 首版在 User-Agent 缺失时 NPE。
func OS(userAgent string) string {
	ua := strings.ToLower(userAgent)
	switch {
	case strings.Contains(ua, "windows"):
		return "Windows"
	case strings.Contains(ua, "mac"):
		return "Mac OS"
	case strings.Contains(ua, "linux"):
		return "Linux"
	case strings.Contains(ua, "android"):
		return "Android"
	case strings.Contains(ua, "iphone"), strings.Contains(ua, "ipad"):
		return "iOS"
	default:
		return "Unknown"
	}
}

// Browser 对照原版 Java LinkUtil.getBrowser 的子串顺序判断浏览器。
// Edge 必须排在 Chrome 前面，否则同时含 Edg/ 与 Chrome/ 的 UA 会被记成 Google Chrome。
// 现代 Opera（OPR/ + Chrome/）和 iOS 上的 Chrome（CriOS）会按首版规则被误判，不要自行改顺序。
// 空或全空白返回 Unknown，避免 Java 首版在 User-Agent 缺失时 NPE。
func Browser(userAgent string) string {
	ua := strings.ToLower(userAgent)
	switch {
	case strings.Contains(ua, "edg"):
		return "Microsoft Edge"
	case strings.Contains(ua, "chrome"):
		return "Google Chrome"
	case strings.Contains(ua, "firefox"):
		return "Mozilla Firefox"
	case strings.Contains(ua, "safari"):
		return "Apple Safari"
	case strings.Contains(ua, "opera"):
		return "Opera"
	case strings.Contains(ua, "msie"), strings.Contains(ua, "trident"):
		return "Internet Explorer"
	default:
		return "Unknown"
	}
}
