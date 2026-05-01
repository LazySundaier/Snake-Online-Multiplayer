import { useEffect, useRef, useCallback } from 'react'
import type { Message, RoomState, RoomInfo } from '../types'
import type { GameState, PlayerRank } from '../game/types'
import { useAppStore } from '../store/appStore'
import { useGameStore } from '../store/gameStore'
import { getDeviceId } from '../utils/deviceId'

// 全局 WebSocket 单例
let globalWs: WebSocket | null = null

function getOrCreateWebSocket(): WebSocket {
  if (globalWs && globalWs.readyState === WebSocket.OPEN) {
    return globalWs
  }
  
  const host = window.location.hostname
  const wsUrl = `ws://${host}:8080/ws`
  
  console.log('Creating new WebSocket connection to:', wsUrl)
  const ws = new WebSocket(wsUrl)
  
  ws.onopen = () => {
    console.log('WebSocket connected to', wsUrl)
    const deviceId = getDeviceId()
    ws.send(JSON.stringify({ type: 'device_id', data: { deviceId }, timestamp: Date.now() }))
  }
  
  ws.onmessage = (event) => {
    try {
      const message: Message = JSON.parse(event.data)
      handleMessage(message)
    } catch (err) {
      console.error('Failed to parse message:', err)
    }
  }
  
  ws.onerror = (error) => {
    console.error('WebSocket error:', error)
  }
  
  ws.onclose = () => {
    console.log('WebSocket disconnected')
    globalWs = null
    // 3秒后重连
    setTimeout(() => {
      if (!globalWs) {
        getOrCreateWebSocket()
      }
    }, 3000)
  }
  
  globalWs = ws
  return ws
}

export function useWebSocket() {
  const wsRef = useRef<WebSocket | null>(null)
  
  useEffect(() => {
    wsRef.current = getOrCreateWebSocket()
  }, [])
  
  const send = useCallback((type: string, data: Record<string, unknown>) => {
    const ws = wsRef.current || globalWs
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.warn('WebSocket not connected')
      return
    }
    
    const message: Message = {
      type,
      data,
      timestamp: Date.now(),
    }
    console.log('Sending message:', message)
    ws.send(JSON.stringify(message))
  }, [])
  
  const disconnect = useCallback(() => {
    // 不断开全局连接，只清除引用
    wsRef.current = null
  }, [])
  
  return { send, disconnect }
}

function handleMessage(message: Message) {
  console.log('Received message:', message.type, message.data)
  const { setRoomState, setError, setPage, setRoomList } = useAppStore.getState()
  const { setGameState, setMyPlayerId } = useGameStore.getState()
  
  switch (message.type) {
    case 'room_state':
      console.log('Setting room state:', message.data)
      const roomData = message.data as unknown as RoomState
      
      if (roomData.status === 'destroyed') {
        console.log('Room destroyed, returning to lobby')
        setRoomState(null)
        useGameStore.getState().resetGame()
        setPage('lobby')
        return
      }
      
      console.log('Updating room state with players:', roomData.players)
      setRoomState(roomData)
      
      if (roomData.status === 'settlement') {
        // Already in settlement, overlay will show
      } else if (roomData.status === 'waiting') {
        // Reset game state and go to room page
        useGameStore.getState().resetGame()
        setPage('room')
      } else if (roomData.status === 'playing') {
        setPage('game')
      }
      break
      
    case 'room_list':
      console.log('Setting room list:', message.data)
      setRoomList(message.data as unknown as RoomInfo[])
      break
      
    case 'game_state':
      console.log('Setting game state:', message.data)
      setGameState(message.data as unknown as GameState)
      setPage('game')
      const deviceId = getDeviceId()
      setMyPlayerId(deviceId)
      break
      
    case 'game_over':
      console.log('Game over:', message.data)
      const rankings = message.data as unknown as PlayerRank[]
      useGameStore.getState().setRankings(rankings)
      useGameStore.getState().setIsSettling(true)
      break
      
    case 'error':
      setError(message.data.message as string)
      break
  }
}
