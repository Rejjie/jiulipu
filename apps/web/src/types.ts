/** 全局共享类型，字段名与 docs/API_CONTRACT.md 保持一致。 */

export type Tier = 1 | 2 | 3

/** 首页状态机的阶段；rolling 为摇号动画期，动画结束进入 rolled。 */
export type Phase = 'idle' | 'rolling' | 'rolled' | 'generating' | 'done' | 'failed'

export type SegmentType = 'text' | 'num'

export interface Segment {
  type: SegmentType
  text: string
}

export interface QuotaData {
  date: string
  limit: number
  used: number
  remaining: number
  reserved: number
}

export interface MetaEvent {
  storyId: string
  level: number
  levelName: string
  absurdValue: number
  tier: number
  digitCount: number
  remaining: number
}

export interface DoneEvent {
  storyId: string
  level: number
  levelName: string
  absurdValue: number
  coverage: number
  chars: number
  remaining: number
  createdAt: string
  story: string
  segments: Segment[]
}

export interface StoryErrorEvent {
  code: string
  message: string
  quotaRefunded: boolean
}

/** 历史列表单条，字段与 GET /api/history 的 items[] 一致。 */
export interface HistoryItem {
  storyId: string
  tier: number
  digitCount: number
  digits: number[]
  level: number
  levelName: string
  absurdValue: number
  excerpt: string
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
  maxLevel: number
  topDigit: TopDigit | null
}

export interface HistoryPage {
  items: HistoryItem[]
  nextCursor: string | null
  stats: HistoryStats
}

/** GET /api/story/:id 返回的单条详情。 */
export interface StoryDetail {
  storyId: string
  tier: number
  digits: number[]
  level: number
  levelName: string
  absurdValue: number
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
  tier: number
  digitCount: number
  digits: number[]
  level: number
  levelName: string
  absurdValue: number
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
  absurdValue: number
}

/** 结果卡片渲染所需的最小数据集合，首页与分享页共用。 */
export interface StoryCardData {
  storyId: string
  tier: number
  digits: number[]
  segments: Segment[]
  story: string
  level: number
  levelName: string
  absurdValue: number
  createdAt: string | null
}
