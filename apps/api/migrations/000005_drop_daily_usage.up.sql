-- 000005 移除每日额度机制：MVP 阶段不限制每设备生成次数。
-- 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。

DROP TABLE IF EXISTS `daily_usage`;
