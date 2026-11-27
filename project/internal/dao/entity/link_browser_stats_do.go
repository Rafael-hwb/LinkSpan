package entity

import "time"

// LinkBrowserStatsDO 对应 t_link_browser_stats。
type LinkBrowserStatsDO struct {
	FullShortURL string
	GID          string
	Date         time.Time
	Cnt          int
	Browser      string
}
