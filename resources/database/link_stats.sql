-- 沿用原项目结构，移除整数显示宽度。已存在的表保留，结构需单独核对。
-- 基础访问统计：按短链 + 分组 + 日期 + 小时一行。
-- 唯一键已按原项目后期修正改为包含 date，不要写成 (full_short_url, gid, weekday, hour)。
USE linkspan;

CREATE TABLE IF NOT EXISTS `t_link_access_stats`
(
    `id`             bigint NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `full_short_url` varchar(128) DEFAULT NULL COMMENT '完整短链接',
    `gid`            varchar(32)  DEFAULT 'default' COMMENT '分组标识',
    `date`           date         DEFAULT NULL COMMENT '日期',
    `pv`             int          DEFAULT NULL COMMENT '访问量',
    `uv`             int          DEFAULT NULL COMMENT '独立访客数',
    `uip`            int          DEFAULT NULL COMMENT '独立IP数',
    `hour`           int          DEFAULT NULL COMMENT '小时',
    `weekday`        int          DEFAULT NULL COMMENT '星期',
    `create_time`    datetime     DEFAULT NULL COMMENT '创建时间',
    `update_time`    datetime     DEFAULT NULL COMMENT '修改时间',
    `del_flag`       tinyint      DEFAULT NULL COMMENT '删除标识 0：未删除 1：已删除',
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_unique_access_stats` (`full_short_url`,`gid`,`date`,`hour`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
