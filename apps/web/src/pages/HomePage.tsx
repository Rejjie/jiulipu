import { useCallback, useEffect, useRef, useState } from 'react'

import { DigitBoard } from '../components/DigitBoard'
import { QuotaBar } from '../components/QuotaBar'
import { ResultSection } from '../components/ResultSection'
import { StoryPanel } from '../components/StoryPanel'
import { TierPicker } from '../components/TierPicker'
import { ApiError, fetchQuota, streamStory } from '../lib/api'
import { getDeviceKey } from '../lib/deviceKey'
import { generateDigits, TIER_SIZE } from '../lib/digits'
import { track } from '../lib/track'
import type { MetaEvent, Phase, QuotaData, Segment, StoryCardData, Tier } from '../types'

const LOADING_BUTTON_COPY = '正在离谱…'

/** 错误码/状态码到用户文案的映射，按任务卡口径，不透传后端 message。 */
function toFriendlyError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'RATE_LIMITED') {
      return '请求太频繁，歇一会儿再试'
    }
    if (error.status === 429 || error.code === 'QUOTA_EXCEEDED') {
      return '今天离谱够了，明天再来'
    }
    if (error.code === 'UPSTREAM_ERROR' || error.status === 502) {
      return 'AI 走神了，再试一次（不扣次数）'
    }
    if (error.code === 'GENERATION_IN_PROGRESS') {
      return '上一个故事还在生成，稍等一下'
    }
    if (error.code === 'CONTENT_INVALID') {
      return '这次没写好，再试一次（不扣次数）'
    }
    if (error.code === 'INVALID_DEVICE_ID') {
      return '设备标识异常，刷新页面后再试'
    }
  }
  return '服务开小差了，稍后再试（不扣次数）'
}

function isQuotaError(error: unknown): boolean {
  return error instanceof ApiError && (error.status === 429 || error.code === 'QUOTA_EXCEEDED')
}

export function HomePage() {
  const [deviceKey] = useState(() => getDeviceKey())
  const [tier, setTier] = useState<Tier>(1)
  const [digits, setDigits] = useState<number[]>([])
  const [rollToken, setRollToken] = useState(0)
  const [phase, setPhase] = useState<Phase>('idle')
  const [shakes, setShakes] = useState(0)
  const [generations, setGenerations] = useState(0)
  const [quota, setQuota] = useState<QuotaData | null>(null)
  const [story, setStory] = useState('')
  const [segments, setSegments] = useState<Segment[] | null>(null)
  const [meta, setMeta] = useState<MetaEvent | null>(null)
  const [createdAt, setCreatedAt] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  /** 摇号动画结束后自动接着生成，供「再离谱一次」串联使用。 */
  const [autoGenerate, setAutoGenerate] = useState(false)

  const abortRef = useRef<AbortController | null>(null)

  const refreshQuota = useCallback(async () => {
    try {
      setQuota(await fetchQuota(deviceKey))
    } catch {
      // 次数只用于展示，生成结果以服务端返回的 remaining 为准
    }
  }, [deviceKey])

  useEffect(() => {
    const controller = new AbortController()
    fetchQuota(deviceKey, controller.signal)
      .then(setQuota)
      .catch(() => undefined)
    return () => controller.abort()
  }, [deviceKey])

  useEffect(() => () => abortRef.current?.abort(), [])

  const remaining = quota?.remaining ?? null
  const outOfQuota = remaining !== null && remaining <= 0
  const busy = phase === 'rolling' || phase === 'generating'

  const canShake = !busy
  const canGenerate =
    (phase === 'rolled' || phase === 'failed') && digits.length === TIER_SIZE[tier] && !outOfQuota

  const runGenerate = useCallback(
    async (sourceDigits: number[]) => {
      const controller = new AbortController()
      abortRef.current = controller

      setPhase('generating')
      setStory('')
      setSegments(null)
      setMeta(null)
      setCreatedAt(null)
      setError(null)
      setAutoGenerate(false)

      try {
        const result = await streamStory({
          deviceKey,
          tier,
          digits: sourceDigits,
          totalShakes: shakes,
          totalGenerations: generations,
          signal: controller.signal,
          onMeta: (event) => {
            setMeta(event)
            setQuota((current) => (current ? { ...current, remaining: event.remaining } : current))
          },
          onDelta: (text) => setStory((current) => current + text),
        })

        // done 事件是最终真相：用它覆盖拼接结果与 segments
        setStory(result.story)
        setSegments(result.segments)
        setCreatedAt(result.createdAt)
        setMeta({
          storyId: result.storyId,
          level: result.level,
          levelName: result.levelName,
          absurdValue: result.absurdValue,
          tier,
          digitCount: sourceDigits.length,
          remaining: result.remaining,
        })
        setQuota((current) => (current ? { ...current, remaining: result.remaining } : current))
        setGenerations((count) => count + 1)
        setPhase('done')
        void refreshQuota()
      } catch (caught) {
        if (controller.signal.aborted) {
          return
        }
        if (isQuotaError(caught)) {
          setQuota((current) => (current ? { ...current, remaining: 0 } : current))
        }
        setError(toFriendlyError(caught))
        setPhase('failed')
        void refreshQuota()
      } finally {
        if (abortRef.current === controller) {
          abortRef.current = null
        }
      }
    },
    [deviceKey, tier, shakes, generations, refreshQuota],
  )

  const handleShake = () => {
    if (!canShake) {
      return
    }
    setDigits(generateDigits(tier))
    setRollToken((token) => token + 1)
    setShakes((count) => count + 1)
    track('shake', tier)
    setPhase('rolling')
    setStory('')
    setSegments(null)
    setMeta(null)
    setCreatedAt(null)
    setError(null)
  }

  const handleRollEnd = useCallback(() => {
    setPhase((current) => (current === 'rolling' ? 'rolled' : current))
  }, [])

  // 摇号动画结束后接上生成，保证「再离谱一次」是一键完成。
  useEffect(() => {
    if (!autoGenerate || phase !== 'rolled') {
      return
    }
    setAutoGenerate(false)
    void runGenerate(digits)
  }, [autoGenerate, phase, digits, runGenerate])

  const handleTierChange = (nextTier: Tier) => {
    if (nextTier === tier || busy) {
      return
    }
    setTier(nextTier)
    setDigits([])
    setPhase('idle')
    setStory('')
    setSegments(null)
    setMeta(null)
    setCreatedAt(null)
    setError(null)
  }

  const handleGenerate = () => {
    if (!canGenerate) {
      return
    }
    void runGenerate(digits)
  }

  const handleAgain = () => {
    if (busy || outOfQuota) {
      return
    }
    setDigits(generateDigits(tier))
    setRollToken((token) => token + 1)
    setShakes((count) => count + 1)
    track('shake', tier)
    setStory('')
    setSegments(null)
    setMeta(null)
    setCreatedAt(null)
    setError(null)
    setPhase('rolling')
    setAutoGenerate(true)
  }

  const cardData: StoryCardData | null =
    phase === 'done' && segments !== null && meta !== null && story.length > 0
      ? {
          storyId: meta.storyId,
          tier: meta.tier,
          digits,
          segments,
          story,
          level: meta.level,
          levelName: meta.levelName,
          absurdValue: meta.absurdValue,
          createdAt,
        }
      : null

  return (
    <div className="min-h-screen">
      <div className="mx-auto flex w-full max-w-3xl flex-col gap-9 px-6 py-10 sm:px-8 sm:py-14">
        <header className="flex items-start justify-between gap-4">
          <div>
            <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">就离谱</h1>
            <p className="mt-2 text-sm text-paper/55 sm:text-base">
              摇一串数字，看它能离谱成什么样
            </p>
          </div>
          <div className="flex shrink-0 items-center gap-3">
            <a
              href="#/history"
              className="text-xs text-paper/45 transition hover:text-paper/85 sm:text-sm"
            >
              历史
            </a>
            <QuotaBar remaining={remaining} />
          </div>
        </header>

        <main className="flex flex-col gap-9">
          <section className="space-y-4">
            <h2 className="text-xs font-medium uppercase tracking-[0.2em] text-paper/35">档位</h2>
            <TierPicker tier={tier} disabled={busy} onChange={handleTierChange} />
          </section>

          <section className="space-y-4">
            <div className="flex items-center justify-between gap-4">
              <h2 className="text-xs font-medium uppercase tracking-[0.2em] text-paper/35">
                {digits.length > 0 ? `已摇出 ${digits.length} 个` : `${TIER_SIZE[tier]} 个数字`}
              </h2>
              <button
                type="button"
                onClick={handleShake}
                disabled={!canShake}
                className="rounded-full border border-paper/25 px-5 py-2 text-sm text-paper/85 transition hover:border-paper/55 hover:text-paper disabled:cursor-not-allowed disabled:opacity-40"
              >
                {phase === 'rolling' ? '正在摇…' : '摇一串'}
              </button>
            </div>
            <DigitBoard digits={digits} rollToken={rollToken} onRollEnd={handleRollEnd} />
          </section>

          <section className="space-y-4">
            <button
              type="button"
              onClick={handleGenerate}
              disabled={!canGenerate}
              className="w-full rounded-full bg-acid px-6 py-3.5 text-base font-semibold text-ink transition hover:bg-acid/85 disabled:cursor-not-allowed disabled:bg-paper/15 disabled:text-paper/40"
            >
              {phase === 'generating' ? LOADING_BUTTON_COPY : '就离谱'}
            </button>

            {cardData !== null ? (
              <ResultSection
                data={cardData}
                deviceKey={deviceKey}
                onAgain={handleAgain}
                againDisabled={busy || outOfQuota}
              />
            ) : (
              <StoryPanel
                phase={phase}
                story={story}
                segments={segments}
                meta={meta}
                error={error}
                onRetry={handleGenerate}
              />
            )}
          </section>
        </main>
      </div>
    </div>
  )
}
