interface QuotaBarProps {
  remaining: number | null
}

export function QuotaBar({ remaining }: QuotaBarProps) {
  const empty = remaining !== null && remaining <= 0

  return (
    <div className="shrink-0 rounded-full border border-paper/15 bg-paper/[0.03] px-4 py-2 text-xs sm:text-sm">
      {remaining === null ? (
        <span className="text-paper/45">今日剩余 -- 次</span>
      ) : empty ? (
        <span className="text-ember">今天离谱够了，明天再来</span>
      ) : (
        <span className="text-paper/60">
          今日剩余 <span className="font-semibold tabular-nums text-acid">{remaining}</span> 次
        </span>
      )}
    </div>
  )
}
