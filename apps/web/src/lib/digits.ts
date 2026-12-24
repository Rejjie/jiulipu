/** 每篇故事固定的数字个数，与后端 services.DigitsPerStory 保持一致。 */
export const DIGITS_PER_STORY = 10

/**
 * 梗数字池：全部落在 1–120 区间，命中后由故事引擎绑定成动作。
 */
const MEME_POOL = [66, 88, 99, 23, 42, 52, 77, 96] as const

/** 每串梗数字最多命中 2 个。 */
const MEME_COUNT = 2

/** 极端值出现概率：区间两端各最多 1 个。 */
const EXTREME_CHANCE = { min: 0.35, max: 0.35 }

const MIN_VALUE = 1
const MAX_VALUE = 120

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
 * 生成一整串数字：梗数字 + 区间端点 + 随机补足，固定 10 个且互不重复，最后整体打散。
 * 范围 1–120，与 docs/数字串生成故事.md 的调度指令一致。
 */
export function generateDigits(rng: Rng = Math.random): number[] {
  const values: number[] = []
  const used = new Set<number>()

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

  if (rng() < EXTREME_CHANCE.min) {
    seed(MIN_VALUE)
  }
  if (rng() < EXTREME_CHANCE.max) {
    seed(MAX_VALUE)
  }

  while (values.length < DIGITS_PER_STORY) {
    seed(randInt(rng, MIN_VALUE, MAX_VALUE))
  }

  return shuffle(values, rng)
}
