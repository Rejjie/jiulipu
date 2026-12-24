// Package config 负责从环境变量加载服务配置。
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	// DefaultPort 服务默认监听端口。
	DefaultPort = 19765
	// DefaultDailyLimit 每设备每日免费次数默认值。
	DefaultDailyLimit = 5
	// DefaultRateLimitPerMinute 每分钟每 IP / 每设备请求上限默认值。
	DefaultRateLimitPerMinute = 60
	// DefaultCORSOrigin CORS_ORIGIN 未配置时的本地开发来源，不启用通配 *。
	DefaultCORSOrigin = "http://localhost:17651"
)

// Config 服务运行期配置。
type Config struct {
	Port               int
	MySQLDSN           string
	RedisURL           string
	DailyLimit         int
	RateLimitPerMinute int
	CORSOrigins        []string
	AutoMigrate        bool
	HasDeepSeekKey     bool
	DeepSeekAPIKey     string
	DeepSeekBaseURL    string
	DeepSeekModel      string
	MockDropDigits     bool
}

// Load 读取环境变量并校验；MYSQL_DSN 为唯一必填项，缺失时服务不启动。
func Load() (Config, error) {
	cfg := Config{
		Port:               DefaultPort,
		DailyLimit:         DefaultDailyLimit,
		RateLimitPerMinute: DefaultRateLimitPerMinute,
	}

	if raw := strings.TrimSpace(os.Getenv("PORT")); raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil || port <= 0 || port > 65535 {
			return Config{}, fmt.Errorf("PORT 配置非法：%q", raw)
		}
		cfg.Port = port
	}

	cfg.MySQLDSN = strings.TrimSpace(os.Getenv("MYSQL_DSN"))
	if cfg.MySQLDSN == "" {
		return Config{}, errors.New("MYSQL_DSN 未配置：MySQL 是唯一真相源，服务无法启动")
	}

	cfg.RedisURL = strings.TrimSpace(os.Getenv("REDIS_URL"))

	if raw := strings.TrimSpace(os.Getenv("DAILY_LIMIT")); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit <= 0 {
			return Config{}, fmt.Errorf("DAILY_LIMIT 配置非法：%q", raw)
		}
		cfg.DailyLimit = limit
	}

	if raw := strings.TrimSpace(os.Getenv("RATE_LIMIT_PER_MINUTE")); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit <= 0 {
			return Config{}, fmt.Errorf("RATE_LIMIT_PER_MINUTE 配置非法：%q", raw)
		}
		cfg.RateLimitPerMinute = limit
	}

	cfg.CORSOrigins = parseOrigins(os.Getenv("CORS_ORIGIN"))
	if len(cfg.CORSOrigins) == 0 {
		cfg.CORSOrigins = []string{DefaultCORSOrigin}
	}

	cfg.AutoMigrate = isTruthy(os.Getenv("AUTO_MIGRATE"))
	// 只判断是否存在，不读取、不记录、不落库密钥内容。
	cfg.DeepSeekAPIKey = strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY"))
	cfg.HasDeepSeekKey = cfg.DeepSeekAPIKey != ""
	cfg.DeepSeekBaseURL = strings.TrimSpace(os.Getenv("DEEPSEEK_BASE_URL"))
	cfg.DeepSeekModel = strings.TrimSpace(os.Getenv("DEEPSEEK_MODEL"))
	// mock 生成器故意漏数字，仅用于验证“失败不扣次数”，默认关闭。
	cfg.MockDropDigits = isTruthy(os.Getenv("MOCK_STORY_DROP_DIGITS"))

	return cfg, nil
}

func parseOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}

func isTruthy(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
