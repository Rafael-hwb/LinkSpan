package entity

import "time"

// LinkOsStatsDO 对应 t_link_os_stats。
type LinkOsStatsDO struct {
	FullShortURL string
	GID          string
	Date         time.Time
	Cnt          int
	OS           string
}
