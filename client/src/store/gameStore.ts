import { create } from 'zustand'
import type { GameState } from '../game/types'

interface GameStore {
  gameState: GameState | null
  myPlayerId: string | null
  isSpectating: boolean
  
  setGameState: (state: GameState) => void
  setMyPlayerId: (id: string) => void
  setIsSpectating: (spectating: boolean) => void
}

export const useGameStore = create<GameStore>((set) => ({
  gameState: null,
  myPlayerId: null,
  isSpectating: false,
  
  setGameState: (state) => set({ gameState: state }),
  setMyPlayerId: (id) => set({ myPlayerId: id }),
  setIsSpectating: (spectating) => set({ isSpectating: spectating }),
}))
