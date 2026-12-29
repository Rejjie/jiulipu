/** 数字串长度区间，与后端 services.MinDigitsPerStory / MaxDigitsPerStory 保持一致。 */
export const MIN_DIGITS = 7
export const MAX_DIGITS = 12

/**
 * 梗数字池：自带语义的数字，命中后由故事引擎绑成动作。
 * 82 是年份与酒，250 是骂人的量，502 是胶水，998 是报警与急诊，520/1314 是谐音，1945 是年份。
 */
const MEME_POOL = [82, 250, 502, 998, 520, 1314, 1945] as const

/** 每串梗数字最多命中 2 个。 */
const MEME_COUNT = 2

/** 极端值出现概率：区间两端各最多 1 个。 */
const EXTREME_CHANCE = { min: 0.35, max: 0.35 }

const MIN_VALUE = 0
const MAX_VALUE = 9999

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
 * 生成一整串数字：每次随机 7–12 个，梗数字 + 极端值 + 一个四位数 + 一个两三位数，最后整体打散。
 * 四位数负责把“房号/年份/金额”这类大尺子带进来，小数字负责“岁/斤/块”这类小尺子，
 * 两把尺子同时在场，故事才有量级可跳。全部互不重复。
 */
export function generateDigits(rng: Rng = Math.random): number[] {
  const total = randInt(rng, MIN_DIGITS, MAX_DIGITS)
  const values: number[] = []
  const used = new Set<number>()

  const seed = (value: number) => {
    if (used.has(value) || values.length >= total) {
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

  seed(randInt(rng, 1000, 9999))
  seed(randInt(rng, 10, 999))

  while (values.length < total) {
    seed(randInt(rng, MIN_VALUE, MAX_VALUE))
  }

  return shuffle(values, rng)
}
