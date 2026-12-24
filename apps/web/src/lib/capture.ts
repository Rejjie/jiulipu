import { toPng } from 'html-to-image'

/** 卡片固定 3:4 画布，导出时按 1.5 倍像素比得到 1080×1440。 */
export const CARD_WIDTH = 720
export const CARD_HEIGHT = 960
export const CARD_BACKGROUND = '#0b0b0d'

/**
 * 把结果卡片导出为 PNG 并触发下载。
 * 颜色全部走显式 hex，避免 Tailwind 的 oklch 变量在截图时丢色。
 */
export async function saveCardAsPng(node: HTMLElement, fileName: string): Promise<void> {
  await document.fonts.ready

  const dataUrl = await toPng(node, {
    width: CARD_WIDTH,
    height: CARD_HEIGHT,
    pixelRatio: 1.5,
    backgroundColor: CARD_BACKGROUND,
    cacheBust: true,
  })

  const link = document.createElement('a')
  link.download = fileName
  link.href = dataUrl
  link.click()
}

/** 复制文本，剪贴板不可用时回落到临时 textarea。 */
export async function copyText(text: string): Promise<boolean> {
  if (navigator.clipboard !== undefined) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch {
      // 非安全上下文或权限被拒，继续走回落方案
    }
  }

  try {
    const area = document.createElement('textarea')
    area.value = text
    area.style.position = 'fixed'
    area.style.top = '0'
    area.style.opacity = '0'
    document.body.appendChild(area)
    area.select()
    const copied = document.execCommand('copy')
    document.body.removeChild(area)
    return copied
  } catch {
    return false
  }
}

/** 下载文件名带上等级，便于分享后一眼识别。 */
export function cardFileName(level: number, storyId: string): string {
  return `jiulipu-L${level}-${storyId}.png`
}
