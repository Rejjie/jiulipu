import { useEffect, useRef, useState } from 'react'

import { cardFileName, copyText, saveCardAsPng } from '../lib/capture'
import { shareURL } from '../lib/router'
import { track } from '../lib/track'
import type { ShareLink, StoryCardData } from '../types'
import { createShare } from '../lib/api'
import { ResultCard } from './ResultCard'

interface ResultSectionProps {
  data: StoryCardData
  /** 有设备身份时才生成分享链接；分享页传空表示只读。 */
  deviceKey?: string
  /** 不传则隐藏「再离谱一次」，分享页用。 */
  onAgain?: () => void
  againDisabled?: boolean
}

type CopyState = 'idle' | 'ok' | 'fail'

const COPY_RESET_MS = 2000

/** 复制到剪贴板的正文：数字串 + 故事 + 产品落款。 */
function storyCopyText(data: StoryCardData): string {
  return `${data.digits.join(' ')}\n\n${data.story}\n\n—— 就离谱 · 数字瞎编机 · L${data.level} ${data.levelName}`
}

export function ResultSection({ data, deviceKey, onAgain, againDisabled = false }: ResultSectionProps) {
  const cardRef = useRef<HTMLDivElement>(null)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState<string | null>(null)
  const [copyState, setCopyState] = useState<CopyState>('idle')
  const [linkState, setLinkState] = useState<CopyState>('idle')
  const [shareLink, setShareLink] = useState<ShareLink | null>(null)

  useEffect(() => {
    if (deviceKey === undefined) {
      return
    }
    // 换故事时先清掉旧链接，避免短暂显示上一条的分享入口。
    setShareLink(null)
    // 分享链接失败不影响结果展示，静默隐藏入口即可。
    createShare(deviceKey, data.storyId)
      .then(setShareLink)
      .catch(() => setShareLink(null))
  }, [deviceKey, data.storyId])

  const handleSave = async () => {
    if (cardRef.current === null || saving) {
      return
    }
    setSaving(true)
    setSaveError(null)
    try {
      await saveCardAsPng(cardRef.current, cardFileName(data.level, data.storyId))
      track('save_image')
    } catch {
      setSaveError('图片没导出来，再点一次试试')
    } finally {
      setSaving(false)
    }
  }

  const handleCopy = async () => {
    setCopyState((await copyText(storyCopyText(data))) ? 'ok' : 'fail')
    window.setTimeout(() => setCopyState('idle'), COPY_RESET_MS)
  }

  const handleCopyLink = async () => {
    if (shareLink === null) {
      return
    }
    const text = `${shareLink.title}\n${shareLink.text}\n${shareURL(shareLink.shareId)}`
    setLinkState((await copyText(text)) ? 'ok' : 'fail')
    window.setTimeout(() => setLinkState('idle'), COPY_RESET_MS)
  }

  return (
    <section className="space-y-5">
      <ResultCard data={data} cardRef={cardRef} />

      <div className="flex flex-wrap items-center gap-3">
        {onAgain !== undefined && (
          <button
            type="button"
            onClick={onAgain}
            disabled={againDisabled}
            className="rounded-full bg-acid px-6 py-3 text-sm font-semibold text-ink transition hover:bg-acid/85 disabled:cursor-not-allowed disabled:bg-paper/15 disabled:text-paper/40"
          >
            再离谱一次
          </button>
        )}
        <button
          type="button"
          onClick={() => void handleSave()}
          disabled={saving}
          className="rounded-full border border-paper/25 px-5 py-2.5 text-sm text-paper/85 transition hover:border-paper/55 hover:text-paper disabled:cursor-not-allowed disabled:opacity-40"
        >
          {saving ? '正在导出…' : '保存图片'}
        </button>
        <button
          type="button"
          onClick={() => void handleCopy()}
          className="rounded-full border border-paper/25 px-5 py-2.5 text-sm text-paper/85 transition hover:border-paper/55 hover:text-paper"
        >
          {copyState === 'ok' ? '已复制' : copyState === 'fail' ? '复制失败' : '复制故事'}
        </button>
      </div>

      {saveError !== null && <p className="text-xs text-ember">{saveError}</p>}

      {shareLink !== null && (
        <button
          type="button"
          onClick={() => void handleCopyLink()}
          className="text-xs text-paper/45 underline decoration-paper/20 underline-offset-4 transition hover:text-paper/80"
        >
          {linkState === 'ok' ? '分享链接已复制' : linkState === 'fail' ? '复制失败，请重试' : '复制分享链接'}
        </button>
      )}
    </section>
  )
}
