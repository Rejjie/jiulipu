/** 时间与文本格式化，统一走浏览器本地时区。 */

function pad(value: number): string {
  return value.toString().padStart(2, '0')
}

/** RFC3339 → `YYYY-MM-DD HH:mm`；无法解析时原样返回。 */
export function formatDateTime(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return iso
  }
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

/** RFC3339 → `YYYY.MM.DD`，用于结果卡片页脚。 */
export function formatDate(iso: string | null): string {
  if (iso === null) {
    return ''
  }
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  return `${date.getFullYear()}.${pad(date.getMonth() + 1)}.${pad(date.getDate())}`
}

/** `YYYY-MM-DD` → `MM-DD`；直接切片，不经过 Date，避免时区偏移。 */
export function formatMonthDay(date: string): string {
  return date.length >= 10 ? date.slice(5) : date
}
