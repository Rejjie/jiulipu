const STORAGE_KEY = 'jiulipu.deviceKey'

/** 后端按 UUID v4 校验设备标识，非法格式会导致 400 INVALID_DEVICE_ID。 */
const UUID_V4 = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i

function createUuidV4(): string {
  if (typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  bytes[6] = (bytes[6] & 0x0f) | 0x40
  bytes[8] = (bytes[8] & 0x3f) | 0x80
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}

/** 读取或首次生成匿名设备 ID；localStorage 不可用时退化为仅本次会话有效。 */
export function getDeviceKey(): string {
  try {
    const saved = window.localStorage.getItem(STORAGE_KEY)
    if (saved && UUID_V4.test(saved)) {
      return saved
    }
  } catch {
    // 隐私模式下 localStorage 可能不可读，继续走生成分支
  }

  const key = createUuidV4()
  try {
    window.localStorage.setItem(STORAGE_KEY, key)
  } catch {
    // 写入失败时仅本次会话可用，不影响生成
  }
  return key
}
