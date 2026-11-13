package service

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const faviconFetchTimeout = 2 * time.Second
const faviconUserAgent = "Mozilla/5.0 (compatible; LinkSpan/1.0)"

var faviconRelPattern = regexp.MustCompile(`(?i)^(shortcut )?icon`)

func getFavicon(ctx context.Context, originURL string) string {
	ctx, cancel := context.WithTimeout(ctx, faviconFetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, originURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", faviconUserAgent)

	resp, err := (&http.Client{Timeout: faviconFetchTimeout}).Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}

	reader, err := charset.NewReader(io.LimitReader(resp.Body, 2<<20), resp.Header.Get("Content-Type"))
	if err != nil {
		return ""
	}
	href, err := firstFaviconHref(reader, resp.Request.URL)
	if err != nil || href == "" {
		return ""
	}
	return href
}

func firstFaviconHref(r io.Reader, pageURL *url.URL) (string, error) {
	z := html.NewTokenizer(r)
	var baseHref string
	var iconHref string
	foundIcon := false
	for {
		switch z.Next() {
		case html.ErrorToken:
			if z.Err() == io.EOF {
				return resolveFavicon(pageURL, baseHref, iconHref), nil
			}
			return "", z.Err()
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			switch string(name) {
			case "base":
				if baseHref == "" {
					if href, ok := attribute(z, hasAttr, "href"); ok {
						baseHref = href
					}
				}
			case "link":
				if foundIcon {
					continue
				}
				attrs := attributes(z, hasAttr)
				if faviconRelPattern.MatchString(attrs["rel"]) && strings.TrimSpace(attrs["href"]) != "" {
					iconHref = attrs["href"]
					foundIcon = true
				}
			}
		}
	}
}

func resolveFavicon(pageURL *url.URL, baseHref, iconHref string) string {
	if iconHref == "" || pageURL == nil {
		return ""
	}
	base := pageURL
	if strings.TrimSpace(baseHref) != "" {
		if ref, err := url.Parse(strings.TrimSpace(baseHref)); err == nil {
			base = pageURL.ResolveReference(ref)
		}
	}
	ref, err := url.Parse(strings.TrimSpace(iconHref))
	if err != nil {
		return ""
	}
	return base.ResolveReference(ref).String()
}

func attribute(z *html.Tokenizer, hasAttr bool, key string) (string, bool) {
	attrs := attributes(z, hasAttr)
	value, ok := attrs[key]
	return value, ok
}

func attributes(z *html.Tokenizer, hasAttr bool) map[string]string {
	attrs := make(map[string]string)
	if !hasAttr {
		return attrs
	}
	for {
		key, val, more := z.TagAttr()
		attrs[string(key)] = string(val)
		if !more {
			break
		}
	}
	return attrs
}
