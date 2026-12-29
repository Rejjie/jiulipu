package service

import (
	"context"
	"fmt"
	"time"
)

// 全站每日趋势的查询口径。
const (
	// DefaultTrendDays 默认返回的天数。
	DefaultTrendDays = 30
	// MaxTrendDays 单次最多返回的天数。
	MaxTrendDays = 90
	// dailyStatDateLayout 统计日格式，与 device_daily_stats.stat_date 一致。
	dailyStatDateLayout = "2006-01-02"
)

// TrendPoint 单日全站统计，date 为东八区自然日。
type TrendPoint struct {
	Date        string `json:"date"`
	Shakes      int    `json:"shakes"`
	Generations int    `json:"generations"`
}

// TrendSeries 全站每日趋势，points 按日期升序且连续，无数据的日期补零。
type TrendSeries struct {
	Days   int          `json:"days"`
	Points []TrendPoint `json:"points"`
}

// dailyStatRow 聚合查询的中间行。
type dailyStatRow struct {
	StatDate    string
	Shakes      int
	Generations int
}

// Trend 返回全站近 days 天（含今天）每日摇号与成功生成次数。
// 统计日为设备维度写入，这里按日期求和得到全站口径。
func (s *HistoryService) Trend(ctx context.Context, days int) (TrendSeries, error) {
	days = clampTrendDays(days)
	today := s.now().In(UsageLocation)
	start := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, UsageLocation).
		AddDate(0, 0, -(days - 1))

	// stat_date 交给 SQL 格式化成字符串：DSN 开启 parseTime 时驱动会把 DATE 还原成时间戳，
	// 直接扫进 string 会拿到 `2026-12-29T00:00:00+08:00`，与补零用的日期键对不上。
	const query = "SELECT DATE_FORMAT(stat_date, '%Y-%m-%d') AS stat_date, " +
		"SUM(shake_count) AS shakes, SUM(generate_count) AS generations " +
		"FROM device_daily_stats WHERE stat_date BETWEEN ? AND ? " +
		"GROUP BY stat_date ORDER BY stat_date"

	rows := make([]dailyStatRow, 0, days)
	if err := s.db.WithContext(ctx).
		Raw(query, start.Format(dailyStatDateLayout), today.Format(dailyStatDateLayout)).
		Scan(&rows).Error; err != nil {
		return TrendSeries{}, fmt.Errorf("统计每日趋势失败: %w", err)
	}

	return TrendSeries{Days: days, Points: fillTrendPoints(start, days, rows)}, nil
}

// fillTrendPoints 把稀疏的聚合结果铺成连续日期序列，缺失日期补零。
func fillTrendPoints(start time.Time, days int, rows []dailyStatRow) []TrendPoint {
	byDate := make(map[string]dailyStatRow, len(rows))
	for _, row := range rows {
		byDate[row.StatDate] = row
	}

	points := make([]TrendPoint, 0, days)
	for index := 0; index < days; index++ {
		date := start.AddDate(0, 0, index).Format(dailyStatDateLayout)
		row := byDate[date]
		points = append(points, TrendPoint{
			Date:        date,
			Shakes:      row.Shakes,
			Generations: row.Generations,
		})
	}
	return points
}

// clampTrendDays 非法值走默认天数，超过上限按上限截断。
func clampTrendDays(days int) int {
	if days <= 0 {
		return DefaultTrendDays
	}
	if days > MaxTrendDays {
		return MaxTrendDays
	}
	return days
}
