-- 就离谱（jiulipu）数据库结构 v1.0
-- 目标：MySQL 8.0+，字符集 utf8mb4 / utf8mb4_0900_ai_ci
-- 说明：本文件仅含建表语句，不含迁移工具与种子数据。
--       MySQL 是唯一真相源，Redis 仅做限流与生成锁。

SET NAMES utf8mb4;

-- ---------------------------------------------------------------------------
-- devices：匿名设备。身份来源于前端 localStorage 中的 UUID v4。
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `devices` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  `device_id`     CHAR(36)        NOT NULL                COMMENT '匿名设备 ID（UUID v4），前端生成',
  `total_shakes`  INT UNSIGNED    NOT NULL DEFAULT 0      COMMENT '累计摇号次数（权威值）',
  `created_at`    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '首次出现时间',
  `last_seen_at`  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '最近活跃时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_devices_device_id` (`device_id`)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_0900_ai_ci
  COMMENT = '匿名设备';

-- ---------------------------------------------------------------------------
-- generations：生成记录。一条成功记录 = 一次已扣次数的生成。
-- public_id 为对外暴露的故事 ID，避免自增 ID 被枚举。
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `generations` (
  `id`                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  `public_id`         CHAR(22)        NOT NULL                COMMENT '对外故事 ID（随机短 ID，用于详情与分享）',
  `device_id`         CHAR(36)        NOT NULL                COMMENT '所属设备 ID，对应 devices.device_id',
  `digit_count`       SMALLINT UNSIGNED NOT NULL              COMMENT '本次数字个数（7-12，随机）',
  `digits`            JSON            NOT NULL                COMMENT '数字串，保持展示顺序，如 [233,7,404]',
  `total_shakes`      INT UNSIGNED    NOT NULL DEFAULT 0      COMMENT '生成时后端累计摇号次数（权威值）',
  `total_generations` INT UNSIGNED    NOT NULL DEFAULT 0      COMMENT '生成时后端累计成功生成次数（权威值）',
  `story`             MEDIUMTEXT      NULL                    COMMENT '故事正文，失败时为 NULL',
  `chars`             SMALLINT UNSIGNED NOT NULL DEFAULT 0    COMMENT '正文字符数（去首尾空白后）',
  `coverage`          DECIMAL(5,4)    NOT NULL DEFAULT 0.0000 COMMENT '数字覆盖率，0.0000–1.0000，成功记录恒为 1',
  `status`            VARCHAR(16)     NOT NULL DEFAULT 'success' COMMENT '状态：success=成功，failed=失败',
  `error_code`        VARCHAR(32)     NULL                    COMMENT '失败时的错误码，如 UPSTREAM_ERROR',
  `prompt_version`    VARCHAR(16)     NOT NULL DEFAULT 'v1'   COMMENT '提示词版本号',
  `model`             VARCHAR(64)     NOT NULL DEFAULT ''     COMMENT '实际使用的模型标识，mock 时为 mock',
  `seed`              VARCHAR(32)     NOT NULL DEFAULT ''     COMMENT '创作变量：故事种子，如 KTV',
  `twist`             VARCHAR(16)     NOT NULL DEFAULT ''     COMMENT '创作变量：反转类型，如 身份反转',
  `ending_type`       VARCHAR(16)     NOT NULL DEFAULT ''     COMMENT '创作变量：收束方式，如 身份错位',
  `meme_density`      VARCHAR(8)      NOT NULL DEFAULT ''     COMMENT '创作变量：梗密度 low/medium/high',
  `style`             VARCHAR(16)     NOT NULL DEFAULT ''     COMMENT '创作变量：文风标识，见 docs/PROMPT_SPEC.md',
  `npc`               VARCHAR(24)     NOT NULL DEFAULT ''     COMMENT '创作变量：角色/人物标签',
  `props`             VARCHAR(48)     NOT NULL DEFAULT ''     COMMENT '创作变量：道具标签',
  `opening`           VARCHAR(32)     NOT NULL DEFAULT ''     COMMENT '创作变量：首句形态',
  `latency_ms`        INT UNSIGNED    NOT NULL DEFAULT 0      COMMENT '生成耗时（毫秒）',
  `created_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_generations_public_id` (`public_id`),
  KEY `idx_generations_device_created` (`device_id`, `created_at`),
  KEY `idx_generations_device_status_created` (`device_id`, `status`, `created_at`),
  CONSTRAINT `ck_generations_status` CHECK (`status` IN ('success', 'failed'))
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_0900_ai_ci
  COMMENT = '故事生成记录';

-- ---------------------------------------------------------------------------
-- device_daily_stats：按设备、按自然日聚合的摇号与成功生成次数。
-- 统计日为 Asia/Shanghai 自然日，由 Go 侧算好写入，不依赖 MySQL 时区。
-- 每次成功生成在同一事务内 upsert 一行；失败生成不计入。
-- ---------------------------------------------------------------------------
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
