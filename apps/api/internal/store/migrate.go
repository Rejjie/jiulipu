package store

import (
	"fmt"
	"strings"

	"github.com/Rejjie/jiulipu/apps/api/migrations"
	"gorm.io/gorm"
)

// ApplySchema 执行内嵌的建表脚本。
// 000001 全部为 CREATE TABLE IF NOT EXISTS，可重复执行；
// 000002/000003 是 ALTER，需要先查 information_schema，只在旧库缺列时执行一次。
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
		return execStatements(db, migrations.DropTierLevelUp, "000003_drop_tier_level.up.sql")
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
