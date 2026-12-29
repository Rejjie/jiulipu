// Package migrations 内嵌数据库迁移脚本，使二进制无需依赖脚本文件路径即可建表。
package migrations

import _ "embed"

// InitUp 000001 初始表结构（up）。
//
//go:embed 000001_init.up.sql
var InitUp string

// DeviceTotalShakesUp 000002 devices 增加累计摇号次数（up）。
// 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。
//
//go:embed 000002_device_total_shakes.up.sql
var DeviceTotalShakesUp string

// DropTierLevelUp 000003 移除档位与离谱等级字段（up）。
// 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。
//
//go:embed 000003_drop_tier_level.up.sql
var DropTierLevelUp string

// GenerationPersonaUp 000007 generations 增加角色/道具/首句形态（up）。
// 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。
//
//go:embed 000007_generation_persona.up.sql
var GenerationPersonaUp string

// GenerationStyleUp 000006 generations 增加文风字段（up）。
// 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。
//
//go:embed 000006_generation_style.up.sql
var GenerationStyleUp string

// StoryParamsUp 000004 记录数字强制叙事的创作变量（up）。
// 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。
//
//go:embed 000004_generation_story_params.up.sql
var StoryParamsUp string

// DropDailyUsageUp 000005 移除每日额度表（up）。
// 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。
//
//go:embed 000005_drop_daily_usage.up.sql
var DropDailyUsageUp string

// DailyStatsUp 000008 新增设备每日摇号与生成统计表（up）。
// 仅旧库需要执行，是否执行由 store.ApplySchema 查 information_schema 决定。
//
//go:embed 000008_device_daily_stats.up.sql
var DailyStatsUp string
