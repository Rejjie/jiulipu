package service

import (
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// generationLockTTL 生成锁 TTL，必须大于最大生成时长，进程崩溃后自动释放。
	generationLockTTL = 60 * time.Second
	// usedCacheTTL quota 短缓存 TTL，契约要求不超过 5s。
	usedCacheTTL = 5 * time.Second
)

func generationLockKey(deviceKey string) string {
	return "story:lock:" + deviceKey
}

func reservationKey(deviceKey, date string) string {
	return "story:reserve:" + deviceKey + ":" + date
}

func usedCacheKey(deviceKey, date string) string {
	return "story:used:" + deviceKey + ":" + date
}

// reserveQuotaScript 原子判断并预占：used 由 MySQL 传入（真相源），reserved 只存 Redis。
// 返回 -1 表示今日次数已用完，否则返回预占后的 reserved 总数。
var reserveQuotaScript = redis.NewScript(`
local reserved = tonumber(redis.call('GET', KEYS[1]) or '0')
local used = tonumber(ARGV[1])
local limit = tonumber(ARGV[2])
if used + reserved >= limit then
  return -1
end
reserved = redis.call('INCR', KEYS[1])
redis.call('PEXPIRE', KEYS[1], ARGV[3])
return reserved
`)

// releaseReservationScript 释放预占，最低降到 0，避免重复释放把计数减成负数。
var releaseReservationScript = redis.NewScript(`
local reserved = tonumber(redis.call('GET', KEYS[1]) or '0')
if reserved <= 0 then
  return 0
end
return redis.call('DECR', KEYS[1])
`)

// reservationExpiry 预占 TTL：留到次日凌晨后再多给 5 分钟，保证跨日自然回收。
func reservationExpiry(now time.Time) time.Duration {
	local := now.In(UsageLocation)
	next := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, UsageLocation)
	ttl := next.Sub(local) + 5*time.Minute
	if ttl < time.Minute {
		return time.Minute
	}
	return ttl
}
