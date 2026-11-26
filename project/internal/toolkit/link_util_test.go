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
