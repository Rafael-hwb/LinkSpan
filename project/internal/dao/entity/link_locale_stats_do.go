package entity

import "time"

// LinkLocaleStatsDO 对应 t_link_locale_stats。
type LinkLocaleStatsDO struct {
	FullShortURL string
	GID          string
	Date         time.Time
	Cnt          int
	Province     string
	City         string
	Adcode       string
	Country      string
}
