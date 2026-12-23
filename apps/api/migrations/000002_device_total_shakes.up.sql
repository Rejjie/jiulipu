-- 000002：devices 增加累计摇号次数。
-- 幂等性由 store.ApplySchema 通过 information_schema 检查保证：
-- 000001 已包含该列的库会跳过本脚本，旧库才会执行 ALTER。
ALTER TABLE `devices`
  ADD COLUMN `total_shakes` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '累计摇号次数（权威值）' AFTER `device_id`;
