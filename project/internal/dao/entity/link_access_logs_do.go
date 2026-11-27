package entity

import "time"

// LinkAccessLogsDO 对应 t_link_access_logs。
// User 存的是 UV 标识，不是登录用户名。CreateTime 与访问统计使用同一次时间。
type LinkAccessLogsDO struct {
	FullShortURL string
	GID          string
	User         string
	IP           string
	Browser      string
	OS           string
	CreateTime   time.Time
}
