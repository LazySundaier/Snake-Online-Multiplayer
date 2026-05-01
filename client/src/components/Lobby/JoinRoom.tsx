import { useState } from 'react'
import { Button } from '../Common/Button'
import { Input } from '../Common/Input'
import { useAppStore } from '../../store/appStore'
import { useWebSocket } from '../../hooks/useWebSocket'

export function JoinRoom() {
  const [roomCode, setRoomCode] = useState('')
  const { playerName, setPlayerName } = useAppStore()
  const { send } = useWebSocket()

  const handleJoin = () => {
    if (!playerName.trim()) {
      alert('请输入昵称')
      return
    }

    if (!roomCode.trim()) {
      alert('请输入房间号')
      return
    }

    send('join_room', {
      roomId: roomCode,
      name: playerName,
    })
  }

  return (
    <div className="flex flex-col gap-6 p-6 border border-[#00ff88] bg-black/50">
      <h2 className="text-2xl text-[#00ff88] text-center font-mono">
        加入房间
      </h2>

      <Input
        label="你的昵称"
        placeholder="输入昵称..."
        value={playerName}
        onChange={(e) => setPlayerName(e.target.value)}
      />

      <Input
        label="房间号"
        placeholder="输入 4 位房间号..."
        value={roomCode}
        onChange={(e) => setRoomCode(e.target.value)}
        maxLength={4}
      />

      <Button onClick={handleJoin}>
        加入 / 创建房间
      </Button>
    </div>
  )
}
