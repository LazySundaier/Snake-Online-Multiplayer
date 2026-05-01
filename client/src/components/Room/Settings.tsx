import type { GameSettings } from '../../types'
import { useWebSocket } from '../../hooks/useWebSocket'
import { useAppStore } from '../../store/appStore'

interface SettingsProps {
  settings: GameSettings
  isHost: boolean
}

export function Settings({ settings, isHost }: SettingsProps) {
  const { send } = useWebSocket()
  const roomState = useAppStore(state => state.roomState)
  
  const handleChange = (key: keyof GameSettings, value: string | number) => {
    if (!isHost || !roomState?.id) return
    
    const newSettings = { ...settings, [key]: value }
    send('update_settings', { ...newSettings, roomId: roomState.id })
  }
  
  return (
    <div className="flex flex-col gap-4">
      <h3 className="text-lg text-[#00ff88] font-mono">
        游戏设置
      </h3>
      
      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="text-sm text-[#666] font-mono">游戏模式</label>
          <select
            value={settings.mode}
            onChange={(e) => handleChange('mode', e.target.value)}
            disabled={!isHost}
            className="w-full bg-transparent border border-[#00ff88] text-[#00ff88] p-2 font-mono"
          >
            <option value="survival">生存模式</option>
            <option value="coop">合作模式</option>
            <option value="battle">对战模式</option>
          </select>
        </div>
        
        <div>
          <label className="text-sm text-[#666] font-mono">最大人数</label>
          <select
            value={settings.maxPlayers}
            onChange={(e) => handleChange('maxPlayers', parseInt(e.target.value))}
            disabled={!isHost}
            className="w-full bg-transparent border border-[#00ff88] text-[#00ff88] p-2 font-mono"
          >
            {[2, 4, 6, 8, 10, 12, 14, 16].map(n => (
              <option key={n} value={n}>{n} 人</option>
            ))}
          </select>
        </div>
        
        <div>
          <label className="text-sm text-[#666] font-mono">地图大小</label>
          <select
            value={settings.mapSize}
            onChange={(e) => handleChange('mapSize', parseInt(e.target.value))}
            disabled={!isHost}
            className="w-full bg-transparent border border-[#00ff88] text-[#00ff88] p-2 font-mono"
          >
            <option value="20">20x20</option>
            <option value="30">30x30</option>
            <option value="40">40x40</option>
          </select>
        </div>
        
        <div>
          <label className="text-sm text-[#666] font-mono">游戏速度</label>
          <select
            value={settings.speed}
            onChange={(e) => handleChange('speed', e.target.value)}
            disabled={!isHost}
            className="w-full bg-transparent border border-[#00ff88] text-[#00ff88] p-2 font-mono"
          >
            <option value="slow">慢速</option>
            <option value="medium">中速</option>
            <option value="fast">快速</option>
          </select>
        </div>
        
        {settings.mode === 'coop' && (
          <div>
            <label className="text-sm text-[#666] font-mono">游戏时长</label>
            <select
              value={settings.duration}
              onChange={(e) => handleChange('duration', parseInt(e.target.value))}
              disabled={!isHost}
              className="w-full bg-transparent border border-[#00ff88] text-[#00ff88] p-2 font-mono"
            >
              <option value="3">3 分钟</option>
              <option value="5">5 分钟</option>
              <option value="10">10 分钟</option>
            </select>
          </div>
        )}
      </div>
    </div>
  )
}
