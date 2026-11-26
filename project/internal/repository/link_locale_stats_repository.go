package repository

import (
	"context"
	"database/sql"
	"fmt"

	"linkspan/project/internal/dao/entity"
)

type LinkLocaleStatsRepository struct {
	db *sql.DB
}

func NewLinkLocaleStatsRepository(db *sql.DB) *LinkLocaleStatsRepository {
	return &LinkLocaleStatsRepository{db: db}
}

// IncrLocaleStats 按唯一键 (full_short_url, gid, date, adcode, province) 原子累加 cnt。
// date 以 "2006-01-02" 字符串绑定，避免 time.Time 经驱动 Loc=UTC 换算后日期偏移。
func (r *LinkLocaleStatsRepository) IncrLocaleStats(ctx context.Context, stats entity.LinkLocaleStatsDO) error {
	const query = `
		INSERT INTO t_link_locale_stats (
			full_short_url, gid, date, cnt, province, city, adcode, country, create_time, update_time, del_flag
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW(), 0)
		ON DUPLICATE KEY UPDATE cnt = cnt + ?
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		stats.FullShortURL,
		stats.GID,
		stats.Date.Format("2006-01-02"),
		stats.Cnt,
		stats.Province,
		stats.City,
		stats.Adcode,
		stats.Country,
		stats.Cnt,
	)
	if err != nil {
		return fmt.Errorf("记录短链接地区访问失败: %w", err)
	}
	return nil
}
