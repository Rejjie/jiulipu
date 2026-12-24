import { useEffect, useState } from 'react'

/** 极简 hash 路由，避免为三个页面引入路由库。 */
export type Route =
  | { name: 'home' }
  | { name: 'history' }
  | { name: 'share'; shareId: string }

export function parseRoute(hash: string): Route {
  const segments = hash
    .replace(/^#/, '')
    .split('/')
    .filter((segment) => segment.length > 0)

  if (segments.length === 0) {
    return { name: 'home' }
  }
  if (segments[0] === 'history') {
    return { name: 'history' }
  }
  if (segments[0] === 's' && segments.length > 1) {
    return { name: 'share', shareId: decodeURIComponent(segments[1]) }
  }
  return { name: 'home' }
}

/** 监听 hashchange 并返回当前路由。 */
export function useRoute(): Route {
  const [route, setRoute] = useState<Route>(() => parseRoute(window.location.hash))

  useEffect(() => {
    const handleHashChange = () => {
      setRoute(parseRoute(window.location.hash))
      window.scrollTo({ top: 0 })
    }
    window.addEventListener('hashchange', handleHashChange)
    return () => window.removeEventListener('hashchange', handleHashChange)
  }, [])

  return route
}

/** 站内跳转，参数为 `#` 后的路径，如 `/history`。 */
export function navigate(path: string): void {
  window.location.hash = path
}

/** 分享链接的绝对地址，供复制到剪贴板。 */
export function shareURL(shareId: string): string {
  const { origin, pathname } = window.location
  return `${origin}${pathname}#/s/${shareId}`
}
