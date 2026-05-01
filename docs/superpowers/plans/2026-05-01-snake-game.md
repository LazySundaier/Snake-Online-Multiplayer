# 贪吃蛇游戏实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 实现一个霓虹风格的 Web 贪吃蛇游戏，支持多种食物、障碍物、音效、主题切换和丰富动画效果

**Architecture:** 单文件 HTML 架构，使用 Canvas 渲染游戏画面，Web Audio API 生成音效，localStorage 存储最高分

**Tech Stack:** HTML5 Canvas, CSS3, Vanilla JavaScript, Web Audio API

---

## 文件结构

```
贪吃蛇/
├── index.html                              # 单文件游戏（HTML + CSS + JS）
└── docs/
    ├── superpowers/
    │   ├── specs/2026-05-01-snake-game-design.md
    │   └── plans/2026-05-01-snake-game.md
    └── README.md
```

---

### Task 1: 基础 HTML 结构和 Canvas 设置

**Files:**
- Create: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 创建基础 HTML 结构**

```html
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>霓虹贪吃蛇</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            background: #0a0a0a;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            font-family: 'Courier New', monospace;
            color: #00ff88;
            overflow: hidden;
        }
        
        .game-container {
            text-align: center;
        }
        
        h1 {
            font-size: 2rem;
            text-shadow: 0 0 10px #00ff88, 0 0 20px #00ff88;
            margin-bottom: 20px;
        }
        
        #gameCanvas {
            border: 2px solid #00ff88;
            box-shadow: 0 0 10px #00ff88, 0 0 20px #00ff88, inset 0 0 10px rgba(0, 255, 136, 0.1);
        }
        
        .score-board {
            display: flex;
            justify-content: space-around;
            margin-top: 20px;
            font-size: 1.2rem;
        }
        
        .score-item {
            text-shadow: 0 0 5px #00ff88;
        }
    </style>
</head>
<body>
    <div class="game-container">
        <h1>霓虹贪吃蛇</h1>
        <canvas id="gameCanvas" width="400" height="400"></canvas>
        <div class="score-board">
            <div class="score-item">分数: <span id="currentScore">0</span></div>
            <div class="score-item">最高分: <span id="highScore">0</span></div>
        </div>
    </div>
    
    <script>
        // 游戏代码将在这里实现
    </script>
</body>
</html>
```

- [ ] **Step 2: 验证 HTML 文件**

用浏览器打开 `index.html`，应该能看到标题、Canvas 画布和分数板，背景为深色。

---

### Task 2: 游戏核心配置和状态管理

**Files:**
- Modify: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 添加游戏配置常量**

在 `<script>` 标签内添加：

```javascript
// 游戏配置
const CONFIG = {
    gridSize: 20,           // 网格大小 20x20
    cellSize: 20,           // 每个单元格像素大小
    initialSpeed: 150,      // 初始速度（毫秒/帧）
    speedIncrease: 5,       // 每吃一个食物加速
    minSpeed: 50,           // 最快速度
    obstacleInterval: 100,  // 每100分生成障碍物
    maxObstacles: 10,       // 最大障碍物数量
    speedBoostDuration: 5000, // 加速/减速持续时间
};

// 食物类型
const FOOD_TYPES = {
    normal: { color: '#00ffff', score: 10, effect: null, glow: '#00ffff' },
    speed: { color: '#ffff00', score: 20, effect: 'speed', glow: '#ffff00' },
    slow: { color: '#ff00ff', score: 15, effect: 'slow', glow: '#ff00ff' }
};

// 主题配置
const THEMES = {
    cyber: {
        name: '赛博朋克',
        background: '#0a0a0a',
        snakeHead: '#00ff88',
        snakeBody: '#00cc66',
        grid: 'rgba(0, 255, 136, 0.1)',
        border: '#00ff88',
        obstacle: '#333333'
    },
    retro: {
        name: '复古',
        background: '#1a1a2e',
        snakeHead: '#ffa500',
        snakeBody: '#cc8400',
        grid: 'rgba(255, 165, 0, 0.1)',
        border: '#ffa500',
        obstacle: '#444444'
    },
    aurora: {
        name: '极光',
        background: '#0d0221',
        snakeHead: '#7b2ff7',
        snakeBody: '#5b1fd7',
        grid: 'rgba(123, 47, 247, 0.1)',
        border: '#7b2ff7',
        obstacle: '#2a1a4e'
    }
};
```

- [ ] **Step 2: 添加游戏状态对象**

```javascript
// 游戏状态
const gameState = {
    snake: [{ x: 10, y: 10 }],  // 蛇身数组，第一个是头部
    direction: { x: 1, y: 0 },  // 当前方向
    nextDirection: { x: 1, y: 0 },  // 下一帧方向
    food: null,                  // 当前食物
    obstacles: [],               // 障碍物数组
    score: 0,                    // 当前分数
    highScore: localStorage.getItem('snakeHighScore') || 0,  // 最高分
    isRunning: false,            // 游戏是否运行
    isPaused: false,             // 是否暂停
    speed: CONFIG.initialSpeed,  // 当前速度
    theme: 'cyber',             // 当前主题
    lastTime: 0,                 // 上次更新时间
    accumulator: 0,              // 时间累加器
    speedBoostTimer: null,       // 加速/减速计时器
    particles: [],               // 粒子效果数组
    trail: [],                   // 尾迹数组
    scorePopups: [],             // 分数弹出动画
    animationFrame: null         // 动画帧ID
};
```

- [ ] **Step 3: 验证配置和状态**

在浏览器控制台输入 `console.log(CONFIG, gameState)` 确认变量已正确定义。

---

### Task 3: Canvas 渲染系统

**Files:**
- Modify: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 初始化 Canvas 上下文**

```javascript
// Canvas 初始化
const canvas = document.getElementById('gameCanvas');
const ctx = canvas.getContext('2d');

// 调整 Canvas 大小
canvas.width = CONFIG.gridSize * CONFIG.cellSize;
canvas.height = CONFIG.gridSize * CONFIG.cellSize;
```

- [ ] **Step 2: 实现网格绘制函数**

```javascript
// 绘制网格
function drawGrid() {
    const theme = THEMES[gameState.theme];
    ctx.strokeStyle = theme.grid;
    ctx.lineWidth = 0.5;
    
    for (let i = 0; i <= CONFIG.gridSize; i++) {
        // 垂直线
        ctx.beginPath();
        ctx.moveTo(i * CONFIG.cellSize, 0);
        ctx.lineTo(i * CONFIG.cellSize, canvas.height);
        ctx.stroke();
        
        // 水平线
        ctx.beginPath();
        ctx.moveTo(0, i * CONFIG.cellSize);
        ctx.lineTo(canvas.width, i * CONFIG.cellSize);
        ctx.stroke();
    }
}
```

- [ ] **Step 3: 实现蛇绘制函数**

```javascript
// 绘制蛇
function drawSnake() {
    const theme = THEMES[gameState.theme];
    
    gameState.snake.forEach((segment, index) => {
        const x = segment.x * CONFIG.cellSize;
        const y = segment.y * CONFIG.cellSize;
        const size = CONFIG.cellSize - 2;
        
        // 头部和身体颜色渐变
        const gradient = ctx.createLinearGradient(x, y, x + size, y + size);
        if (index === 0) {
            gradient.addColorStop(0, theme.snakeHead);
            gradient.addColorStop(1, theme.snakeBody);
        } else {
            const alpha = 1 - (index / gameState.snake.length) * 0.5;
            gradient.addColorStop(0, theme.snakeBody + Math.floor(alpha * 255).toString(16).padStart(2, '0'));
            gradient.addColorStop(1, theme.snakeBody);
        }
        
        // 绘制蛇身段
        ctx.fillStyle = gradient;
        ctx.shadowColor = theme.snakeHead;
        ctx.shadowBlur = index === 0 ? 15 : 5;
        ctx.fillRect(x + 1, y + 1, size, size);
        
        // 头部眼睛
        if (index === 0) {
            ctx.fillStyle = '#000';
            ctx.shadowBlur = 0;
            const eyeSize = 3;
            const eyeOffset = 5;
            
            // 根据方向调整眼睛位置
            let eyeX1, eyeY1, eyeX2, eyeY2;
            if (gameState.direction.x === 1) { // 向右
                eyeX1 = x + size - eyeOffset;
                eyeY1 = y + eyeOffset;
                eyeX2 = x + size - eyeOffset;
                eyeY2 = y + size - eyeOffset;
            } else if (gameState.direction.x === -1) { // 向左
                eyeX1 = x + eyeOffset;
                eyeY1 = y + eyeOffset;
                eyeX2 = x + eyeOffset;
                eyeY2 = y + size - eyeOffset;
            } else if (gameState.direction.y === -1) { // 向上
                eyeX1 = x + eyeOffset;
                eyeY1 = y + eyeOffset;
                eyeX2 = x + size - eyeOffset;
                eyeY2 = y + eyeOffset;
            } else { // 向下
                eyeX1 = x + eyeOffset;
                eyeY1 = y + size - eyeOffset;
                eyeX2 = x + size - eyeOffset;
                eyeY2 = y + size - eyeOffset;
            }
            
            ctx.beginPath();
            ctx.arc(eyeX1, eyeY1, eyeSize, 0, Math.PI * 2);
            ctx.fill();
            ctx.beginPath();
            ctx.arc(eyeX2, eyeY2, eyeSize, 0, Math.PI * 2);
            ctx.fill();
        }
    });
    
    ctx.shadowBlur = 0;
}
```

- [ ] **Step 4: 实现食物绘制函数**

```javascript
// 绘制食物
function drawFood() {
    if (!gameState.food) return;
    
    const foodType = FOOD_TYPES[gameState.food.type];
    const x = gameState.food.x * CONFIG.cellSize;
    const y = gameState.food.y * CONFIG.cellSize;
    const size = CONFIG.cellSize - 2;
    const centerX = x + size / 2;
    const centerY = y + size / 2;
    
    // 脉动动画
    const pulse = Math.sin(Date.now() / 200) * 0.2 + 0.8;
    const pulseSize = size * pulse;
    
    // 旋转动画
    const rotation = (Date.now() / 1000) % (Math.PI * 2);
    
    ctx.save();
    ctx.translate(centerX, centerY);
    ctx.rotate(rotation);
    
    // 发光效果
    ctx.shadowColor = foodType.glow;
    ctx.shadowBlur = 20 * pulse;
    
    // 绘制食物（菱形）
    ctx.fillStyle = foodType.color;
    ctx.beginPath();
    ctx.moveTo(0, -pulseSize / 2);
    ctx.lineTo(pulseSize / 2, 0);
    ctx.lineTo(0, pulseSize / 2);
    ctx.lineTo(-pulseSize / 2, 0);
    ctx.closePath();
    ctx.fill();
    
    ctx.restore();
    ctx.shadowBlur = 0;
}
```

- [ ] **Step 5: 实现障碍物绘制函数**

```javascript
// 绘制障碍物
function drawObstacles() {
    const theme = THEMES[gameState.theme];
    
    gameState.obstacles.forEach(obstacle => {
        const x = obstacle.x * CONFIG.cellSize;
        const y = obstacle.y * CONFIG.cellSize;
        const size = CONFIG.cellSize - 2;
        
        ctx.fillStyle = theme.obstacle;
        ctx.strokeStyle = theme.border;
        ctx.lineWidth = 1;
        ctx.fillRect(x + 1, y + 1, size, size);
        ctx.strokeRect(x + 1, y + 1, size, size);
    });
}
```

- [ ] **Step 6: 验证渲染**

在浏览器中应能看到网格、蛇（初始位置）、食物和障碍物的基础渲染。

---

### Task 4: 游戏逻辑核心

**Files:**
- Modify: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 实现食物生成函数**

```javascript
// 生成食物
function spawnFood() {
    let position;
    let attempts = 0;
    const maxAttempts = 100;
    
    do {
        position = {
            x: Math.floor(Math.random() * CONFIG.gridSize),
            y: Math.floor(Math.random() * CONFIG.gridSize)
        };
        attempts++;
    } while (
        attempts < maxAttempts && (
            gameState.snake.some(seg => seg.x === position.x && seg.y === position.y) ||
            gameState.obstacles.some(obs => obs.x === position.x && obs.y === position.y)
        )
    );
    
    // 随机选择食物类型
    const types = Object.keys(FOOD_TYPES);
    const weights = [0.7, 0.15, 0.15]; // 普通食物概率更高
    const random = Math.random();
    let type;
    
    if (random < weights[0]) {
        type = 'normal';
    } else if (random < weights[0] + weights[1]) {
        type = 'speed';
    } else {
        type = 'slow';
    }
    
    gameState.food = {
        x: position.x,
        y: position.y,
        type: type,
        spawnTime: Date.now()
    };
}
```

- [ ] **Step 2: 实现障碍物生成函数**

```javascript
// 生成障碍物
function spawnObstacles(count) {
    for (let i = 0; i < count; i++) {
        if (gameState.obstacles.length >= CONFIG.maxObstacles) break;
        
        let position;
        let attempts = 0;
        const maxAttempts = 50;
        
        do {
            position = {
                x: Math.floor(Math.random() * CONFIG.gridSize),
                y: Math.floor(Math.random() * CONFIG.gridSize)
            };
            attempts++;
        } while (
            attempts < maxAttempts && (
                gameState.snake.some(seg => seg.x === position.x && seg.y === position.y) ||
                gameState.obstacles.some(obs => obs.x === position.x && obs.y === position.y) ||
                (gameState.food && gameState.food.x === position.x && gameState.food.y === position.y)
            )
        );
        
        if (attempts < maxAttempts) {
            gameState.obstacles.push(position);
        }
    }
}
```

- [ ] **Step 3: 实现碰撞检测函数**

```javascript
// 碰撞检测
function checkCollision(head) {
    // 墙壁碰撞
    if (head.x < 0 || head.x >= CONFIG.gridSize || 
        head.y < 0 || head.y >= CONFIG.gridSize) {
        return true;
    }
    
    // 自身碰撞
    if (gameState.snake.some((seg, index) => index > 0 && seg.x === head.x && seg.y === head.y)) {
        return true;
    }
    
    // 障碍物碰撞
    if (gameState.obstacles.some(obs => obs.x === head.x && obs.y === head.y)) {
        return true;
    }
    
    return false;
}
```

- [ ] **Step 4: 实现吃食物逻辑**

```javascript
// 处理吃食物
function eatFood() {
    const foodType = FOOD_TYPES[gameState.food.type];
    
    // 更新分数
    gameState.score += foodType.score;
    
    // 更新最高分
    if (gameState.score > gameState.highScore) {
        gameState.highScore = gameState.score;
        localStorage.setItem('snakeHighScore', gameState.highScore);
    }
    
    // 创建分数弹出动画
    createScorePopup(gameState.food.x, gameState.food.y, foodType.score);
    
    // 创建粒子爆炸效果
    createParticleExplosion(gameState.food.x, gameState.food.y, foodType.color);
    
    // 应用食物效果
    if (foodType.effect === 'speed') {
        applySpeedEffect(true);
    } else if (foodType.effect === 'slow') {
        applySpeedEffect(false);
    }
    
    // 蛇增长（不移除尾部）
    // 增加速度
    gameState.speed = Math.max(CONFIG.minSpeed, gameState.speed - CONFIG.speedIncrease);
    
    // 检查是否生成障碍物
    if (Math.floor(gameState.score / CONFIG.obstacleInterval) > 
        Math.floor((gameState.score - foodType.score) / CONFIG.obstacleInterval)) {
        spawnObstacles(1 + Math.floor(Math.random() * 2));
    }
    
    // 生成新食物
    spawnFood();
    
    // 更新分数显示
    updateScoreDisplay();
}
```

- [ ] **Step 5: 实现游戏主循环**

```javascript
// 游戏主循环
function gameLoop(currentTime) {
    if (!gameState.isRunning) return;
    
    gameState.animationFrame = requestAnimationFrame(gameLoop);
    
    if (gameState.isPaused) return;
    
    const deltaTime = currentTime - gameState.lastTime;
    gameState.lastTime = currentTime;
    gameState.accumulator += deltaTime;
    
    // 按固定时间步长更新
    while (gameState.accumulator >= gameState.speed) {
        update();
        gameState.accumulator -= gameState.speed;
    }
    
    // 渲染
    render();
}

// 更新游戏状态
function update() {
    // 更新方向
    gameState.direction = { ...gameState.nextDirection };
    
    // 计算新头部位置
    const head = {
        x: gameState.snake[0].x + gameState.direction.x,
        y: gameState.snake[0].y + gameState.direction.y
    };
    
    // 碰撞检测
    if (checkCollision(head)) {
        gameOver();
        return;
    }
    
    // 添加新头部
    gameState.snake.unshift(head);
    
    // 检查是否吃到食物
    if (gameState.food && head.x === gameState.food.x && head.y === gameState.food.y) {
        eatFood();
    } else {
        // 移除尾部
        gameState.snake.pop();
    }
    
    // 更新尾迹
    updateTrail();
    
    // 更新粒子
    updateParticles();
    
    // 更新分数弹出
    updateScorePopups();
}

// 渲染画面
function render() {
    const theme = THEMES[gameState.theme];
    
    // 清空画布
    ctx.fillStyle = theme.background;
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    
    // 绘制网格
    drawGrid();
    
    // 绘制尾迹
    drawTrail();
    
    // 绘制障碍物
    drawObstacles();
    
    // 绘制食物
    drawFood();
    
    // 绘制蛇
    drawSnake();
    
    // 绘制粒子
    drawParticles();
    
    // 绘制分数弹出
    drawScorePopups();
}
```

- [ ] **Step 6: 验证游戏逻辑**

游戏应该能运行，蛇可以移动，吃到食物会增长，碰到障碍物或墙壁会游戏结束。

---

### Task 5: 控制系统

**Files:**
- Modify: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 实现键盘控制**

```javascript
// 键盘控制
document.addEventListener('keydown', (e) => {
    if (!gameState.isRunning) return;
    
    switch (e.key) {
        case 'ArrowUp':
        case 'w':
        case 'W':
            if (gameState.direction.y !== 1) {
                gameState.nextDirection = { x: 0, y: -1 };
            }
            break;
        case 'ArrowDown':
        case 's':
        case 'S':
            if (gameState.direction.y !== -1) {
                gameState.nextDirection = { x: 0, y: 1 };
            }
            break;
        case 'ArrowLeft':
        case 'a':
        case 'A':
            if (gameState.direction.x !== 1) {
                gameState.nextDirection = { x: -1, y: 0 };
            }
            break;
        case 'ArrowRight':
        case 'd':
        case 'D':
            if (gameState.direction.x !== -1) {
                gameState.nextDirection = { x: 1, y: 0 };
            }
            break;
        case ' ':
            e.preventDefault();
            togglePause();
            break;
    }
});
```

- [ ] **Step 2: 实现触屏控制**

```javascript
// 触屏控制
let touchStartX = 0;
let touchStartY = 0;

canvas.addEventListener('touchstart', (e) => {
    e.preventDefault();
    touchStartX = e.touches[0].clientX;
    touchStartY = e.touches[0].clientY;
}, { passive: false });

canvas.addEventListener('touchend', (e) => {
    e.preventDefault();
    if (!gameState.isRunning) return;
    
    const touchEndX = e.changedTouches[0].clientX;
    const touchEndY = e.changedTouches[0].clientY;
    
    const dx = touchEndX - touchStartX;
    const dy = touchEndY - touchStartY;
    
    const minSwipeDistance = 30;
    
    if (Math.abs(dx) > Math.abs(dy)) {
        // 水平滑动
        if (Math.abs(dx) > minSwipeDistance) {
            if (dx > 0 && gameState.direction.x !== -1) {
                gameState.nextDirection = { x: 1, y: 0 };
            } else if (dx < 0 && gameState.direction.x !== 1) {
                gameState.nextDirection = { x: -1, y: 0 };
            }
        }
    } else {
        // 垂直滑动
        if (Math.abs(dy) > minSwipeDistance) {
            if (dy > 0 && gameState.direction.y !== -1) {
                gameState.nextDirection = { x: 0, y: 1 };
            } else if (dy < 0 && gameState.direction.y !== 1) {
                gameState.nextDirection = { x: 0, y: -1 };
            }
        }
    }
}, { passive: false });
```

- [ ] **Step 3: 验证控制**

使用方向键、WASD 和触屏滑动都能控制蛇的方向，空格键可以暂停。

---

### Task 6: 音效系统

**Files:**
- Modify: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 初始化音频上下文**

```javascript
// 音频系统
let audioContext = null;

function initAudio() {
    if (!audioContext) {
        audioContext = new (window.AudioContext || window.webkitAudioContext)();
    }
}

// 播放音效
function playSound(type) {
    if (!audioContext) return;
    
    const oscillator = audioContext.createOscillator();
    const gainNode = audioContext.createGain();
    
    oscillator.connect(gainNode);
    gainNode.connect(audioContext.destination);
    
    const now = audioContext.currentTime;
    
    switch (type) {
        case 'eat':
            oscillator.type = 'sine';
            oscillator.frequency.setValueAtTime(300, now);
            oscillator.frequency.exponentialRampToValueAtTime(600, now + 0.1);
            gainNode.gain.setValueAtTime(0.3, now);
            gainNode.gain.exponentialRampToValueAtTime(0.01, now + 0.2);
            oscillator.start(now);
            oscillator.stop(now + 0.2);
            break;
            
        case 'die':
            oscillator.type = 'sawtooth';
            oscillator.frequency.setValueAtTime(400, now);
            oscillator.frequency.exponentialRampToValueAtTime(100, now + 0.5);
            gainNode.gain.setValueAtTime(0.3, now);
            gainNode.gain.exponentialRampToValueAtTime(0.01, now + 0.5);
            oscillator.start(now);
            oscillator.stop(now + 0.5);
            break;
            
        case 'speed':
            oscillator.type = 'square';
            oscillator.frequency.setValueAtTime(400, now);
            oscillator.frequency.exponentialRampToValueAtTime(800, now + 0.15);
            gainNode.gain.setValueAtTime(0.2, now);
            gainNode.gain.exponentialRampToValueAtTime(0.01, now + 0.15);
            oscillator.start(now);
            oscillator.stop(now + 0.15);
            break;
            
        case 'slow':
            oscillator.type = 'triangle';
            oscillator.frequency.setValueAtTime(600, now);
            oscillator.frequency.exponentialRampToValueAtTime(200, now + 0.2);
            gainNode.gain.setValueAtTime(0.2, now);
            gainNode.gain.exponentialRampToValueAtTime(0.01, now + 0.2);
            oscillator.start(now);
            oscillator.stop(now + 0.2);
            break;
    }
}
```

- [ ] **Step 2: 集成音效到游戏逻辑**

在 `eatFood()` 函数中添加：
```javascript
playSound(gameState.food.type === 'normal' ? 'eat' : gameState.food.type);
```

在 `gameOver()` 函数中添加：
```javascript
playSound('die');
```

- [ ] **Step 3: 验证音效**

游戏运行时，吃食物和游戏结束应该能听到对应的音效。

---

### Task 7: 动画效果系统

**Files:**
- Modify: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 实现粒子系统**

```javascript
// 粒子系统
function createParticleExplosion(gridX, gridY, color) {
    const x = gridX * CONFIG.cellSize + CONFIG.cellSize / 2;
    const y = gridY * CONFIG.cellSize + CONFIG.cellSize / 2;
    
    for (let i = 0; i < 15; i++) {
        const angle = (Math.PI * 2 * i) / 15;
        const speed = 2 + Math.random() * 3;
        
        gameState.particles.push({
            x: x,
            y: y,
            vx: Math.cos(angle) * speed,
            vy: Math.sin(angle) * speed,
            color: color,
            life: 1.0,
            decay: 0.02 + Math.random() * 0.03,
            size: 3 + Math.random() * 3
        });
    }
}

function updateParticles() {
    for (let i = gameState.particles.length - 1; i >= 0; i--) {
        const p = gameState.particles[i];
        
        p.x += p.vx;
        p.y += p.vy;
        p.life -= p.decay;
        
        if (p.life <= 0) {
            gameState.particles.splice(i, 1);
        }
    }
}

function drawParticles() {
    gameState.particles.forEach(p => {
        ctx.globalAlpha = p.life;
        ctx.fillStyle = p.color;
        ctx.shadowColor = p.color;
        ctx.shadowBlur = 10;
        ctx.beginPath();
        ctx.arc(p.x, p.y, p.size * p.life, 0, Math.PI * 2);
        ctx.fill();
    });
    
    ctx.globalAlpha = 1;
    ctx.shadowBlur = 0;
}
```

- [ ] **Step 2: 实现尾迹系统**

```javascript
// 尾迹系统
function updateTrail() {
    // 添加新的尾迹点
    if (gameState.snake.length > 0) {
        const tail = gameState.snake[gameState.snake.length - 1];
        gameState.trail.push({
            x: tail.x * CONFIG.cellSize + CONFIG.cellSize / 2,
            y: tail.y * CONFIG.cellSize + CONFIG.cellSize / 2,
            life: 1.0,
            decay: 0.05
        });
    }
    
    // 更新和清理尾迹
    for (let i = gameState.trail.length - 1; i >= 0; i--) {
        gameState.trail[i].life -= gameState.trail[i].decay;
        if (gameState.trail[i].life <= 0) {
            gameState.trail.splice(i, 1);
        }
    }
}

function drawTrail() {
    const theme = THEMES[gameState.theme];
    
    gameState.trail.forEach(t => {
        ctx.globalAlpha = t.life * 0.3;
        ctx.fillStyle = theme.snakeBody;
        ctx.beginPath();
        ctx.arc(t.x, t.y, 5 * t.life, 0, Math.PI * 2);
        ctx.fill();
    });
    
    ctx.globalAlpha = 1;
}
```

- [ ] **Step 3: 实现分数弹出动画**

```javascript
// 分数弹出动画
function createScorePopup(gridX, gridY, score) {
    const x = gridX * CONFIG.cellSize + CONFIG.cellSize / 2;
    const y = gridY * CONFIG.cellSize;
    
    gameState.scorePopups.push({
        x: x,
        y: y,
        score: score,
        life: 1.0,
        decay: 0.02,
        vy: -1.5
    });
}

function updateScorePopups() {
    for (let i = gameState.scorePopups.length - 1; i >= 0; i--) {
        const p = gameState.scorePopups[i];
        
        p.y += p.vy;
        p.life -= p.decay;
        
        if (p.life <= 0) {
            gameState.scorePopups.splice(i, 1);
        }
    }
}

function drawScorePopups() {
    gameState.scorePopups.forEach(p => {
        ctx.globalAlpha = p.life;
        ctx.fillStyle = '#ffffff';
        ctx.font = 'bold 16px Arial';
        ctx.textAlign = 'center';
        ctx.fillText(`+${p.score}`, p.x, p.y);
    });
    
    ctx.globalAlpha = 1;
}
```

- [ ] **Step 4: 验证动画效果**

吃食物时应该看到粒子爆炸、分数飞出，蛇移动时有尾迹效果。

---

### Task 8: 速度效果和主题系统

**Files:**
- Modify: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 实现速度效果**

```javascript
// 速度效果
function applySpeedEffect(isSpeedUp) {
    // 清除之前的计时器
    if (gameState.speedBoostTimer) {
        clearTimeout(gameState.speedBoostTimer);
    }
    
    const originalSpeed = gameState.speed;
    
    if (isSpeedUp) {
        gameState.speed = Math.max(CONFIG.minSpeed, gameState.speed - 30);
    } else {
        gameState.speed = Math.min(CONFIG.initialSpeed, gameState.speed + 30);
    }
    
    gameState.speedBoostTimer = setTimeout(() => {
        gameState.speed = originalSpeed;
        gameState.speedBoostTimer = null;
    }, CONFIG.speedBoostDuration);
}
```

- [ ] **Step 2: 实现主题切换 UI**

在 HTML 中添加主题切换按钮：
```html
<div class="controls">
    <button id="themeBtn" class="neon-btn">切换主题</button>
    <button id="pauseBtn" class="neon-btn">暂停</button>
</div>
```

添加 CSS 样式：
```css
.controls {
    margin-top: 20px;
    display: flex;
    justify-content: center;
    gap: 15px;
}

.neon-btn {
    background: transparent;
    border: 1px solid #00ff88;
    color: #00ff88;
    padding: 10px 20px;
    font-family: 'Courier New', monospace;
    font-size: 1rem;
    cursor: pointer;
    transition: all 0.3s ease;
    text-transform: uppercase;
}

.neon-btn:hover {
    background: #00ff88;
    color: #0a0a0a;
    box-shadow: 0 0 10px #00ff88, 0 0 20px #00ff88;
}
```

- [ ] **Step 3: 实现主题切换逻辑**

```javascript
// 主题切换
const themeBtn = document.getElementById('themeBtn');
const themeKeys = Object.keys(THEMES);
let currentThemeIndex = 0;

themeBtn.addEventListener('click', () => {
    currentThemeIndex = (currentThemeIndex + 1) % themeKeys.length;
    gameState.theme = themeKeys[currentThemeIndex];
    
    const theme = THEMES[gameState.theme];
    document.body.style.background = theme.background;
    document.getElementById('gameCanvas').style.borderColor = theme.border;
    document.querySelector('h1').style.color = theme.snakeHead;
    document.querySelector('h1').style.textShadow = `0 0 10px ${theme.snakeHead}, 0 0 20px ${theme.snakeHead}`;
    
    themeBtn.textContent = theme.name;
});
```

- [ ] **Step 4: 实现暂停功能**

```javascript
// 暂停功能
const pauseBtn = document.getElementById('pauseBtn');

function togglePause() {
    gameState.isPaused = !gameState.isPaused;
    pauseBtn.textContent = gameState.isPaused ? '继续' : '暂停';
    
    if (gameState.isPaused) {
        // 显示暂停文字
        ctx.fillStyle = 'rgba(0, 0, 0, 0.7)';
        ctx.fillRect(0, 0, canvas.width, canvas.height);
        ctx.fillStyle = '#00ff88';
        ctx.font = 'bold 30px Arial';
        ctx.textAlign = 'center';
        ctx.fillText('暂停', canvas.width / 2, canvas.height / 2);
    }
}

pauseBtn.addEventListener('click', togglePause);
```

- [ ] **Step 5: 验证功能**

点击主题按钮可以切换三种主题，暂停按钮可以暂停/继续游戏。

---

### Task 9: 游戏状态管理

**Files:**
- Modify: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 实现游戏结束函数**

```javascript
// 游戏结束
function gameOver() {
    gameState.isRunning = false;
    
    if (gameState.animationFrame) {
        cancelAnimationFrame(gameState.animationFrame);
    }
    
    // 死亡动画
    createDeathAnimation();
    
    // 显示游戏结束界面
    setTimeout(() => {
        ctx.fillStyle = 'rgba(0, 0, 0, 0.8)';
        ctx.fillRect(0, 0, canvas.width, canvas.height);
        
        ctx.fillStyle = '#ff0000';
        ctx.font = 'bold 40px Arial';
        ctx.textAlign = 'center';
        ctx.fillText('游戏结束', canvas.width / 2, canvas.height / 2 - 40);
        
        ctx.fillStyle = '#00ff88';
        ctx.font = '24px Arial';
        ctx.fillText(`最终分数: ${gameState.score}`, canvas.width / 2, canvas.height / 2 + 10);
        ctx.fillText(`最高分: ${gameState.highScore}`, canvas.width / 2, canvas.height / 2 + 45);
        
        ctx.fillStyle = '#ffffff';
        ctx.font = '18px Arial';
        ctx.fillText('按任意键重新开始', canvas.width / 2, canvas.height / 2 + 90);
    }, 500);
}

// 死亡动画
function createDeathAnimation() {
    gameState.snake.forEach((segment, index) => {
        setTimeout(() => {
            createParticleExplosion(segment.x, segment.y, '#ff0000');
        }, index * 50);
    });
}
```

- [ ] **Step 2: 实现游戏初始化函数**

```javascript
// 游戏初始化
function initGame() {
    // 重置状态
    gameState.snake = [{ x: 10, y: 10 }];
    gameState.direction = { x: 1, y: 0 };
    gameState.nextDirection = { x: 1, y: 0 };
    gameState.food = null;
    gameState.obstacles = [];
    gameState.score = 0;
    gameState.speed = CONFIG.initialSpeed;
    gameState.isRunning = true;
    gameState.isPaused = false;
    gameState.particles = [];
    gameState.trail = [];
    gameState.scorePopups = [];
    gameState.speedBoostTimer = null;
    
    // 初始化音频
    initAudio();
    
    // 生成第一个食物
    spawnFood();
    
    // 更新分数显示
    updateScoreDisplay();
    
    // 开始游戏循环
    gameState.lastTime = performance.now();
    gameState.accumulator = 0;
    gameState.animationFrame = requestAnimationFrame(gameLoop);
}

// 更新分数显示
function updateScoreDisplay() {
    document.getElementById('currentScore').textContent = gameState.score;
    document.getElementById('highScore').textContent = gameState.highScore;
}
```

- [ ] **Step 3: 实现重新开始游戏监听**

```javascript
// 重新开始游戏
document.addEventListener('keydown', (e) => {
    if (!gameState.isRunning && gameState.snake.length > 0) {
        initGame();
    }
});

canvas.addEventListener('click', () => {
    if (!gameState.isRunning) {
        initGame();
    }
});
```

- [ ] **Step 4: 初始化游戏**

```javascript
// 初始化最高分显示
document.getElementById('highScore').textContent = gameState.highScore;

// 开始游戏
initGame();
```

- [ ] **Step 5: 验证完整游戏**

游戏结束后按任意键或点击画布可以重新开始，分数和最高分正确显示。

---

### Task 10: 最终优化和测试

**Files:**
- Modify: `/Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/index.html`

- [ ] **Step 1: 添加开始界面**

```javascript
// 开始界面
function showStartScreen() {
    ctx.fillStyle = '#0a0a0a';
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    
    drawGrid();
    
    // 标题
    ctx.fillStyle = '#00ff88';
    ctx.font = 'bold 36px Arial';
    ctx.textAlign = 'center';
    ctx.shadowColor = '#00ff88';
    ctx.shadowBlur = 20;
    ctx.fillText('霓虹贪吃蛇', canvas.width / 2, canvas.height / 2 - 60);
    
    // 蛇动画
    ctx.fillStyle = '#00cc66';
    ctx.font = '48px Arial';
    ctx.fillText('🐍', canvas.width / 2, canvas.height / 2 + 20);
    
    // 开始提示
    ctx.fillStyle = '#ffffff';
    ctx.font = '18px Arial';
    ctx.shadowBlur = 0;
    ctx.fillText('点击或按任意键开始', canvas.width / 2, canvas.height / 2 + 80);
    
    // 操作说明
    ctx.fillStyle = '#888888';
    ctx.font = '14px Arial';
    ctx.fillText('方向键/WASD 控制方向', canvas.width / 2, canvas.height / 2 + 120);
    ctx.fillText('空格键 暂停', canvas.width / 2, canvas.height / 2 + 140);
}

// 修改初始化
function init() {
    showStartScreen();
    
    document.addEventListener('keydown', function startHandler(e) {
        document.removeEventListener('keydown', startHandler);
        initGame();
    });
    
    canvas.addEventListener('click', function startHandler() {
        canvas.removeEventListener('click', startHandler);
        initGame();
    });
}

// 启动游戏
init();
```

- [ ] **Step 2: 响应式优化**

```css
/* 响应式设计 */
@media (max-width: 500px) {
    h1 {
        font-size: 1.5rem;
    }
    
    #gameCanvas {
        width: 90vw;
        height: 90vw;
        max-width: 400px;
        max-height: 400px;
    }
    
    .score-board {
        font-size: 1rem;
    }
    
    .neon-btn {
        padding: 8px 16px;
        font-size: 0.9rem;
    }
}
```

- [ ] **Step 3: 最终测试清单**

- [ ] 游戏可以正常开始
- [ ] 蛇可以正常移动和转向
- [ ] 吃到普通食物增加分数和长度
- [ ] 吃到加速食物有加速效果
- [ ] 吃到减速食物有减速效果
- [ ] 碰到墙壁游戏结束
- [ ] 碰到自己游戏结束
- [ ] 碰到障碍物游戏结束
- [ ] 每100分生成新障碍物
- [ ] 分数和最高分正确显示
- [ ] 最高分正确保存到 localStorage
- [ ] 三种主题可以切换
- [ ] 空格键可以暂停/继续
- [ ] 触屏滑动可以控制方向
- [ ] 粒子爆炸效果正常
- [ ] 分数弹出动画正常
- [ ] 尾迹效果正常
- [ ] 音效正常播放
- [ ] 游戏结束后可以重新开始

- [ ] **Step 4: 提交代码**

```bash
git add index.html
git commit -m "feat: 完成霓虹贪吃蛇游戏实现"
```

---

## 实现计划完成

**计划已保存到** `docs/superpowers/plans/2026-05-01-snake-game.md`

**两种执行方式：**

**1. Subagent-Driven（推荐）** - 我为每个 Task 派发独立子代理，任务间进行审查，快速迭代

**2. Inline Execution** - 在当前会话中使用 executing-plans 执行任务，批量执行带检查点

**选择哪种方式？**
