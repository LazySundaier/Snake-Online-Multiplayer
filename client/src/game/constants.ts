export const CONFIG = {
  gridSize: 20,
  cellSize: 20,
  initialSpeed: 150,
  speedIncrease: 5,
  minSpeed: 50,
  obstacleInterval: 100,
  maxObstacles: 10,
  speedBoostDuration: 5000,
}

export const THEMES = {
  cyber: {
    name: '赛博朋克',
    background: '#0a0a0a',
    snakeHead: '#00ff88',
    snakeBody: '#00cc66',
    grid: 'rgba(0, 255, 136, 0.1)',
    border: '#00ff88',
    obstacle: '#333333',
  },
  retro: {
    name: '复古',
    background: '#1a1a2e',
    snakeHead: '#ffa500',
    snakeBody: '#cc8400',
    grid: 'rgba(255, 165, 0, 0.1)',
    border: '#ffa500',
    obstacle: '#444444',
  },
  aurora: {
    name: '极光',
    background: '#0d0221',
    snakeHead: '#7b2ff7',
    snakeBody: '#5b1fd7',
    grid: 'rgba(123, 47, 247, 0.1)',
    border: '#7b2ff7',
    obstacle: '#2a1a4e',
  },
}

export const FOOD_TYPES = {
  normal: { color: '#00ffff', score: 10, effect: null, glow: '#00ffff' },
  speed: { color: '#ffff00', score: 20, effect: 'speed', glow: '#ffff00' },
  slow: { color: '#ff00ff', score: 15, effect: 'slow', glow: '#ff00ff' },
}

export const PLAYER_COLORS = [
  '#00ff88', '#ff0088', '#0088ff', '#ff8800',
  '#88ff00', '#ff00ff', '#00ffff', '#ffff00',
  '#ff4444', '#44ff44', '#4444ff', '#ff44ff',
  '#44ffff', '#ff8844', '#44ff88', '#8844ff',
]
