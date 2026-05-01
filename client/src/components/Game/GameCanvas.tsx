import { useRef, useEffect } from 'react'
import { useGameStore } from '../../store/gameStore'
import { useGame } from '../../hooks/useGame'
import { GameRenderer } from '../../game/renderer'
import { CONFIG, THEMES } from '../../game/constants'
import { SettlementOverlay } from './SettlementOverlay'

export function GameCanvas() {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const rendererRef = useRef<GameRenderer | null>(null)
  const animFrameRef = useRef<number | null>(null)
  const { gameState } = useGameStore()
  const { isSpectating: _isSpectating } = useGame()
  
  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return
    
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    
    canvas.width = CONFIG.gridSize * CONFIG.cellSize
    canvas.height = CONFIG.gridSize * CONFIG.cellSize
    
    rendererRef.current = new GameRenderer(ctx, THEMES.cyber)
  }, [])
  
  useEffect(() => {
    if (!rendererRef.current || !gameState) return
    
    // Cancel previous animation frame
    if (animFrameRef.current) {
      cancelAnimationFrame(animFrameRef.current)
    }
    
    const render = () => {
      rendererRef.current!.render(gameState)
      animFrameRef.current = requestAnimationFrame(render)
    }
    
    render()
    
    // Cleanup function
    return () => {
      if (animFrameRef.current) {
        cancelAnimationFrame(animFrameRef.current)
        animFrameRef.current = null
      }
    }
  }, [gameState])
  
  return (
    <div className="relative">
      <canvas
        ref={canvasRef}
        className="border-2 border-[#00ff88] shadow-[0_0_10px_#00ff88,0_0_20px_#00ff88,inset_0_0_10px_rgba(0,255,136,0.1)]"
      />
      <SettlementOverlay />
    </div>
  )
}