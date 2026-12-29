import { useEffect, useState } from 'react'

import { ActivityChart } from '../components/ActivityChart'
import { fetchHistory, fetchTrend } from '../lib/api'
import { getDeviceKey } from '../lib/deviceKey'
import { formatDateTime } from '../lib/format'
import type { HistoryItem, HistoryStats, TrendSeries } from '../types'

/** 列表里最多平铺的数字个数，超出用「+n」收起。 */
const DIGIT_PREVIEW = 12

function StatCell({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-xl border border-paper/12 bg-paper/[0.02] px-4 py-3">
      <p className="text-[11px] text-paper/40">{label}</p>
      <p className="mt-1 text-lg font-semibold tabular-nums text-paper">{value}</p>
    </div>
  )
}

/** 收起状态下展示的字符数，超出后提供「展开全文」。 */
const STORY_PREVIEW = 110

function HistoryRow({ item }: { item: HistoryItem }) {
  const preview = item.digits.slice(0, DIGIT_PREVIEW)
  const rest = item.digits.length - preview.length
  const [expanded, setExpanded] = useState(false)
  const full = item.story ?? item.excerpt
  const characters = Array.from(full)
  const truncated = characters.length > STORY_PREVIEW
  const shown = expanded || !truncated ? full : `${characters.slice(0, STORY_PREVIEW).join('')}…`

  return (
    <li className="space-y-3 rounded-2xl border border-paper/12 bg-paper/[0.02] px-4 py-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="rounded-full border border-acid/35 bg-acid/10 px-3 py-0.5 text-xs font-semibold text-acid">
          {item.digitCount} 个数字
        </span>
        <span className="text-xs tabular-nums text-paper/40">{formatDateTime(item.createdAt)}</span>
      </div>

      <div className="space-y-2">
        <p className="whitespace-pre-wrap text-sm leading-7 text-paper/80">{shown}</p>
        {truncated && (
          <button
            type="button"
            onClick={() => setExpanded((current) => !current)}
            className="text-xs text-acid/80 underline decoration-acid/30 underline-offset-4 transition hover:text-acid"
          >
            {expanded ? '收起' : `展开全文（${item.chars} 字）`}
          </button>
        )}
      </div>

      <div className="flex flex-wrap gap-1.5">
        {preview.map((digit, index) => (
          <span
            key={`${item.storyId}-${digit}-${index}`}
            className="rounded-full border border-paper/15 px-2 py-0.5 text-[11px] tabular-nums text-paper/60"
          >
            {digit}
          </span>
        ))}
        {rest > 0 && (
          <span className="rounded-full border border-paper/10 px-2 py-0.5 text-[11px] tabular-nums text-paper/35">
            +{rest}
          </span>
        )}
      </div>
    </li>
  )
}

/** 默认趋势范围（天），与后端默认值一致。 */
const DEFAULT_TREND_DAYS = 30

export function HistoryPage() {
  const [deviceKey] = useState(() => getDeviceKey())
  const [items, setItems] = useState<HistoryItem[]>([])
  const [stats, setStats] = useState<HistoryStats | null>(null)
  const [nextCursor, setNextCursor] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [trend, setTrend] = useState<TrendSeries | null>(null)
  const [trendRange, setTrendRange] = useState(DEFAULT_TREND_DAYS)
  const [trendLoading, setTrendLoading] = useState(true)
  const [trendError, setTrendError] = useState<string | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    setLoading(true)
    fetchHistory(deviceKey, null, controller.signal)
      .then((page) => {
        setItems(page.items)
        setStats(page.stats)
        setNextCursor(page.nextCursor)
        setError(null)
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setError('历史没加载出来，刷新试试')
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false)
        }
      })
    return () => controller.abort()
  }, [deviceKey])

  useEffect(() => {
    const controller = new AbortController()
    setTrendLoading(true)
    fetchTrend(trendRange, controller.signal)
      .then((data) => {
        setTrend(data)
        setTrendError(null)
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setTrendError('趋势没加载出来，换几天再看看')
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setTrendLoading(false)
        }
      })
    return () => controller.abort()
  }, [trendRange])

  const handleLoadMore = async () => {
    if (nextCursor === null || loadingMore) {
      return
    }
    setLoadingMore(true)
    try {
      const page = await fetchHistory(deviceKey, nextCursor)
      setItems((current) => [...current, ...page.items])
      setStats(page.stats)
      setNextCursor(page.nextCursor)
      setError(null)
    } catch {
      setError('加载更多失败，请重试')
    } finally {
      setLoadingMore(false)
    }
  }

  return (
    <div className="min-h-screen">
      <div className="mx-auto flex w-full max-w-3xl flex-col gap-7 px-6 py-10 sm:px-8 sm:py-14">
        <header className="flex items-center justify-between gap-4">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">历史记录</h1>
            <p className="mt-2 text-sm text-paper/50">每一串数字，都留下了一段离谱</p>
          </div>
          <a
            href="#/"
            className="shrink-0 rounded-full border border-paper/25 px-4 py-2 text-xs text-paper/70 transition hover:border-paper/55 hover:text-paper sm:text-sm"
          >
            回到首页
          </a>
        </header>

        <section aria-label="累计统计" className="grid grid-cols-3 gap-2.5">
          <StatCell label="总摇号" value={stats === null ? '--' : String(stats.totalShakes)} />
          <StatCell
            label="总生成"
            value={stats === null ? '--' : String(stats.totalGenerations)}
          />
          <StatCell
            label="最常出现数字"
            value={
              stats === null
                ? '--'
                : stats.topDigit === null
                  ? '--'
                  : `${stats.topDigit.value}`
            }
          />
        </section>

        {stats?.topDigit != null && (
          <p className="-mt-4 text-xs text-paper/35">
            最常出现数字在 {stats.topDigit.count} 条故事里出现过
          </p>
        )}

        <ActivityChart
          series={trend}
          range={trendRange}
          loading={trendLoading}
          error={trendError}
          onRangeChange={setTrendRange}
        />

        {loading ? (
          <p className="rounded-2xl border border-paper/12 px-4 py-10 text-center text-sm text-paper/40">
            正在翻旧账…
          </p>
        ) : error !== null && items.length === 0 ? (
          <p className="rounded-2xl border border-paper/12 px-4 py-10 text-center text-sm text-ember">
            {error}
          </p>
        ) : items.length === 0 ? (
          <div className="space-y-4 rounded-2xl border border-dashed border-paper/15 px-4 py-10 text-center">
            <p className="text-sm text-paper/45">还没有离谱记录</p>
            <a
              href="#/"
              className="inline-block rounded-full bg-acid px-5 py-2 text-sm font-semibold text-ink transition hover:bg-acid/85"
            >
              去摇一串
            </a>
          </div>
        ) : (
          <ul className="flex flex-col gap-3">
            {items.map((item) => (
              <HistoryRow key={item.storyId} item={item} />
            ))}
          </ul>
        )}

        {nextCursor !== null && (
          <button
            type="button"
            onClick={() => void handleLoadMore()}
            disabled={loadingMore}
            className="rounded-full border border-paper/25 px-5 py-2.5 text-sm text-paper/75 transition hover:border-paper/55 hover:text-paper disabled:cursor-not-allowed disabled:opacity-40"
          >
            {loadingMore ? '正在加载…' : '加载更多'}
          </button>
        )}

        {error !== null && items.length > 0 && <p className="text-xs text-ember">{error}</p>}
      </div>
    </div>
  )
}
