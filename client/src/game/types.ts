export interface Position {
  x: number
  y: number
}

export interface Direction {
  x: number
  y: number
}

export interface Snake {
  id: string
  name: string
  color: string
  body: Position[]
  direction: Direction
  score: number
  alive: boolean
}

export interface Food {
  x: number
  y: number
  type: 'normal' | 'speed' | 'slow'
  spawnTime: number
}

export interface Obstacle {
  x: number
  y: number
}

export interface GameState {
  snakes: Snake[]
  food: Food[]
  obstacles: Obstacle[]
  status: string
  startTime: string
  scores: Record<string, number>
}
