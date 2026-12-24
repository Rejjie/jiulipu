-- 000004 回滚：移除创作变量列（down）
ALTER TABLE `generations`
  DROP COLUMN `meme_density`,
  DROP COLUMN `ending_type`,
  DROP COLUMN `twist`,
  DROP COLUMN `seed`;
