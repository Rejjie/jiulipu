-- 000008：新增按设备、按自然日聚合的摇号与生成统计。
-- 000001 已包含该表；旧库才会执行本脚本，是否执行由 store.ApplySchema 查 information_schema 决定。
-- 统计日固定为 Asia/Shanghai 自然日，由 Go 侧算好日期后写入，不依赖 MySQL 时区。

CREATE TABLE IF NOT EXISTS `device_daily_stats` (
  `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  `device_id`      CHAR(36)        NOT NULL                COMMENT '设备 ID，对应 devices.device_id',
  `stat_date`      DATE            NOT NULL                COMMENT '统计日（Asia/Shanghai 自然日）',
  `shake_count`    INT UNSIGNED    NOT NULL DEFAULT 0      COMMENT '当日摇号次数',
  `generate_count` INT UNSIGNED    NOT NULL DEFAULT 0      COMMENT '当日成功生成次数',
  `created_at`     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_at`     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_device_daily_stats` (`device_id`, `stat_date`),
  KEY `idx_daily_stats_date` (`stat_date`)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_0900_ai_ci
  COMMENT = '设备每日摇号与生成统计';
