import { JoinRoom } from './JoinRoom'
import { RoomList } from './RoomList'

export function Lobby() {
  return (
    <div className="min-h-screen bg-[#0a0a0a] flex flex-col items-center justify-center p-8">
      <h1 className="text-4xl text-[#00ff88] font-mono mb-8 text-shadow-[0_0_10px_#00ff88,0_0_20px_#00ff88]">
        霓虹贪吃蛇
      </h1>

      <div className="w-full max-w-2xl flex flex-col gap-8">
        <JoinRoom />
        <RoomList />
      </div>
    </div>
  )
}
