import { apiBase } from './api'

/** 前端可上报的埋点事件；生成成功/失败与历史曝光由后端自行记录。 */
export type TrackEvent = 'shake' | 'save_image'

/**
 * 上报埋点：优先 sendBeacon，不阻塞交互；任何失败都静默忽略。
 * 事件只用于计数，不携带故事正文与设备身份。
 */
export function track(event: TrackEvent, tier?: number): void {
  const payload = JSON.stringify(tier === undefined ? { event } : { event, tier })
  const url = `${apiBase}/api/events`

  if (typeof navigator.sendBeacon === 'function') {
    const queued = navigator.sendBeacon(url, new Blob([payload], { type: 'application/json' }))
    if (queued) {
      return
    }
  }

  void fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: payload,
    keepalive: true,
  }).catch(() => undefined)
}
