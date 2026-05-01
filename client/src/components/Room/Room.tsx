import { useAppStore } from '../../store/appStore'
import { useWebSocket } from '../../hooks/useWebSocket'
import { PlayerList } from './PlayerList'
import { Settings } from './Settings'
import { Button } from '../Common/Button'
import { getDeviceId } from '../../utils/deviceId'

export function Room() {
  const roomState = useAppStore(state => state.roomState)
  const { send } = useWebSocket()
  
  const handleStart = () => {
    if (!roomState) {
      return
    }
    
    const canStart = roomState.players.length >= 2 && 
                     roomState.players.every(p => p.isReady)
    
    if (!canStart) {
      return
    }
    send('start_game', { roomId: roomState.id })
  }
  
  const handleLeave = () => {
    console.log('Sending leave_room message')
    send('leave_room', { roomId: roomState?.id })
    // 不要立即清除状态，等待服务器的destroyed通知
    // 服务器会发送destroyed通知，客户端收到后会自动跳转到大厅
  }
  
  // 如果没有房间状态，显示返回大厅按钮
  if (!roomState) {
    return (
      <div className="min-h-screen bg-[#0a0a0a] flex items-center justify-center">
        <Button onClick={() => useAppStore.setState({ currentPage: 'lobby' })}>
          返回大厅
        </Button>
      </div>
    )
  }
  
  const deviceId = getDeviceId()
  const myPlayer = roomState.players.find(p => p.id === deviceId || p.deviceId === deviceId)
  const isHost = myPlayer?.isHost ?? false
  const canStart = roomState.players.length >= 2 && 
                   roomState.players.every(p => p.isReady)
  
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
        
        {isHost ? (
          <Button 
            size="lg" 
            onClick={handleStart}
            disabled={!canStart}
            className="w-full"
          >
            {roomState.players.some(p => !p.isReady) 
              ? '等待所有玩家准备' 
              : '开始游戏'}
          </Button>
        ) : (
          <Button 
            size="lg" 
            onClick={() => send('player_confirm', { roomId: roomState.id })}
            disabled={myPlayer?.isReady}
            className="w-full"
            variant={myPlayer?.isReady ? 'secondary' : 'primary'}
          >
            {myPlayer?.isReady ? '已准备' : '准备'}
          </Button>
        )}
      </div>
    </div>
  )
}
