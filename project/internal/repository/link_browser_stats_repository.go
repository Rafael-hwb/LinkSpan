package repository

import (
	"context"
	"database/sql"
	"fmt"

	"linkspan/project/internal/dao/entity"
)

type LinkBrowserStatsRepository struct {
	db *sql.DB
}

func NewLinkBrowserStatsRepository(db *sql.DB) *LinkBrowserStatsRepository {
	return &LinkBrowserStatsRepository{db: db}
}

// IncrBrowserStats 按唯一键 (full_short_url, gid, date, browser) 原子累加 cnt。
// date 以 "2006-01-02" 字符串绑定，避免 time.Time 经驱动 Loc=UTC 换算后日期偏移。
func (r *LinkBrowserStatsRepository) IncrBrowserStats(ctx context.Context, stats entity.LinkBrowserStatsDO) error {
	const query = `
		INSERT INTO t_link_browser_stats (
			full_short_url, gid, date, cnt, browser, create_time, update_time, del_flag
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
		stats.Browser,
		stats.Cnt,
	)
	if err != nil {
		return fmt.Errorf("记录短链接浏览器访问失败: %w", err)
	}
	return nil
}
