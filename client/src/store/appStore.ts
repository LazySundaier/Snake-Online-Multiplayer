import { create } from 'zustand'
import type { RoomState } from '../types'

interface AppState {
  currentPage: 'lobby' | 'room' | 'game'
  playerName: string
  roomState: RoomState | null
  error: string | null
  
  setPage: (page: 'lobby' | 'room' | 'game') => void
  setPlayerName: (name: string) => void
  setRoomState: (state: RoomState | null) => void
  setError: (error: string | null) => void
}

export const useAppStore = create<AppState>((set) => ({
  currentPage: 'lobby',
  playerName: '',
  roomState: null,
  error: null,
  
  setPage: (page) => set({ currentPage: page }),
  setPlayerName: (name) => set({ playerName: name }),
  setRoomState: (state) => set({ roomState: state }),
  setError: (error) => set({ error }),
}))
