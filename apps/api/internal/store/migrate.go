package store

import (
	"fmt"
	"strings"

	"github.com/Rejjie/jiulipu/apps/api/migrations"
	"gorm.io/gorm"
)

// ApplySchema 执行内嵌的建表脚本。脚本内全部为 CREATE TABLE IF NOT EXISTS，可重复执行。
func ApplySchema(db *gorm.DB) error {
	statements := splitStatements(migrations.InitUp)
	if len(statements) == 0 {
		return fmt.Errorf("建表脚本为空：migrations/000001_init.up.sql")
	}
	for index, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("执行建表语句失败（第 %d 条）: %w", index+1, err)
		}
	}
	return nil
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
