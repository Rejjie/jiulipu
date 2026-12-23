import { useEffect, useRef, useState } from 'react'

interface DigitBoardProps {
  digits: number[]
  rollToken: number
  onRollEnd: () => void
}

/** 每格从 55ms 一跳逐步拉长到约 260ms 一跳，形成滚轮减速。 */
const BASE_INTERVAL = 55
const SLOWDOWN_SPAN = 205
/** 第 i 格定稿时间：基础延迟 + 按序号错峰，让整串数字依次停住。 */
const SETTLE_BASE = 420
const SETTLE_STEP = 34
/** 状态推送节流，避免 32 格每帧都触发重渲染。 */
const PUSH_THROTTLE = 40

function prefersReducedMotion(): boolean {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

export function DigitBoard({ digits, rollToken, onRollEnd }: DigitBoardProps) {
  const [display, setDisplay] = useState<number[]>(digits)
  const [settled, setSettled] = useState<boolean[]>(() => digits.map(() => true))

  const onRollEndRef = useRef(onRollEnd)
  onRollEndRef.current = onRollEnd

  useEffect(() => {
    if (digits.length === 0) {
      setDisplay([])
      setSettled([])
      return
    }

    if (rollToken === 0 || prefersReducedMotion()) {
      setDisplay([...digits])
      setSettled(digits.map(() => true))
      onRollEndRef.current()
      return
    }

    const settleAt = digits.map((_, index) => SETTLE_BASE + index * SETTLE_STEP)
    const values = digits.map(() => Math.floor(Math.random() * 1000))
    const nextUpdateAt = digits.map(() => 0)
    const finished = digits.map(() => false)
    const startedAt = performance.now()
    let lastPush = 0
    let frame = 0

    setDisplay([...values])
    setSettled(digits.map(() => false))

    const tick = (now: number) => {
      const elapsed = now - startedAt
      let changed = false
      let allFinished = true

      for (let index = 0; index < digits.length; index += 1) {
        if (finished[index]) {
          continue
        }
        if (elapsed >= settleAt[index]) {
          finished[index] = true
          values[index] = digits[index]
          changed = true
          continue
        }

        allFinished = false
        if (elapsed >= nextUpdateAt[index]) {
          values[index] = Math.floor(Math.random() * 1000)
          const progress = elapsed / settleAt[index]
          nextUpdateAt[index] = elapsed + BASE_INTERVAL + SLOWDOWN_SPAN * progress * progress
          changed = true
        }
      }

      if (changed && now - lastPush >= PUSH_THROTTLE) {
        lastPush = now
        setDisplay([...values])
        setSettled([...finished])
      }

      if (allFinished) {
        setDisplay([...values])
        setSettled(digits.map(() => true))
        onRollEndRef.current()
        return
      }
      frame = requestAnimationFrame(tick)
    }

    frame = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(frame)
  }, [digits, rollToken])

  if (digits.length === 0) {
    return (
      <div className="flex min-h-[132px] items-center justify-center rounded-2xl border border-dashed border-paper/15 px-4 py-8">
        <p className="text-sm text-paper/35">点「摇一串」，这里会掉出一串数字</p>
      </div>
    )
  }

  return (
    <ul className="grid grid-cols-4 gap-2 sm:grid-cols-6" aria-label="当前数字串">
      {display.map((value, index) => (
        <li
          key={index}
          className={[
            'flex h-11 items-center justify-center rounded-full border font-mono text-base tabular-nums transition',
            settled[index]
              ? 'border-paper/20 bg-paper/[0.04] text-paper'
              : 'border-acid/30 bg-acid/[0.06] text-acid/70',
          ].join(' ')}
        >
          {value}
        </li>
      ))}
    </ul>
  )
}
