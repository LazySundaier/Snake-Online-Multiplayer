import { useGameStore } from '../../store/gameStore'
import { useAppStore } from '../../store/appStore'
import { useWebSocket } from '../../hooks/useWebSocket'
import { Button } from '../Common/Button'
import { getDeviceId } from '../../utils/deviceId'

export function SettlementOverlay() {
  const { rankings, myPlayerId } = useGameStore()
  const { roomState } = useAppStore()
  const { send } = useWebSocket()
  
  if (!roomState || roomState.status !== 'settlement') {
    return null
  }
  
  const deviceId = getDeviceId()
  const myPlayer = roomState.players.find(p => p.id === deviceId || p.deviceId === deviceId)
  const isHost = myPlayer?.isHost ?? false
  const isConfirmed = myPlayer?.isReady ?? false
  const allConfirmed = roomState.players.every(p => p.isReady)
  
  const handleConfirm = () => {
    send('player_confirm', { roomId: roomState.id })
  }
  
  const handleStart = () => {
    send('start_game', { roomId: roomState.id })
  }
  
  return (
    <div className="absolute inset-0 bg-black/80 flex items-center justify-center z-50">
      <div className="bg-[#1a1a2e] border-2 border-[#00ff88] rounded-lg p-8 max-w-md w-full">
        <h2 className="text-2xl text-[#00ff88] font-mono text-center mb-6">
          游戏结束
        </h2>
        
        <div className="space-y-2 mb-6">
          {rankings.map((rank) => (
            <div
              key={rank.playerId}
              className={`flex items-center justify-between p-3 rounded ${
                rank.playerId === myPlayerId
                  ? 'bg-[#00ff88]/20 border border-[#00ff88]'
                  : 'bg-[#0a0a0a]'
              }`}
            >
              <div className="flex items-center gap-3">
                <span className="text-[#00ff88] font-mono w-6">
                  #{rank.rank}
                </span>
                <span className="text-white">
                  {rank.name}
                  {rank.playerId === myPlayerId && ' (你)'}
                </span>
              </div>
              
              <div className="flex items-center gap-4 text-sm">
                <span className="text-[#00ff88]">{rank.score}分</span>
                <span className="text-[#ff0088]">{rank.kills}杀</span>
                {!rank.alive && (
                  <span className="text-red-500">已阵亡</span>
                )}
              </div>
            </div>
          ))}
        </div>
        
        {!isConfirmed ? (
          <Button
            onClick={handleConfirm}
            className="w-full"
            size="lg"
          >
            确认
          </Button>
        ) : isHost && allConfirmed ? (
          <Button
            onClick={handleStart}
            className="w-full"
            size="lg"
          >
            开始游戏
          </Button>
        ) : (
          <div className="text-center text-[#00ff88] font-mono">
            {allConfirmed ? '所有人已确认，等待房主开始...' : '等待其他玩家确认...'}
          </div>
        )}
      </div>
    </div>
  )
}
