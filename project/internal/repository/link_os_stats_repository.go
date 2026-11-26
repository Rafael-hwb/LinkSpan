package repository

import (
	"context"
	"database/sql"
	"fmt"

	"linkspan/project/internal/dao/entity"
)

type LinkOsStatsRepository struct {
	db *sql.DB
}

func NewLinkOsStatsRepository(db *sql.DB) *LinkOsStatsRepository {
	return &LinkOsStatsRepository{db: db}
}

// IncrOsStats 按唯一键 (full_short_url, gid, date, os) 原子累加 cnt。
// date 以 "2006-01-02" 字符串绑定，避免 time.Time 经驱动 Loc=UTC 换算后日期偏移。
func (r *LinkOsStatsRepository) IncrOsStats(ctx context.Context, stats entity.LinkOsStatsDO) error {
	const query = `
		INSERT INTO t_link_os_stats (
			full_short_url, gid, date, cnt, os, create_time, update_time, del_flag
		)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW(), 0)
		ON DUPLICATE KEY UPDATE cnt = cnt + ?
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		stats.FullShortURL,
		stats.GID,
		stats.Date.Format("2006-01-02"),
		stats.Cnt,
		stats.OS,
		stats.Cnt,
	)
	if err != nil {
		return fmt.Errorf("记录短链接操作系统访问失败: %w", err)
	}
	return nil
}
