import type { Tier } from '../types'

interface TierPickerProps {
  tier: Tier
  disabled: boolean
  onChange: (tier: Tier) => void
}

const OPTIONS: { tier: Tier; label: string }[] = [
  { tier: 1, label: '12 个·轻' },
  { tier: 2, label: '20 个·中' },
  { tier: 3, label: '32 个·疯' },
]

export function TierPicker({ tier, disabled, onChange }: TierPickerProps) {
  return (
    <div className="flex flex-wrap items-center gap-2" role="group" aria-label="选择数字档位">
      {OPTIONS.map((option) => {
        const selected = option.tier === tier
        return (
          <button
            key={option.tier}
            type="button"
            aria-pressed={selected}
            disabled={disabled}
            onClick={() => onChange(option.tier)}
            className={[
              'rounded-full border px-5 py-2 text-sm transition',
              'disabled:cursor-not-allowed disabled:opacity-40',
              selected
                ? 'border-paper bg-paper font-semibold text-ink'
                : 'border-paper/20 text-paper/70 hover:border-paper/45 hover:text-paper',
            ].join(' ')}
          >
            {option.label}
          </button>
        )
      })}
    </div>
  )
}
