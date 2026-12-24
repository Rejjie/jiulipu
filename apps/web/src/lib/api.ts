import type {
  DoneEvent,
  HistoryPage,
  MetaEvent,
  QuotaData,
  ShareData,
  ShareLink,
  StoryDetail,
  StoryErrorEvent,
  Tier,
} from '../types'

const DEFAULT_API_BASE = 'http://localhost:3001'

export const apiBase = (import.meta.env.VITE_API_BASE ?? DEFAULT_API_BASE).replace(/\/+$/, '')

/** 携带 HTTP 状态码与契约错误码的请求异常，供界面映射中文提示。 */
export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

interface Envelope<T> {
  code: string
  message: string
  data: T | null
}

async function readEnvelope<T>(response: Response): Promise<T> {
  let body: Envelope<T> | null = null
  try {
    body = (await response.json()) as Envelope<T>
  } catch {
    body = null
  }

  if (!response.ok || body === null || body.code !== 'OK' || body.data === null) {
    throw new ApiError(
      response.status,
      body?.code ?? 'INTERNAL_ERROR',
      body?.message ?? '服务开小差了，请稍后重试',
    )
  }
  return body.data
}

/** GET /api/quota：当前设备今日剩余次数。 */
export async function fetchQuota(deviceKey: string, signal?: AbortSignal): Promise<QuotaData> {
  const response = await fetch(`${apiBase}/api/quota`, {
    headers: { 'X-Device-Id': deviceKey },
    signal,
  })
  return readEnvelope<QuotaData>(response)
}

export interface StreamStoryOptions {
  deviceKey: string
  tier: Tier
  digits: number[]
  totalShakes: number
  totalGenerations: number
  signal: AbortSignal
  onMeta: (meta: MetaEvent) => void
  onDelta: (text: string) => void
}

interface SseBlock {
  event: string
  data: string
}function parseBlock(block: string): SseBlock | null {
  let event = 'message'
  const dataLines: string[] = []

  for (const line of block.split('\n')) {
    if (line === '' || line.startsWith(':')) {
      continue
    }
    if (line.startsWith('event:')) {
      event = line.slice('event:'.length).trim()
    } else if (line.startsWith('data:')) {
      dataLines.push(line.slice('data:'.length).replace(/^ /, ''))
    }
  }

  if (dataLines.length === 0) {
    return null
  }
  return { event, data: dataLines.join('\n') }
}

/**
 * POST /api/story/stream：解析 SSE。
 * meta 与 delta 通过回调增量推送，返回 done 事件作为最终结果；
 * 流内 error 与非 2xx 响应统一抛 ApiError。
 */
export async function streamStory(options: StreamStoryOptions): Promise<DoneEvent> {
  const response = await fetch(`${apiBase}/api/story/stream`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'text/event-stream',
      'X-Device-Id': options.deviceKey,
    },
    body: JSON.stringify({
      tier: options.tier,
      digits: options.digits,
      totalShakes: options.totalShakes,
      totalGenerations: options.totalGenerations,
    }),
    signal: options.signal,
  })

  if (!response.ok) {
    // 建流前的失败（配额不足/参数非法/锁冲突）是普通 JSON 包装体
    await readEnvelope<unknown>(response)
    throw new ApiError(response.status, 'INTERNAL_ERROR', '服务开小差了，请稍后重试')
  }
  if (response.body === null) {
    throw new ApiError(502, 'UPSTREAM_ERROR', '生成服务暂时不可用，请重试')
  }

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  const state: { done: DoneEvent | null; failure: ApiError | null } = {
    done: null,
    failure: null,
  }
  let buffer = ''

  const handleBlock = (block: string) => {
    const parsed = parseBlock(block)
    if (parsed === null) {
      return
    }

    if (parsed.event === 'meta') {
      options.onMeta(JSON.parse(parsed.data) as MetaEvent)
      return
    }
    if (parsed.event === 'delta') {
      options.onDelta((JSON.parse(parsed.data) as { text: string }).text)
      return
    }
    if (parsed.event === 'done') {
      state.done = JSON.parse(parsed.data) as DoneEvent
      return
    }
    if (parsed.event === 'error') {
      const failure = JSON.parse(parsed.data) as StoryErrorEvent
      state.failure = new ApiError(502, failure.code, failure.message)
    }
  }

  try {
    while (state.done === null && state.failure === null) {
      const { value, done: streamEnded } = await reader.read()
      if (streamEnded) {
        buffer += decoder.decode()
        break
      }
      buffer += decoder.decode(value, { stream: true })
      buffer = buffer.replace(/\r\n?/g, '\n')

      let boundary = buffer.indexOf('\n\n')
      while (boundary >= 0 && state.done === null && state.failure === null) {
        handleBlock(buffer.slice(0, boundary))
        buffer = buffer.slice(boundary + 2)
        boundary = buffer.indexOf('\n\n')
      }
    }
  } finally {
    void reader.cancel().catch(() => undefined)
  }

  if (state.failure !== null) {
    throw state.failure
  }
  if (state.done === null) {
    throw new ApiError(499, 'STREAM_ABORTED', '连接中断了，请重试')
  }
  return state.done
}

/** GET /api/history：当前设备的历史记录与累计统计；cursor 为空表示第一页。 */
export async function fetchHistory(
  deviceKey: string,
  cursor: string | null,
  signal?: AbortSignal,
): Promise<HistoryPage> {
  const params = new URLSearchParams({ deviceKey })
  if (cursor !== null) {
    params.set('cursor', cursor)
  }
  const response = await fetch(`${apiBase}/api/history?${params.toString()}`, {
    headers: { 'X-Device-Id': deviceKey },
    signal,
  })
  return readEnvelope<HistoryPage>(response)
}

/** GET /api/story/:id：按对外故事 ID 取完整故事。 */
export async function fetchStory(
  deviceKey: string,
  storyId: string,
  signal?: AbortSignal,
): Promise<StoryDetail> {
  const response = await fetch(`${apiBase}/api/story/${encodeURIComponent(storyId)}`, {
    headers: { 'X-Device-Id': deviceKey },
    signal,
  })
  return readEnvelope<StoryDetail>(response)
}

/** POST /api/share：生成分享文案；shareId 复用故事 ID，重复调用结果一致。 */
export async function createShare(deviceKey: string, storyId: string): Promise<ShareLink> {
  const response = await fetch(`${apiBase}/api/share`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-Device-Id': deviceKey,
    },
    body: JSON.stringify({ storyId }),
  })
  return readEnvelope<ShareLink>(response)
}

/** GET /api/share/:shareId：公开读取分享数据，不需要设备身份。 */
export async function fetchShare(shareId: string, signal?: AbortSignal): Promise<ShareData> {
  const response = await fetch(`${apiBase}/api/share/${encodeURIComponent(shareId)}`, { signal })
  return readEnvelope<ShareData>(response)
}
