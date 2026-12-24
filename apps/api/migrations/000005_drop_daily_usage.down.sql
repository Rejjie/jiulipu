-- 000005 down：恢复每日额度表结构。数据无法恢复，只还原空表。

CREATE TABLE IF NOT EXISTS `daily_usage` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  `device_id`   CHAR(36)        NOT NULL                COMMENT '设备 ID，对应 devices.device_id',
  `usage_date`  DATE            NOT NULL                COMMENT '使用日期（Asia/Shanghai 自然日）',
  `used_count`  INT UNSIGNED    NOT NULL DEFAULT 0      COMMENT '当日已成功消耗次数',
  `created_at`  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_at`  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_daily_usage_device_date` (`device_id`, `usage_date`),
  KEY `idx_daily_usage_date` (`usage_date`)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_0900_ai_ci
  COMMENT = '每日免费配额用量';
