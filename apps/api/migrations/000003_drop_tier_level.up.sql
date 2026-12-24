-- 000003 移除档位与离谱等级体系（up）
-- 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。

ALTER TABLE `generations`
  DROP CHECK `ck_generations_tier`,
  DROP CHECK `ck_generations_level`;

ALTER TABLE `generations`
  DROP COLUMN `tier`,
  DROP COLUMN `level`,
  DROP COLUMN `absurd_value`;
