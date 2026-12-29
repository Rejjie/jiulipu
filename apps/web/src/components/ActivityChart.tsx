import { useMemo, useState } from 'react'
import type { CSSProperties } from 'react'

import { formatMonthDay } from '../lib/format'
import type { TrendSeries } from '../types'

/** 可选时间范围（天），与后端 days 参数一致。 */
const RANGES = [7, 30, 90] as const

/** 超过该天数时给图表一个最小宽度，改为横向滚动，避免柱子被压成线。 */
const SCROLL_THRESHOLD = 30

/** 单列最小宽度（px）。 */
const MIN_DAY_WIDTH = 13

interface ActivityChartProps {
  series: TrendSeries | null
  range: number
  loading: boolean
  error: string | null
  onRangeChange: (days: number) => void
}

function placeholderOf(loading: boolean, error: string | null, empty: boolean): string | null {
  if (loading) {
    return '正在统计…'
  }
  if (error !== null) {
    return error
  }
  if (empty) {
    return '还没有数据，先去摇一串'
  }
  return null
}

/** 每根柱子的高度百分比；值为 0 时高度为 0，不画假柱子。 */
function heightOf(value: number, max: number): string {
  return `${(value / max) * 100}%`
}

/** 横轴日期标签：7 天全显示，更长的范围按步长抽稀并保底显示最后一天。 */
function shouldShowLabel(index: number, total: number): boolean {
  if (total <= 7) {
    return true
  }
  const step = Math.ceil(total / 6)
  return index % step === 0 || index === total - 1
}

/** 日期标签定位：首尾贴边，其余按列中心居中，避免文字溢出或互相挤压。 */
function labelStyleOf(index: number, total: number): CSSProperties {
  if (index === 0) {
    return { left: 0 }
  }
  if (index === total - 1) {
    return { right: 0 }
  }
  return { left: `${((index + 0.5) / total) * 100}%`, transform: 'translateX(-50%)' }
}

/** 纵轴刻度定位：中线对齐网格线，最高刻度压回画布内，避免被顶边裁掉。 */
function tickLabelStyleOf(tick: number, max: number): CSSProperties {
  if (tick >= max) {
    return { bottom: 'calc(100% - 12px)' }
  }
  return { bottom: `calc(${(tick / max) * 100}% - 6px)` }
}

/** 历史页的全站每日动态图：摇号与生成两组柱子按日并排。 */
export function ActivityChart({ series, range, loading, error, onRangeChange }: ActivityChartProps) {
  const [activeIndex, setActiveIndex] = useState<number | null>(null)
  const points = series?.points ?? []

  const maxValue = useMemo(
    () => Math.max(points.reduce((max, point) => Math.max(max, point.shakes, point.generations), 0), 1),
    [points],
  )
  const ticks = useMemo(() => Array.from(new Set([maxValue, Math.round(maxValue / 2), 0])), [maxValue])
  const total = points.reduce((sum, point) => sum + point.shakes + point.generations, 0)

  // 默认展示最后一天，hover / 点击某天时临时切换。
  const active = activeIndex !== null ? points[activeIndex] : points[points.length - 1]
  const placeholder = placeholderOf(loading, error, points.length === 0 || total === 0)
  const minWidth = points.length > SCROLL_THRESHOLD ? points.length * MIN_DAY_WIDTH : undefined

  return (
    <section aria-label="全站每日动态" className="rounded-2xl border border-paper/12 bg-paper/[0.02] px-4 py-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-paper/85">每日动态</h2>
          <p className="mt-1 text-[11px] text-paper/35">
            全站口径 · 近 {range} 天，上方数字是本机累计
          </p>
        </div>
        <div className="flex items-center gap-1 rounded-full border border-paper/12 p-0.5">
          {RANGES.map((days) => (
            <button
              key={days}
              type="button"
              onClick={() => onRangeChange(days)}
              aria-pressed={range === days}
              className={`rounded-full px-2.5 py-1 text-[11px] tabular-nums transition ${
                range === days ? 'bg-acid font-semibold text-ink' : 'text-paper/50 hover:text-paper'
              }`}
            >
              {days} 天
            </button>
          ))}
        </div>
      </div>

      <div className="mt-3 flex items-center gap-4 text-[11px] text-paper/45">
        <span className="flex items-center gap-1.5">
          <i className="h-2 w-2 rounded-full bg-acid/80" aria-hidden="true" />
          摇号
        </span>
        <span className="flex items-center gap-1.5">
          <i className="h-2 w-2 rounded-full bg-paper/30" aria-hidden="true" />
          生成
        </span>
      </div>

      {placeholder !== null ? (
        <p className="mt-4 rounded-xl border border-dashed border-paper/12 px-3 py-8 text-center text-xs text-paper/35">
          {placeholder}
        </p>
      ) : (
        <>
          <div className="mt-4 overflow-x-auto">
            <div style={minWidth === undefined ? undefined : { minWidth: `${minWidth}px` }}>
              <div className="relative h-[120px]">
                {/* 网格线与纵轴刻度分成两层，刻度固定在左侧 24px 列内，避免跑出画布 */}
                <div className="absolute inset-y-0 left-7 right-0">
                  {ticks.map((tick) => (
                    <div
                      key={tick}
                      className="absolute inset-x-0 border-t border-paper/10"
                      style={{ bottom: `${(tick / maxValue) * 100}%` }}
                    />
                  ))}
                  <div className="absolute inset-x-0 bottom-0 border-t border-paper/20" />
                </div>
                <div className="absolute inset-y-0 left-0 w-6">
                  {ticks.map((tick) => (
                    <span
                      key={tick}
                      className="absolute right-1 text-[10px] tabular-nums text-paper/30"
                      style={tickLabelStyleOf(tick, maxValue)}
                    >
                      {tick}
                    </span>
                  ))}
                </div>

                <div className="relative flex h-full items-end gap-[2px] pl-7">
                  {points.map((point, index) => (
                    <button
                      key={point.date}
                      type="button"
                      onMouseEnter={() => setActiveIndex(index)}
                      onMouseLeave={() => setActiveIndex(null)}
                      onFocus={() => setActiveIndex(index)}
                      onBlur={() => setActiveIndex(null)}
                      onClick={() => setActiveIndex(index)}
                      aria-label={`${point.date}：摇号 ${point.shakes} 次，生成 ${point.generations} 篇`}
                      className="group flex h-full flex-1 cursor-default items-end justify-center gap-[1px] focus:outline-none"
                    >
                      <span
                        className="w-1/2 max-w-[7px] rounded-t-sm bg-acid/70 transition group-hover:bg-acid"
                        style={{ height: heightOf(point.shakes, maxValue) }}
                      />
                      <span
                        className="w-1/2 max-w-[7px] rounded-t-sm bg-paper/25 transition group-hover:bg-paper/50"
                        style={{ height: heightOf(point.generations, maxValue) }}
                      />
                    </button>
                  ))}
                </div>
              </div>

              {/* 日期标签按百分位定位，避免 30/90 天时文字互相挤压 */}
              <div className="relative ml-7 mt-1 h-3">
                {points.map((point, index) =>
                  shouldShowLabel(index, points.length) ? (
                    <span
                      key={point.date}
                      className="absolute top-0 text-[10px] tabular-nums text-paper/30"
                      style={labelStyleOf(index, points.length)}
                    >
                      {formatMonthDay(point.date)}
                    </span>
                  ) : null,
                )}
              </div>
            </div>
          </div>

          {active !== undefined && (
            <p className="mt-2 text-xs tabular-nums text-paper/55">
              {active.date} · 摇号 {active.shakes} · 生成 {active.generations}
            </p>
          )}
        </>
      )}
    </section>
  )
}
