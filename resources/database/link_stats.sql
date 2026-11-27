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

-- 地区访问统计：按短链 + 分组 + 日期 + 行政区划一行。
-- 唯一键采用原项目首版正式 DDL：(`full_short_url`,`gid`,`date`,`adcode`,`province`)。
-- city、country 只作描述列，不要放进唯一键；也不要提前按后期重构去掉 gid。
CREATE TABLE IF NOT EXISTS `t_link_locale_stats`
(
    `id`             bigint NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `full_short_url` varchar(128) DEFAULT NULL COMMENT '完整短链接',
    `gid`            varchar(32)  DEFAULT 'default' COMMENT '分组标识',
    `date`           date         DEFAULT NULL COMMENT '日期',
    `cnt`            int          DEFAULT NULL COMMENT '访问量',
    `province`       varchar(64)  DEFAULT NULL COMMENT '省份名称',
    `city`           varchar(64)  DEFAULT NULL COMMENT '市名称',
    `adcode`         varchar(64)  DEFAULT NULL COMMENT '城市编码',
    `country`        varchar(64)  DEFAULT NULL COMMENT '国家标识',
    `create_time`    datetime     DEFAULT NULL COMMENT '创建时间',
    `update_time`    datetime     DEFAULT NULL COMMENT '修改时间',
    `del_flag`       tinyint      DEFAULT NULL COMMENT '删除标识 0：未删除 1：已删除',
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_unique_locale_stats` (`full_short_url`,`gid`,`date`,`adcode`,`province`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 操作系统访问统计：按短链 + 分组 + 日期 + 操作系统一行。
-- 唯一键采用原项目首版正式 DDL：(`full_short_url`,`gid`,`date`,`os`)。
-- 不要提前按后期重构去掉 gid，也不要给这张表分片。
CREATE TABLE IF NOT EXISTS `t_link_os_stats`
(
    `id`             bigint NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `full_short_url` varchar(128) DEFAULT NULL COMMENT '完整短链接',
    `gid`            varchar(32)  DEFAULT 'default' COMMENT '分组标识',
    `date`           date         DEFAULT NULL COMMENT '日期',
    `cnt`            int          DEFAULT NULL COMMENT '访问量',
    `os`             varchar(64)  DEFAULT NULL COMMENT '操作系统',
    `create_time`    datetime     DEFAULT NULL COMMENT '创建时间',
    `update_time`    datetime     DEFAULT NULL COMMENT '修改时间',
    `del_flag`       tinyint      DEFAULT NULL COMMENT '删除标识 0：未删除 1：已删除',
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_unique_os_stats` (`full_short_url`,`gid`,`date`,`os`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 浏览器访问统计：按短链 + 分组 + 日期 + 浏览器一行。
-- 唯一键采用原项目首版正式 DDL：(`full_short_url`,`gid`,`date`,`browser`)。
-- 不要提前按后期重构去掉 gid，也不要给这张表分片。
CREATE TABLE IF NOT EXISTS `t_link_browser_stats`
(
    `id`             bigint NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `full_short_url` varchar(128) DEFAULT NULL COMMENT '完整短链接',
    `gid`            varchar(32)  DEFAULT 'default' COMMENT '分组标识',
    `date`           date         DEFAULT NULL COMMENT '日期',
    `cnt`            int          DEFAULT NULL COMMENT '访问量',
    `browser`        varchar(64)  DEFAULT NULL COMMENT '浏览器',
    `create_time`    datetime     DEFAULT NULL COMMENT '创建时间',
    `update_time`    datetime     DEFAULT NULL COMMENT '修改时间',
    `del_flag`       tinyint      DEFAULT NULL COMMENT '删除标识 0：未删除 1：已删除',
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_unique_browser_stats` (`full_short_url`,`gid`,`date`,`browser`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 访问日志：每次成功跳转插入一行，供后续高频 IP、访客类型和访问记录使用。
-- 这不是累加表，不要加 (full_short_url, gid, date, ip) 这类唯一键。
-- 首版实体没有 device、network、locale；正式 dump 里那三列是后补的，本节不要提前加。
-- 也不要提前按后期重构去掉 gid，或加上 idx_full_short_url。
CREATE TABLE IF NOT EXISTS `t_link_access_logs`
(
    `id`             bigint NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `full_short_url` varchar(128) DEFAULT NULL COMMENT '完整短链接',
    `gid`            varchar(32)  DEFAULT 'default' COMMENT '分组标识',
    `user`           varchar(64)  DEFAULT NULL COMMENT '用户信息',
    `ip`             varchar(64)  DEFAULT NULL COMMENT 'IP',
    `browser`        varchar(64)  DEFAULT NULL COMMENT '浏览器',
    `os`             varchar(64)  DEFAULT NULL COMMENT '操作系统',
    `create_time`    datetime     DEFAULT NULL COMMENT '创建时间',
    `update_time`    datetime     DEFAULT NULL COMMENT '修改时间',
    `del_flag`       tinyint      DEFAULT NULL COMMENT '删除标识 0：未删除 1：已删除',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
