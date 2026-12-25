-- 记录角色/道具/首句形态三项“具体性变量”，用于回溯去 AI 味效果。
ALTER TABLE `generations`
  ADD COLUMN `npc` varchar(24) NOT NULL DEFAULT '' AFTER `style`,
  ADD COLUMN `props` varchar(48) NOT NULL DEFAULT '' AFTER `npc`,
  ADD COLUMN `opening` varchar(32) NOT NULL DEFAULT '' AFTER `props`;
