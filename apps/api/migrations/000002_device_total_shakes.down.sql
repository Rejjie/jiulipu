-- 000002 回滚：移除累计摇号次数。
ALTER TABLE `devices`
  DROP COLUMN `total_shakes`;
