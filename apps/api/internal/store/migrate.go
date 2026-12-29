package store

import (
	"fmt"
	"strings"

	"github.com/Rejjie/jiulipu/apps/api/migrations"
	"gorm.io/gorm"
)

// ApplySchema 执行内嵌的建表脚本。
// 000001 全部为 CREATE TABLE IF NOT EXISTS，可重复执行；
// 000002 起是 ALTER/DROP，需要先查 information_schema，只在旧库需要时执行一次。
func ApplySchema(db *gorm.DB) error {
	if err := execStatements(db, migrations.InitUp, "000001_init.up.sql"); err != nil {
		return err
	}

	hasColumn, err := columnExists(db, "devices", "total_shakes")
	if err != nil {
		return err
	}
	if !hasColumn {
		if err := execStatements(db, migrations.DeviceTotalShakesUp, "000002_device_total_shakes.up.sql"); err != nil {
			return err
		}
	}

	hasTier, err := columnExists(db, "generations", "tier")
	if err != nil {
		return err
	}
	if hasTier {
		if err := execStatements(db, migrations.DropTierLevelUp, "000003_drop_tier_level.up.sql"); err != nil {
			return err
		}
	}

	hasSeed, err := columnExists(db, "generations", "seed")
	if err != nil {
		return err
	}
	if !hasSeed {
		if err := execStatements(db, migrations.StoryParamsUp, "000004_generation_story_params.up.sql"); err != nil {
			return err
		}
	}

	hasDailyUsage, err := tableExists(db, "daily_usage")
	if err != nil {
		return err
	}
	if hasDailyUsage {
		if err := execStatements(db, migrations.DropDailyUsageUp, "000005_drop_daily_usage.up.sql"); err != nil {
			return err
		}
	}

	hasStyle, err := columnExists(db, "generations", "style")
	if err != nil {
		return err
	}
	if !hasStyle {
		if err := execStatements(db, migrations.GenerationStyleUp, "000006_generation_style.up.sql"); err != nil {
			return err
		}
	}

	hasNPC, err := columnExists(db, "generations", "npc")
	if err != nil {
		return err
	}
	if !hasNPC {
		if err := execStatements(db, migrations.GenerationPersonaUp, "000007_generation_persona.up.sql"); err != nil {
			return err
		}
	}

	hasDailyStats, err := tableExists(db, "device_daily_stats")
	if err != nil {
		return err
	}
	if !hasDailyStats {
		return execStatements(db, migrations.DailyStatsUp, "000008_device_daily_stats.up.sql")
	}
	return nil
}

func execStatements(db *gorm.DB, script, name string) error {
	statements := splitStatements(script)
	if len(statements) == 0 {
		return fmt.Errorf("迁移脚本为空：migrations/%s", name)
	}
	for index, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("执行迁移语句失败（%s 第 %d 条）: %w", name, index+1, err)
		}
	}
	return nil
}

func columnExists(db *gorm.DB, table, column string) (bool, error) {
	var count int64
	const query = "SELECT COUNT(*) FROM information_schema.COLUMNS " +
		"WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?"
	if err := db.Raw(query, table, column).Scan(&count).Error; err != nil {
		return false, fmt.Errorf("检查列 %s.%s 是否存在失败: %w", table, column, err)
	}
	return count > 0, nil
}

func tableExists(db *gorm.DB, table string) (bool, error) {
	var count int64
	const query = "SELECT COUNT(*) FROM information_schema.TABLES " +
		"WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?"
	if err := db.Raw(query, table).Scan(&count).Error; err != nil {
		return false, fmt.Errorf("检查表 %s 是否存在失败: %w", table, err)
	}
	return count > 0, nil
}

// splitStatements 去掉 -- 行注释后按分号切分，逐条执行。
func splitStatements(script string) []string {
	var builder strings.Builder
	for _, line := range strings.Split(script, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		builder.WriteString(line)
		builder.WriteString("\n")
	}

	statements := make([]string, 0, 8)
	for _, part := range strings.Split(builder.String(), ";") {
		if statement := strings.TrimSpace(part); statement != "" {
			statements = append(statements, statement)
		}
	}
	return statements
}
