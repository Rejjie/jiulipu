import { useEffect, useRef, useState } from 'react'
import type { RefObject } from 'react'

import { CARD_HEIGHT, CARD_WIDTH } from '../lib/capture'
import { formatDate } from '../lib/format'
import type { Segment, StoryCardData } from '../types'

/** 卡片配色全部写死为 hex，保证 html-to-image 导出时颜色一致。 */
const COLORS = {
  paper: '#f5f2ea',
  ink: '#0b0b0d',
  acid: '#d9f24c',
  muted: '#8f8b82',
  faint: '#6f6b64',
  line: 'rgba(245, 242, 234, 0.12)',
}

/** 数字胶囊配色，按顺序循环使用。 */
const CHIP_COLORS = ['#d9f24c', '#ff8a5c', '#7cd4ff', '#ff6ba9', '#b79bff', '#5eead4']

interface Typography {
  fontSize: number
  lineHeight: number
  budget: number
}

/** 按正文长度选择字号与可展示字符预算，保证正文落在 3:4 画布内。 */
function typographyFor(length: number): Typography {
  if (length <= 260) {
    return { fontSize: 25, lineHeight: 44, budget: 260 }
  }
  if (length <= 420) {
    return { fontSize: 22, lineHeight: 39, budget: 420 }
  }
  if (length <= 620) {
    return { fontSize: 19, lineHeight: 34, budget: 620 }
  }
  if (length <= 900) {
    return { fontSize: 17, lineHeight: 30, budget: 900 }
  }
  return { fontSize: 15, lineHeight: 27, budget: 1120 }
}

/** 数字胶囊随数量收缩，32 个数字也能排在画布内。 */
function chipStyle(count: number): { fontSize: number; padding: string } {
  if (count <= 12) {
    return { fontSize: 22, padding: '9px 15px' }
  }
  if (count <= 20) {
    return { fontSize: 19, padding: '8px 13px' }
  }
  return { fontSize: 16, padding: '6px 11px' }
}

/** 按字符预算裁剪片段，超出的部分以省略号收尾，避免半行被硬切。 */
function clipSegments(segments: Segment[], budget: number): Segment[] {
  let remaining = budget
  const clipped: Segment[] = []

  for (const segment of segments) {
    const characters = Array.from(segment.text)
    if (characters.length <= remaining) {
      clipped.push(segment)
      remaining -= characters.length
      continue
    }
    clipped.push({ type: segment.type, text: `${characters.slice(0, remaining).join('')}……` })
    return clipped
  }
  return clipped
}

function StoryBody({ segments, typography }: { segments: Segment[]; typography: Typography }) {
  return (
    <p
      style={{
        margin: 0,
        fontSize: typography.fontSize,
        lineHeight: `${typography.lineHeight}px`,
        color: '#e8e4da',
        whiteSpace: 'pre-wrap',
        wordBreak: 'break-word',
      }}
    >
      {segments.map((segment, index) =>
        segment.type === 'num' ? (
          <mark
            key={index}
            style={{
              background: COLORS.acid,
              color: COLORS.ink,
              padding: '0 4px',
              borderRadius: 4,
              fontWeight: 600,
            }}
          >
            {segment.text}
          </mark>
        ) : (
          <span key={index}>{segment.text}</span>
        ),
      )}
    </p>
  )
}

interface ResultCardProps {
  data: StoryCardData
  cardRef: RefObject<HTMLDivElement | null>
  /** 屏上预览按容器宽度等比缩放，导出始终使用 720×960 原始尺寸。 */
  scaleToFit?: boolean
}

export function ResultCard({ data, cardRef, scaleToFit = true }: ResultCardProps) {
  const frameRef = useRef<HTMLDivElement>(null)
  const [scale, setScale] = useState(1)

  useEffect(() => {
    const frame = frameRef.current
    if (!scaleToFit || frame === null) {
      setScale(1)
      return
    }

    const update = () => setScale(Math.min(1, frame.clientWidth / CARD_WIDTH))
    update()

    const observer = new ResizeObserver(update)
    observer.observe(frame)
    return () => observer.disconnect()
  }, [scaleToFit])

  const segments = data.segments.length > 0 ? data.segments : [{ type: 'text' as const, text: data.story }]
  const typography = typographyFor(Array.from(data.story).length)
  const visibleSegments = clipSegments(segments, typography.budget)
  const chip = chipStyle(data.digits.length)

  const card = (
    <div
      ref={cardRef}
      style={{
        width: CARD_WIDTH,
        height: CARD_HEIGHT,
        boxSizing: 'border-box',
        padding: '52px 56px 40px',
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
        background: COLORS.ink,
        backgroundImage:
          'radial-gradient(120% 70% at 50% -12%, rgba(217, 242, 76, 0.16), rgba(11, 11, 13, 0))',
        color: COLORS.paper,
        fontFamily: '"PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Noto Sans SC", sans-serif',
      }}
    >
      <div>
        <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between' }}>
          <span style={{ fontSize: 30, fontWeight: 700, letterSpacing: 2 }}>就离谱</span>
          <span style={{ fontSize: 13, letterSpacing: 3, color: COLORS.muted }}>摇号结果</span>
        </div>

        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginTop: 26 }}>
          {data.digits.map((digit, index) => (
            <span
              key={`${digit}-${index}`}
              style={{
                fontSize: chip.fontSize,
                padding: chip.padding,
                borderRadius: 999,
                border: `1px solid ${CHIP_COLORS[index % CHIP_COLORS.length]}`,
                color: CHIP_COLORS[index % CHIP_COLORS.length],
                lineHeight: 1.1,
                fontVariantNumeric: 'tabular-nums',
              }}
            >
              {digit}
            </span>
          ))}
        </div>
      </div>

      <div style={{ flex: '1 1 auto', display: 'flex', alignItems: 'center', padding: '28px 0' }}>
        <StoryBody segments={visibleSegments} typography={typography} />
      </div>

      <div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <span
            style={{
              fontSize: 15,
              fontWeight: 600,
              padding: '6px 14px',
              borderRadius: 999,
              background: COLORS.acid,
              color: COLORS.ink,
              letterSpacing: 1,
            }}
          >
            L{data.level} {data.levelName}
          </span>
          <span style={{ fontSize: 13, color: COLORS.muted }}>
            离谱值 {data.absurdValue} · {data.digits.length} 个数字
          </span>
        </div>

        <p style={{ margin: '18px 0 0', fontSize: 13, letterSpacing: 1, color: COLORS.faint }}>
          AI 生成 · 纯属虚构 · 仅供娱乐
        </p>

        <div
          style={{
            marginTop: 14,
            paddingTop: 14,
            borderTop: `1px solid ${COLORS.line}`,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            fontSize: 13,
            color: COLORS.muted,
          }}
        >
          <span>就离谱 · 数字瞎编机 · L{data.level}</span>
          <span>{formatDate(data.createdAt)}</span>
        </div>
      </div>
    </div>
  )

  if (!scaleToFit) {
    return card
  }

  return (
    <div ref={frameRef} style={{ width: '100%', maxWidth: CARD_WIDTH }}>
      <div
        style={{
          width: CARD_WIDTH * scale,
          height: CARD_HEIGHT * scale,
          overflow: 'hidden',
          borderRadius: 20 * scale,
        }}
      >
        <div style={{ transform: `scale(${scale})`, transformOrigin: 'top left' }}>{card}</div>
      </div>
    </div>
  )
}
