import { CONFIG, THEMES, FOOD_TYPES } from './constants'
import type { GameState, Snake, Food, Obstacle, Position } from './types'

type Theme = typeof THEMES.cyber

export class GameRenderer {
  private ctx: CanvasRenderingContext2D
  private theme: Theme
  private cellSize: number


  constructor(ctx: CanvasRenderingContext2D, theme: Theme = THEMES.cyber) {
    this.ctx = ctx
    this.theme = theme
    this.cellSize = CONFIG.cellSize
  }
  
  setTheme(theme: Theme) {
    this.theme = theme
  }
  
  clear() {
    this.ctx.fillStyle = this.theme.background
    this.ctx.fillRect(0, 0, this.ctx.canvas.width, this.ctx.canvas.height)
  }
  
  drawGrid(mapSize: number) {
    this.ctx.strokeStyle = this.theme.grid
    this.ctx.lineWidth = 0.5
    
    for (let i = 0; i <= mapSize; i++) {
      this.ctx.beginPath()
      this.ctx.moveTo(i * this.cellSize, 0)
      this.ctx.lineTo(i * this.cellSize, mapSize * this.cellSize)
      this.ctx.stroke()
      
      this.ctx.beginPath()
      this.ctx.moveTo(0, i * this.cellSize)
      this.ctx.lineTo(mapSize * this.cellSize, i * this.cellSize)
      this.ctx.stroke()
    }
  }
  
  drawSnake(snake: Snake) {
    // Debug logging
    console.log(`Drawing snake ${snake.id}: alive=${snake.alive}, body length=${snake.body?.length}, color=${snake.color}`)
    
    if (!snake.alive) {
      console.log(`Snake ${snake.id} is dead, skipping`)
      return
    }
    
    if (!snake.body || snake.body.length === 0) {
      console.log(`Snake ${snake.id} has no body, skipping`)
      return
    }
    
    snake.body.forEach((segment, index) => {
      const x = segment.x * this.cellSize
      const y = segment.y * this.cellSize
      const size = this.cellSize - 2
      
      const gradient = this.ctx.createLinearGradient(x, y, x + size, y + size)
      if (index === 0) {
        gradient.addColorStop(0, snake.color)
        gradient.addColorStop(1, this.adjustColor(snake.color, -30))
      } else {
        const alpha = 1 - (index / snake.body.length) * 0.5
        gradient.addColorStop(0, this.adjustColor(snake.color, -30) + this.alphaToHex(alpha))
        gradient.addColorStop(1, this.adjustColor(snake.color, -30))
      }
      
      this.ctx.fillStyle = gradient
      this.ctx.shadowColor = snake.color
      this.ctx.shadowBlur = index === 0 ? 15 : 5
      this.ctx.fillRect(x + 1, y + 1, size, size)
      
      if (index === 0) {
        this.drawEyes(x, y, size, snake.direction)
      }
    })
    
    this.ctx.shadowBlur = 0
  }
  
  private drawEyes(x: number, y: number, size: number, direction: Position) {
    this.ctx.fillStyle = '#000'
    this.ctx.shadowBlur = 0
    const eyeSize = 3
    const eyeOffset = 5
    
    let eyeX1, eyeY1, eyeX2, eyeY2
    if (direction.x === 1) {
      eyeX1 = x + size - eyeOffset
      eyeY1 = y + eyeOffset
      eyeX2 = x + size - eyeOffset
      eyeY2 = y + size - eyeOffset
    } else if (direction.x === -1) {
      eyeX1 = x + eyeOffset
      eyeY1 = y + eyeOffset
      eyeX2 = x + eyeOffset
      eyeY2 = y + size - eyeOffset
    } else if (direction.y === -1) {
      eyeX1 = x + eyeOffset
      eyeY1 = y + eyeOffset
      eyeX2 = x + size - eyeOffset
      eyeY2 = y + eyeOffset
    } else {
      eyeX1 = x + eyeOffset
      eyeY1 = y + size - eyeOffset
      eyeX2 = x + size - eyeOffset
      eyeY2 = y + size - eyeOffset
    }
    
    this.ctx.beginPath()
    this.ctx.arc(eyeX1, eyeY1, eyeSize, 0, Math.PI * 2)
    this.ctx.fill()
    this.ctx.beginPath()
    this.ctx.arc(eyeX2, eyeY2, eyeSize, 0, Math.PI * 2)
    this.ctx.fill()
  }
  
  drawFood(food: Food) {
    const foodType = FOOD_TYPES[food.type]
    const x = food.x * this.cellSize
    const y = food.y * this.cellSize
    const size = this.cellSize - 2
    const centerX = x + size / 2
    const centerY = y + size / 2
    
    const pulse = Math.sin(Date.now() / 200) * 0.2 + 0.8
    const pulseSize = size * pulse
    const rotation = (Date.now() / 1000) % (Math.PI * 2)
    
    this.ctx.save()
    this.ctx.translate(centerX, centerY)
    this.ctx.rotate(rotation)
    
    this.ctx.shadowColor = foodType.glow
    this.ctx.shadowBlur = 20 * pulse
    
    this.ctx.fillStyle = foodType.color
    this.ctx.beginPath()
    this.ctx.moveTo(0, -pulseSize / 2)
    this.ctx.lineTo(pulseSize / 2, 0)
    this.ctx.lineTo(0, pulseSize / 2)
    this.ctx.lineTo(-pulseSize / 2, 0)
    this.ctx.closePath()
    this.ctx.fill()
    
    this.ctx.restore()
    this.ctx.shadowBlur = 0
  }
  
  drawObstacle(obstacle: Obstacle) {
    const x = obstacle.x * this.cellSize
    const y = obstacle.y * this.cellSize
    const size = this.cellSize - 2
    
    this.ctx.fillStyle = this.theme.obstacle
    this.ctx.strokeStyle = this.theme.border
    this.ctx.lineWidth = 1
    this.ctx.fillRect(x + 1, y + 1, size, size)
    this.ctx.strokeRect(x + 1, y + 1, size, size)
  }
  
  render(state: GameState) {
    this.clear()
    this.drawGrid(state.snakes[0]?.body.length > 0 ? 20 : 20) // TODO: 从设置获取
    
    state.obstacles?.forEach(obs => this.drawObstacle(obs))
    state.food?.forEach(f => this.drawFood(f))
    
    state.snakes.forEach(snake => {
      this.drawSnake(snake)
    })
    
    // Debug logging
    if (state.snakes.length === 0) {
      console.warn('No snakes in game state')
    } else {
      const aliveSnakes = state.snakes.filter(s => s.alive)
      console.log(`Rendering ${state.snakes.length} snakes (${aliveSnakes.length} alive), ${state.food?.length || 0} food items`)
    }
  }
  
  private adjustColor(color: string, amount: number): string {
    const hex = color.replace('#', '')
    const num = parseInt(hex, 16)
    const r = Math.min(255, Math.max(0, (num >> 16) + amount))
    const g = Math.min(255, Math.max(0, ((num >> 8) & 0x00FF) + amount))
    const b = Math.min(255, Math.max(0, (num & 0x0000FF) + amount))
    return `#${(r << 16 | g << 8 | b).toString(16).padStart(6, '0')}`
  }
  
  private alphaToHex(alpha: number): string {
    const a = Math.round(alpha * 255)
    return a.toString(16).padStart(2, '0')
  }
}
