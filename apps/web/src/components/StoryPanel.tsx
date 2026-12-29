import { useEffect, useState } from 'react'

import type { Phase, Segment } from '../types'

interface StoryPanelProps {
  phase: Phase
  story: string
  segments: Segment[] | null
  error: string | null
  onRetry: () => void
}

const LOADING_COPY = '正在离谱中...'
/** 首 token 到达前按已等待时长切换文案，避免用户对着转圈不知进展。 */
const SLOW_COPY = 'AI 正在思考，稍等一下…'
const VERY_SLOW_COPY = 'AI 这次回得有点慢，马上就好'

function waitCopy(seconds: number): string {
  if (seconds >= 20) {
    return VERY_SLOW_COPY
  }
  if (seconds >= 8) {
    return SLOW_COPY
  }
  return LOADING_COPY
}

function SegmentBody({ segments }: { segments: Segment[] }) {
  return (
    <p className="whitespace-pre-wrap text-[15px] leading-8 text-paper/90 sm:text-base sm:leading-9">
      {segments.map((segment, index) =>
        segment.type === 'num' ? (
          <span key={index} className="mx-0.5 rounded bg-acid/15 px-1 font-semibold text-acid">
            {segment.text}
          </span>
        ) : (
          <span key={index}>{segment.text}</span>
        ),
      )}
    </p>
  )
}

export function StoryPanel({ phase, story, segments, error, onRetry }: StoryPanelProps) {
  const generating = phase === 'generating'
  const showStory = story.length > 0
  const [waited, setWaited] = useState(0)

  useEffect(() => {
    if (!generating || showStory) {
      setWaited(0)
      return
    }
    const timer = window.setInterval(() => setWaited((value) => value + 1), 1000)
    return () => window.clearInterval(timer)
  }, [generating, showStory])

  return (
    <section className="rounded-2xl border border-paper/12 bg-paper/[0.02] px-5 py-6 sm:px-6">
      {phase === 'failed' ? (
        <div className="space-y-4">
          <p className="text-[15px] leading-7 text-ember">{error ?? '这次没生成成功，再试一次'}</p>
          <button
            type="button"
            onClick={onRetry}
            className="rounded-full border border-paper/25 px-5 py-2 text-sm text-paper/80 transition hover:border-paper/50 hover:text-paper"
          >
            重试
          </button>
        </div>
      ) : generating || showStory ? (
        <div className="space-y-4">
          {generating && (
            <div className="space-y-2">
              <div className="flex items-center gap-2 text-xs text-paper/50 sm:text-sm">
                <span className="h-3 w-3 animate-spin rounded-full border border-paper/25 border-t-acid" />
                {waitCopy(waited)}
              </div>
              <div className="h-px overflow-hidden bg-paper/10">
                <div className="bar-slide h-px w-1/3 bg-acid/70" />
              </div>
            </div>
          )}

          <div aria-live="polite" aria-busy={generating}>
            {segments !== null && segments.length > 0 && !generating ? (
              <SegmentBody segments={segments} />
            ) : (
              <p className="whitespace-pre-wrap text-[15px] leading-8 text-paper/90 sm:text-base sm:leading-9">
                {story}
                {generating && <span className="caret-blink ml-0.5 text-acid">▌</span>}
              </p>
            )}
          </div>
        </div>
      ) : (
        <p className="text-sm text-paper/35">
          {phase === 'idle' ? '先摇一串数字' : '点「就离谱」，故事就出现在这里'}
        </p>
      )}
    </section>
  )
}
