/** 每篇故事固定的数字个数，与后端 services.DigitsPerStory 保持一致。 */
export const DIGITS_PER_STORY = 10

/**
 * 梗数字池：SPEC §3.2 冻结池（233/666/888/999/404/520）合并任务卡新增的 250/996。
 * 任务卡里的 1314 超出 0–999 取值上限，不入池。
 */
const MEME_POOL = [233, 250, 404, 520, 666, 888, 996, 999] as const

/** 每串梗数字最多命中 2 个。 */
const MEME_COUNT = 2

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
 * 生成一整串数字：梗数字 + 极端值 + 随机补足，固定 10 个且互不重复，最后整体打散。
 * 纯函数（可注入 rng），与后端“固定 10 位、不可重复”的输入校验保持一致。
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

  if (rng() < EXTREME_CHANCE.zero) {
    seed(0)
  }
  if (rng() < EXTREME_CHANCE.max) {
    seed(MAX_VALUE)
  }
  if (rng() < EXTREME_CHANCE.one) {
    seed(1)
  }

  while (values.length < DIGITS_PER_STORY) {
    seed(randInt(rng, MIN_VALUE, MAX_VALUE))
  }

  return shuffle(values, rng)
}
