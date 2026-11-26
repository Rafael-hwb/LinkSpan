package toolkit

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestActualIP(t *testing.T) {
	tests := []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		want       string
	}{
		{
			name:       "x-forwarded-for takes precedence without comma split",
			headers:    map[string]string{"X-Forwarded-For": "203.0.113.10, 10.0.0.1", "Proxy-Client-IP": "198.51.100.2"},
			remoteAddr: "127.0.0.1:54321",
			want:       "203.0.113.10, 10.0.0.1",
		},
		{
			name:       "unknown header falls through in order",
			headers:    map[string]string{"X-Forwarded-For": "UnKnOwN", "Proxy-Client-IP": "", "WL-Proxy-Client-IP": "198.51.100.3"},
			remoteAddr: "127.0.0.1:54321",
			want:       "198.51.100.3",
		},
		{
			name:       "http_x_forwarded_for before remoteAddr",
			headers:    map[string]string{"HTTP_X_FORWARDED_FOR": "198.51.100.4"},
			remoteAddr: "127.0.0.1:54321",
			want:       "198.51.100.4",
		},
		{
			name:       "ipv4 remoteAddr strips port",
			remoteAddr: "127.0.0.1:54321",
			want:       "127.0.0.1",
		},
		{
			name:       "ipv6 remoteAddr strips port",
			remoteAddr: "[::1]:54321",
			want:       "::1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://localhost:8002/abcd1234", nil)
			req.RemoteAddr = tt.remoteAddr
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			if got := ActualIP(req); got != tt.want {
				t.Fatalf("ActualIP() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOS(t *testing.T) {
	tests := []struct {
		name      string
		userAgent string
		want      string
	}{
		{
			name:      "windows chrome",
			userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			want:      "Windows",
		},
		{
			name:      "macos chrome",
			userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			want:      "Mac OS",
		},
		{
			name:      "linux desktop without android",
			userAgent: "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			want:      "Linux",
		},
		{
			name:      "android matches linux first",
			userAgent: "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
			want:      "Linux",
		},
		{
			name:      "iphone matches mac first",
			userAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
			want:      "Mac OS",
		},
		{
			name:      "ipad matches mac first",
			userAgent: "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
			want:      "Mac OS",
		},
		{
			name:      "edge on windows is still windows",
			userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0",
			want:      "Windows",
		},
		{
			name:      "case insensitive windows",
			userAgent: "WINDOWS NT 10.0",
			want:      "Windows",
		},
		{
			name:      "empty is unknown",
			userAgent: "",
			want:      "Unknown",
		},
		{
			name:      "blank is unknown",
			userAgent: "   ",
			want:      "Unknown",
		},
		{
			name:      "unrecognized is unknown",
			userAgent: "curl/8.4.0",
			want:      "Unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OS(tt.userAgent); got != tt.want {
				t.Fatalf("OS() = %q, want %q", got, tt.want)
			}
		})
	}
}
