package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"linkspan/internal/common/convention/errorcode"
	"linkspan/internal/common/convention/exception"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const titleFetchTimeout = 5 * time.Second
const titleUserAgent = "Mozilla/5.0 (compatible; LinkSpan/1.0)"

type UrlTitleService struct {
	client *http.Client
}

func NewUrlTitleService() *UrlTitleService {
	return &UrlTitleService{client: &http.Client{Timeout: titleFetchTimeout}}
}

func (s *UrlTitleService) GetTitleByUrl(ctx context.Context, rawURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", exception.WrapServiceError(errorcode.ServiceError, err)
	}
	req.Header.Set("User-Agent", titleUserAgent)

	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "Error while fetching title.", nil
	}

	reader, err := charset.NewReader(io.LimitReader(resp.Body, 2<<20), resp.Header.Get("Content-Type"))
	if err != nil {
		return "", err
	}
	return firstHTMLTitle(reader)
}

func firstHTMLTitle(r io.Reader) (string, error) {
	z := html.NewTokenizer(r)
	inTitle := false
	var b strings.Builder
	for {
		switch z.Next() {
		case html.ErrorToken:
			if z.Err() == io.EOF {
				return strings.TrimSpace(b.String()), nil
			}
			return "", z.Err()
		case html.StartTagToken:
			name, _ := z.TagName()
			if string(name) == "title" {
				inTitle = true
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			if string(name) == "title" {
				return strings.TrimSpace(b.String()), nil
			}
		case html.TextToken:
			if inTitle {
				b.Write(z.Text())
			}
		}
	}
}
