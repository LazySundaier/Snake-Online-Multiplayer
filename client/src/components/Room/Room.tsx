import { useAppStore } from '../../store/appStore'
import { useWebSocket } from '../../hooks/useWebSocket'
import { PlayerList } from './PlayerList'
import { Settings } from './Settings'
import { Button } from '../Common/Button'

export function Room() {
  const { roomState } = useAppStore()
  const { send } = useWebSocket()
  
  if (!roomState) {
    return <div>加载中...</div>
  }
  
  const isHost = roomState.players.some(p => p.isHost)
  
  const handleStart = () => {
    if (roomState.players.length < 2) {
      alert('至少需要 2 名玩家')
      return
    }
    send('start_game', {})
  }
  
  const handleLeave = () => {
    send('leave_room', {})
  }
  
  return (
    <div className="min-h-screen bg-[#0a0a0a] flex items-center justify-center p-8">
      <div className="w-full max-w-2xl flex flex-col gap-6 p-6 border border-[#00ff88] bg-black/50">
        <div className="flex justify-between items-center">
          <h2 className="text-2xl text-[#00ff88] font-mono">
            房间 {roomState.id}
          </h2>
          <Button variant="secondary" onClick={handleLeave}>
            离开房间
          </Button>
        </div>
        
        <PlayerList players={roomState.players} />
        
        <Settings 
          settings={roomState.settings} 
          isHost={isHost} 
        />
        
        {isHost && (
          <Button size="lg" onClick={handleStart}>
            开始游戏
          </Button>
        )}
      </div>
    </div>
  )
}
