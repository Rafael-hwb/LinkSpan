package repository

import (
	"context"
	"database/sql"
	"fmt"

	"linkspan/project/internal/dao/entity"
)

type LinkAccessStatsRepository struct {
	db *sql.DB
}

func NewLinkAccessStatsRepository(db *sql.DB) *LinkAccessStatsRepository {
	return &LinkAccessStatsRepository{db: db}
}

// IncrAccessStats 按唯一键 (full_short_url, gid, date, hour) 原子累加 PV、UV 与 UIP。
// date 以 "2006-01-02" 字符串绑定，避免 time.Time 经驱动 Loc=UTC 换算后日期偏移。
// 插入时 uv/uip 传具体数值（0 或 1），避免列默认 NULL 导致后续累加变为 NULL。
func (r *LinkAccessStatsRepository) IncrAccessStats(ctx context.Context, stats entity.LinkAccessStatsDO) error {
	const query = `
		INSERT INTO t_link_access_stats (
			full_short_url, gid, date, pv, uv, uip, hour, weekday, create_time, update_time, del_flag
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW(), 0)
		ON DUPLICATE KEY UPDATE pv = pv + ?, uv = uv + ?, uip = uip + ?
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		stats.FullShortURL,
		stats.GID,
		stats.Date.Format("2006-01-02"),
		stats.PV,
		stats.UV,
		stats.UIP,
		stats.Hour,
		stats.Weekday,
		stats.PV,
		stats.UV,
		stats.UIP,
	)
	if err != nil {
		return fmt.Errorf("记录短链接访问量失败: %w", err)
	}
	return nil
}
