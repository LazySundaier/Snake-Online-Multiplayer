import { create } from 'zustand'
import type { GameState, PlayerRank } from '../game/types'

interface GameStore {
  gameState: GameState | null
  myPlayerId: string | null
  isSpectating: boolean
  rankings: PlayerRank[]
  isSettling: boolean
  
  setGameState: (state: GameState) => void
  setMyPlayerId: (id: string) => void
  setIsSpectating: (spectating: boolean) => void
  setRankings: (rankings: PlayerRank[]) => void
  setIsSettling: (settling: boolean) => void
  resetGame: () => void
}

export const useGameStore = create<GameStore>((set) => ({
  gameState: null,
  myPlayerId: null,
  isSpectating: false,
  rankings: [],
  isSettling: false,
  
  setGameState: (state) => set({ gameState: state }),
  setMyPlayerId: (id) => set({ myPlayerId: id }),
  setIsSpectating: (spectating) => set({ isSpectating: spectating }),
  setRankings: (rankings) => set({ rankings }),
  setIsSettling: (settling) => set({ isSettling: settling }),
  resetGame: () => set({ gameState: null, rankings: [], isSettling: false, isSpectating: false }),
}))
