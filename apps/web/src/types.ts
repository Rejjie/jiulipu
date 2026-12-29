/** 全局共享类型，字段名与 docs/API_CONTRACT.md 保持一致。 */

/** 首页状态机的阶段；rolling 为摇号动画期，动画结束进入 rolled。 */
export type Phase = 'idle' | 'rolling' | 'rolled' | 'generating' | 'done' | 'failed'

export type SegmentType = 'text' | 'num'

export interface Segment {
  type: SegmentType
  text: string
}

export interface MetaEvent {
  storyId: string
  digitCount: number
}

export interface DoneEvent {
  storyId: string
  coverage: number
  chars: number
  createdAt: string
  story: string
  segments: Segment[]
}

export interface StoryErrorEvent {
  code: string
  message: string
}

/** 历史列表单条，字段与 GET /api/history 的 items[] 一致。 */
export interface HistoryItem {
  storyId: string
  digitCount: number
  digits: number[]
  excerpt: string
  /** 完整正文，长度上限与详情页一致。 */
  story?: string
  chars: number
  createdAt: string
}

export interface TopDigit {
  value: number
  count: number
}

/** 历史页顶部累计统计。 */
export interface HistoryStats {
  totalShakes: number
  totalGenerations: number
  topDigit: TopDigit | null
}

export interface HistoryPage {
  items: HistoryItem[]
  nextCursor: string | null
  stats: HistoryStats
}

/** GET /api/history/trend 的单日全站统计，date 为东八区自然日。 */
export interface TrendPoint {
  date: string
  shakes: number
  generations: number
}

/** 全站每日趋势，points 按日期升序且连续，无数据日期为 0。 */
export interface TrendSeries {
  days: number
  points: TrendPoint[]
}

/** GET /api/story/:id 返回的单条详情。 */
export interface StoryDetail {
  storyId: string
  digits: number[]
  story: string
  chars: number
  coverage: number
  createdAt: string
  segments: Segment[]
}

/** GET /api/share/:shareId 返回的公开分享数据。 */
export interface ShareData {
  shareId: string
  storyId: string
  digitCount: number
  digits: number[]
  story: string
  chars: number
  createdAt: string
  segments: Segment[]
}

/** POST /api/share 返回的分享文案与站内链接。 */
export interface ShareLink {
  shareId: string
  storyId: string
  title: string
  text: string
  url: string
}

/** 结果卡片渲染所需的最小数据集合，首页与分享页共用。 */
export interface StoryCardData {
  storyId: string
  digits: number[]
  segments: Segment[]
  story: string
  createdAt: string | null
}
