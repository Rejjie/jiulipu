-- 000004 记录数字强制叙事的创作变量（up）
-- 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。

ALTER TABLE `generations`
  ADD COLUMN `seed` varchar(32) NOT NULL DEFAULT '' AFTER `model`,
  ADD COLUMN `twist` varchar(16) NOT NULL DEFAULT '' AFTER `seed`,
  ADD COLUMN `ending_type` varchar(16) NOT NULL DEFAULT '' AFTER `twist`,
  ADD COLUMN `meme_density` varchar(8) NOT NULL DEFAULT '' AFTER `ending_type`;
