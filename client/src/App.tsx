import { useAppStore } from './store/appStore'
import { Lobby } from './components/Lobby/Lobby'
import { Room } from './components/Room/Room'
import { GameCanvas } from './components/Game/GameCanvas'
import { HUD } from './components/Game/HUD'

function App() {
  const currentPage = useAppStore(state => state.currentPage)
  const roomState = useAppStore(state => state.roomState)
  
  console.log('Current page:', currentPage, 'Room state:', roomState)
  
  // 如果在房间页面但没有房间状态，返回大厅
  if (currentPage === 'room' && !roomState) {
    useAppStore.setState({ currentPage: 'lobby' })
    return <Lobby />
  }
  
  switch (currentPage) {
    case 'lobby':
      return <Lobby />
    
    case 'room':
      return <Room />
    
    case 'game':
      return (
        <div className="min-h-screen bg-[#0a0a0a] flex flex-col items-center justify-center p-8 gap-4">
          <h1 className="text-3xl text-[#00ff88] font-mono text-shadow-[0_0_10px_#00ff88,0_0_20px_#00ff88]">
            霓虹贪吃蛇
          </h1>
          <HUD />
          <GameCanvas />
        </div>
      )
    
    default:
      return <Lobby />
  }
}

export default App
