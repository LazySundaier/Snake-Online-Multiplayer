import { useState, useEffect } from 'react'
import { Button } from '../Common/Button'
import { useAppStore } from '../../store/appStore'
import { useWebSocket } from '../../hooks/useWebSocket'

interface RoomInfo {
  id: string
  players: number
  maxPlayers: number
  mode: string
  host: string
}

export function RoomList() {
  const [rooms, setRooms] = useState<RoomInfo[]>([])
  const { playerName } = useAppStore()
  const { send } = useWebSocket()

  useEffect(() => {
    fetch('/api/rooms')
      .then(res => res.json())
      .then(data => setRooms(data))
      .catch(console.error)
  }, [])

  const handleJoin = (roomId: string) => {
    if (!playerName.trim()) {
      alert('请先输入昵称')
      return
    }

    send('join_room', {
      roomId,
      name: playerName,
    })
  }

  return (
    <div className="flex flex-col gap-4 p-6 border border-[#00ff88] bg-black/50">
      <h2 className="text-2xl text-[#00ff88] text-center font-mono">
        房间列表
      </h2>

      <div className="flex flex-col gap-2 max-h-[300px] overflow-y-auto">
        {rooms.length === 0 ? (
          <p className="text-[#666] text-center font-mono">
            暂无等待中的房间
          </p>
        ) : (
          rooms.map((room) => (
            <div
              key={room.id}
              className="flex justify-between items-center p-3 border border-[#333] hover:border-[#00ff88] transition-colors"
            >
              <div>
                <p className="text-[#00ff88] font-mono">
                  房间 {room.id}
                </p>
                <p className="text-[#666] text-sm font-mono">
                  房主: {room.host} | 模式: {room.mode}
                </p>
              </div>

              <div className="flex items-center gap-4">
                <span className="text-[#666] font-mono">
                  {room.players}/{room.maxPlayers}
                </span>
                <Button
                  size="sm"
                  onClick={() => handleJoin(room.id)}
                >
                  加入
                </Button>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  )
}
