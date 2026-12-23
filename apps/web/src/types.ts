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
