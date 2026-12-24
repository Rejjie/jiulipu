import type { MetaEvent, Phase, Segment } from '../types'

interface StoryPanelProps {
  phase: Phase
  story: string
  segments: Segment[] | null
  meta: MetaEvent | null
  error: string | null
  onRetry: () => void
}

const LOADING_COPY = '正在把 991 次电影塞进 128 岁的人生……'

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

function LevelBadge({ meta }: { meta: MetaEvent }) {
  return (
    <div className="flex flex-wrap items-center gap-2 text-xs sm:text-sm">
      <span className="rounded-full border border-acid/35 bg-acid/10 px-3 py-1 font-semibold text-acid">
        L{meta.level} {meta.levelName}
      </span>
      <span className="text-paper/40">
        离谱值 <span className="tabular-nums text-paper/70">{meta.absurdValue}</span>
      </span>
    </div>
  )
}

export function StoryPanel({ phase, story, segments, meta, error, onRetry }: StoryPanelProps) {
  const generating = phase === 'generating'
  const showStory = story.length > 0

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
          {generating ? (
            <div className="space-y-2">
              <div className="flex items-center gap-2 text-xs text-paper/50 sm:text-sm">
                <span className="h-3 w-3 animate-spin rounded-full border border-paper/25 border-t-acid" />
                {LOADING_COPY}
              </div>
              <div className="h-px overflow-hidden bg-paper/10">
                <div className="bar-slide h-px w-1/3 bg-acid/70" />
              </div>
            </div>
          ) : (
            meta !== null && <LevelBadge meta={meta} />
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
          {phase === 'idle' ? '先选个档位，摇一串数字' : '点「就离谱」，故事就出现在这里'}
        </p>
      )}
    </section>
  )
}
