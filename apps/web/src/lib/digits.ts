import type { Tier } from '../types'

/** 档位数量：一档 12、二档 20、三档 32（docs/SPEC.md §3.1）。 */
export const TIER_SIZE: Record<Tier, number> = { 1: 12, 2: 20, 3: 32 }

/**
 * 梗数字池：SPEC §3.2 冻结池（233/666/888/999/404/520）合并任务卡新增的 250/996。
 * 任务卡里的 1314 超出 0–999 取值上限，不入池。
 */
const MEME_POOL = [233, 250, 404, 520, 666, 888, 996, 999] as const

/** 每档梗数字最多命中 2 个。 */
const MEME_COUNT = 2

/** 重复位上限：一档 ≤1、二档 ≤3、三档 ≤4（占该档数量不超过 15%）。 */
const REPEAT_LIMIT: Record<Tier, number> = { 1: 1, 2: 3, 3: 4 }

/** 极端值出现概率；0 与 999 各最多 1 个，1 仅作低概率点缀。 */
const EXTREME_CHANCE = { zero: 0.5, max: 0.5, one: 0.25 }

const MIN_VALUE = 0
const MAX_VALUE = 999

type Rng = () => number

function randInt(rng: Rng, min: number, max: number): number {
  return min + Math.floor(rng() * (max - min + 1))
}

function shuffle<T>(list: readonly T[], rng: Rng): T[] {
  const result = [...list]
  for (let i = result.length - 1; i > 0; i -= 1) {
    const j = randInt(rng, 0, i)
    const current = result[i]
    result[i] = result[j]
    result[j] = current
  }
  return result
}

/**
 * 生成一整串数字：基础随机值 + 重复位 + 梗数字 + 极端值，最后整体打散。
 * 纯函数（可注入 rng），保证去重后仍满足各档保底数量（6/10/16）。
 */
export function generateDigits(tier: Tier, rng: Rng = Math.random): number[] {
  const size = TIER_SIZE[tier]
  const repeatCount = REPEAT_LIMIT[tier]
  const used = new Set<number>()
  const values: number[] = []

  const seed = (value: number) => {
    if (used.has(value)) {
      return
    }
    used.add(value)
    values.push(value)
  }

  shuffle(MEME_POOL, rng)
    .slice(0, MEME_COUNT)
    .forEach(seed)

  if (rng() < EXTREME_CHANCE.zero) {
    seed(0)
  }
  if (rng() < EXTREME_CHANCE.max) {
    seed(MAX_VALUE)
  }
  if (rng() < EXTREME_CHANCE.one) {
    seed(1)
  }

  // 基础池：均匀随机且不重复，把重复额度全部留给下面的重复位
  const baseCount = size - repeatCount
  while (values.length < baseCount) {
    seed(randInt(rng, MIN_VALUE, MAX_VALUE))
  }

  // 重复位：复用已有数值，数量守住档位上限
  const repeatSource = shuffle(values, rng)
  for (let i = 0; i < repeatCount; i += 1) {
    values.push(repeatSource[i % repeatSource.length])
  }

  return shuffle(values, rng)
}
