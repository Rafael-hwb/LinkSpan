package amap

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RemoteURL 是高德 Web 服务 IP 定位地址，与原项目 ShortLinkConstant.AMAP_REMOTE_URL 一致。
const RemoteURL = "https://restapi.amap.com/v3/ip"

const unknownProvince = "[]"

// Location 是一次成功（infocode=10000）的解析结果。Unknown 表示应按「未知」入库。
type Location struct {
	Province string
	City     string
	Adcode   string
	Unknown  bool
}

type Client struct {
	key     string
	baseURL string
	http    *http.Client
}

func NewClient(key string, timeout time.Duration) *Client {
	return &Client{
		key:     strings.TrimSpace(key),
		baseURL: RemoteURL,
		http:    &http.Client{Timeout: timeout},
	}
}

// NewClientWithBaseURL 仅供单测指向 httptest.Server，生产代码走 NewClient。
func NewClientWithBaseURL(key, baseURL string, timeout time.Duration) *Client {
	c := NewClient(key, timeout)
	c.baseURL = baseURL
	return c
}

func (c *Client) Locate(ctx context.Context, ip string) (Location, error) {
	var zero Location
	if c == nil || c.key == "" {
		return zero, fmt.Errorf("未配置高德 Key")
	}
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return zero, fmt.Errorf("IP 为空")
	}

	endpoint, err := url.Parse(c.baseURL)
	if err != nil {
		return zero, fmt.Errorf("高德 IP 定位地址无效")
	}
	query := endpoint.Query()
	query.Set("key", c.key)
	query.Set("ip", ip)
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return zero, fmt.Errorf("创建高德请求失败: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return zero, fmt.Errorf("调用高德 IP 定位失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return zero, fmt.Errorf("读取高德响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return zero, fmt.Errorf("高德 IP 定位 HTTP %d", resp.StatusCode)
	}

	var parsed struct {
		Status   string          `json:"status"`
		Info     string          `json:"info"`
		Infocode string          `json:"infocode"`
		Province json.RawMessage `json:"province"`
		City     json.RawMessage `json:"city"`
		Adcode   json.RawMessage `json:"adcode"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return zero, fmt.Errorf("解析高德响应失败: %w", err)
	}
	if parsed.Infocode != "10000" {
		return zero, fmt.Errorf("高德 IP 定位未成功 info=%s infocode=%s", parsed.Info, parsed.Infocode)
	}

	province := flexString(parsed.Province)
	city := flexString(parsed.City)
	adcode := flexString(parsed.Adcode)
	unknown := province == "" || province == unknownProvince
	return Location{Province: province, City: city, Adcode: adcode, Unknown: unknown}, nil
}

func flexString(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" || s == "[]" {
		return ""
	}
	if strings.HasPrefix(s, "\"") {
		var out string
		if err := json.Unmarshal(raw, &out); err != nil {
			return ""
		}
		return strings.TrimSpace(out)
	}
	return ""
}
