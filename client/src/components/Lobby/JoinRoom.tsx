import { useState, useEffect } from 'react'
import { Button } from '../Common/Button'
import { Input } from '../Common/Input'
import { useAppStore } from '../../store/appStore'
import { useWebSocket } from '../../hooks/useWebSocket'
import { getUser, registerUser } from '../../utils/userApi'

export function JoinRoom() {
  const [roomCode, setRoomCode] = useState('')
  const [isNewUser, setIsNewUser] = useState(false)
  const [error, setError] = useState('')
  const { playerName, setPlayerName } = useAppStore()
  const { send } = useWebSocket()

  useEffect(() => {
    // 进入页面时获取用户名
    getUser().then(username => {
      if (username) {
        setPlayerName(username)
        setIsNewUser(false)
      } else {
        setIsNewUser(true)
      }
    })
  }, [setPlayerName])

  const handleSetUsername = async () => {
    if (!playerName.trim()) {
      setError('请输入昵称')
      return
    }

    const result = await registerUser(playerName.trim())
    if (result.success) {
      setIsNewUser(false)
      setError('')
    } else {
      setError(result.error || '注册失败')
    }
  }

  const handleJoin = () => {
    if (!playerName.trim()) {
      alert('请先设置昵称')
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
        {isNewUser ? '设置昵称' : '加入房间'}
      </h2>

      {isNewUser ? (
        <>
          <Input
            label="你的昵称"
            placeholder="输入昵称..."
            value={playerName}
            onChange={(e) => {
              setPlayerName(e.target.value)
              setError('')
            }}
            error={error}
          />
          <Button onClick={handleSetUsername}>
            确认昵称
          </Button>
        </>
      ) : (
        <>
          <div className="text-[#00ff88] font-mono">
            欢迎回来，{playerName}
          </div>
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
        </>
      )}
    </div>
  )
}
