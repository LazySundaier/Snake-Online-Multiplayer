import type { Player } from '../../types'

interface PlayerListProps {
  players: Player[]
}

export function PlayerList({ players }: PlayerListProps) {
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-lg text-[#00ff88] font-mono">
        玩家列表 ({players.length})
      </h3>
      
      <div className="flex flex-col gap-2">
        {players.map((player) => (
          <div 
            key={player.id}
            className="flex items-center gap-3 p-2 border border-[#333]"
          >
            <div 
              className="w-4 h-4 rounded-full"
              style={{ backgroundColor: player.color }}
            />
            <span className="text-[#00ff88] font-mono">
              {player.name}
            </span>
            {player.isHost && (
              <span className="text-[#ffff00] text-xs font-mono">
                房主
              </span>
            )}
          </div>
        ))}
      </div>
    </div>
  )
}
