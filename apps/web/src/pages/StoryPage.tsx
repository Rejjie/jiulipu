import { useEffect, useState } from 'react'

import { ResultSection } from '../components/ResultSection'
import { ApiError, fetchShare } from '../lib/api'
import type { ShareData, StoryCardData } from '../types'

interface StoryPageProps {
  shareId: string
}

function toCardData(data: ShareData): StoryCardData {
  return {
    storyId: data.storyId,
    tier: data.tier,
    digits: data.digits,
    segments: data.segments,
    story: data.story,
    level: data.level,
    levelName: data.levelName,
    absurdValue: data.absurdValue,
    createdAt: data.createdAt,
  }
}

function shareErrorMessage(error: unknown): string {
  if (error instanceof ApiError && error.code === 'STORY_NOT_FOUND') {
    return '这条故事找不到了'
  }
  return '故事没加载出来，稍后再试'
}

export function StoryPage({ shareId }: StoryPageProps) {
  const [data, setData] = useState<ShareData | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    setLoading(true)
    setData(null)
    setError(null)

    fetchShare(shareId, controller.signal)
      .then(setData)
      .catch((caught: unknown) => {
        if (!controller.signal.aborted) {
          setError(shareErrorMessage(caught))
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false)
        }
      })

    return () => controller.abort()
  }, [shareId])

  return (
    <div className="min-h-screen">
      <div className="mx-auto flex w-full max-w-3xl flex-col gap-7 px-6 py-10 sm:px-8 sm:py-14">
        <header className="flex items-start justify-between gap-4">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">就离谱</h1>
            <p className="mt-2 text-sm text-paper/50">别人摇出来的一段离谱</p>
          </div>
          <a
            href="#/"
            className="shrink-0 rounded-full bg-acid px-4 py-2 text-xs font-semibold text-ink transition hover:bg-acid/85 sm:text-sm"
          >
            我也要摇一串
          </a>
        </header>

        {loading ? (
          <p className="rounded-2xl border border-paper/12 px-4 py-10 text-center text-sm text-paper/40">
            正在翻出这段故事…
          </p>
        ) : error !== null ? (
          <div className="space-y-4 rounded-2xl border border-paper/12 px-4 py-10 text-center">
            <p className="text-sm text-ember">{error}</p>
            <a href="#/" className="text-xs text-paper/45 underline underline-offset-4">
              去摇一串新的
            </a>
          </div>
        ) : (
          data !== null && <ResultSection data={toCardData(data)} />
        )}
      </div>
    </div>
  )
}
