package entity

import "time"

// LinkAccessStatsDO 对应 t_link_access_stats。
// 本节只写入 PV；UV、UIP 在插入时置 0，避免列默认 NULL 导致后续累加变成 NULL。
type LinkAccessStatsDO struct {
	FullShortURL string
	GID          string
	Date         time.Time
	PV           int
	UV           int
	UIP          int
	Hour         int
	Weekday      int
}
