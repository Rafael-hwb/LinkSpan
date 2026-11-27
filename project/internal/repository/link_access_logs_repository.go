package repository

import (
	"context"
	"database/sql"
	"fmt"

	"linkspan/project/internal/dao/entity"
)

type LinkAccessLogsRepository struct {
	db *sql.DB
}

func NewLinkAccessLogsRepository(db *sql.DB) *LinkAccessLogsRepository {
	return &LinkAccessLogsRepository{db: db}
}

// InsertAccessLog 插入一行访问日志，供后续按 IP 聚合高频访问。
// create_time、update_time 以 "2006-01-02 15:04:05" 字符串绑定，避免 time.Time 经驱动 Loc=UTC 换算后偏移。
func (r *LinkAccessLogsRepository) InsertAccessLog(ctx context.Context, accessLog entity.LinkAccessLogsDO) error {
	const query = `
		INSERT INTO t_link_access_logs (
			full_short_url, gid, ` + "`user`" + `, ip, browser, os, create_time, update_time, del_flag
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0)
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		accessLog.FullShortURL,
		accessLog.GID,
		accessLog.User,
		accessLog.IP,
		accessLog.Browser,
		accessLog.OS,
		accessLog.CreateTime.Format("2006-01-02 15:04:05"),
		accessLog.CreateTime.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return fmt.Errorf("记录短链接访问日志失败: %w", err)
	}
	return nil
}
