import { useRoute } from './lib/router'
import { HistoryPage } from './pages/HistoryPage'
import { HomePage } from './pages/HomePage'
import { StoryPage } from './pages/StoryPage'

export default function App() {
  const route = useRoute()

  if (route.name === 'history') {
    return <HistoryPage />
  }
  if (route.name === 'share') {
    return <StoryPage shareId={route.shareId} />
  }
  return <HomePage />
}
