import { useGameStore } from '../../store/gameStore'
import { useAppStore } from '../../store/appStore'

export function HUD() {
  const { gameState, myPlayerId, isSpectating } = useGameStore()
  const { roomState } = useAppStore()
  
  if (!gameState || !roomState) return null
  
  const mySnake = gameState.snakes.find(s => s.id === myPlayerId)
  const alivePlayers = gameState.snakes.filter(s => s.alive).length
  const totalPlayers = gameState.snakes.length
  
  return (
    <div className="flex justify-between items-center p-4 border border-[#00ff88] bg-black/50">
      <div className="flex gap-6">
        <div>
          <span className="text-[#666] font-mono">分数: </span>
          <span className="text-[#00ff88] font-mono text-xl">
            {mySnake?.score || 0}
          </span>
        </div>
        
        <div>
          <span className="text-[#666] font-mono">存活: </span>
          <span className="text-[#00ff88] font-mono text-xl">
            {alivePlayers}/{totalPlayers}
          </span>
        </div>
      </div>
      
      {isSpectating && (
        <div className="text-[#ffff00] font-mono">
          观战模式
        </div>
      )}
      
      <div className="text-[#666] font-mono">
        模式: {roomState.settings.mode}
      </div>
    </div>
  )
}