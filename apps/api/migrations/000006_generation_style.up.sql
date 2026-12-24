-- 记录本次生成使用的文风，便于按文风回溯内容质量，见 docs/PROMPT_SPEC.md。
ALTER TABLE `generations`
  ADD COLUMN `style` varchar(16) NOT NULL DEFAULT '' AFTER `meme_density`;
