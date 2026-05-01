export interface Player {
  id: string
  deviceId: string
  name: string
  color: string
  isHost: boolean
  isReady: boolean
}

export interface RoomState {
  id: string
  settings: GameSettings
  players: Player[]
  status: 'waiting' | 'playing' | 'finished' | 'settlement' | 'destroyed'
}

export interface RoomInfo {
  id: string
  players: number
  maxPlayers: number
  mode: string
  host: string
}

export interface GameSettings {
  mode: 'survival' | 'coop' | 'battle'
  maxPlayers: number
  mapSize: number
  speed: 'slow' | 'medium' | 'fast'
  duration: number
}

export interface Message {
  type: string
  data: Record<string, unknown>
  timestamp: number
}
