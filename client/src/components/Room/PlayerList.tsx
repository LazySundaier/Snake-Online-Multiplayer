import type { Player } from '../../types'

interface PlayerListProps {
  players: Player[]
}

export function PlayerList({ players }: PlayerListProps) {
  return (
    <div className="space-y-2">
      {players.map((player) => (
        <div
          key={player.id}
          className="flex items-center justify-between p-3 bg-[#0a0a0a] rounded"
        >
          <div className="flex items-center gap-3">
            <div
              className="w-4 h-4 rounded-full"
              style={{ backgroundColor: player.color }}
            />
            <span className="text-white">{player.name}</span>
            {player.isHost && (
              <span className="text-xs bg-[#00ff88] text-black px-2 py-0.5 rounded">
                房主
              </span>
            )}
          </div>
          
          {player.isReady && (
            <span className="text-[#00ff88]">✓ 已准备</span>
          )}
        </div>
      ))}
    </div>
  )
}
