import { useEffect, useCallback } from 'react'
import { useGameStore } from '../store/gameStore'
import { useAppStore } from '../store/appStore'
import { useWebSocket } from './useWebSocket'

export function useGame() {
  const { gameState, myPlayerId } = useGameStore()
  const { roomState } = useAppStore()
  const { send } = useWebSocket()
  
  const handleKeyDown = useCallback((e: KeyboardEvent) => {
    if (!myPlayerId || !roomState || roomState.status !== 'playing') return
    
    let direction = null
    
    switch (e.key) {
      case 'ArrowUp':
      case 'w':
      case 'W':
        direction = { x: 0, y: -1 }
        break
      case 'ArrowDown':
      case 's':
      case 'S':
        direction = { x: 0, y: 1 }
        break
      case 'ArrowLeft':
      case 'a':
      case 'A':
        direction = { x: -1, y: 0 }
        break
      case 'ArrowRight':
      case 'd':
      case 'D':
        direction = { x: 1, y: 0 }
        break
    }
    
    if (direction) {
      e.preventDefault()
      send('player_input', { ...direction, roomId: roomState?.id })
    }
  }, [myPlayerId, roomState, send])
  
  useEffect(() => {
    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [handleKeyDown])
  
  useEffect(() => {
    if (!gameState || !myPlayerId) return
    
    const mySnake = gameState.snakes.find(s => s.id === myPlayerId)
    if (mySnake && !mySnake.alive) {
      useGameStore.getState().setIsSpectating(true)
    }
  }, [gameState, myPlayerId])
  
  return {
    gameState,
    isSpectating: useGameStore.getState().isSpectating,
  }
}
