import { useEffect, useRef, useCallback } from 'react'
import type { Message, RoomState } from '../types'
import type { GameState } from '../game/types'
import { useAppStore } from '../store/appStore'
import { useGameStore } from '../store/gameStore'

export function useWebSocket() {
  const wsRef = useRef<WebSocket | null>(null)
  const connectRef = useRef<(() => void) | null>(null)
  const { setError } = useAppStore()
  
  const connect = useCallback(() => {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/ws`
    
    const ws = new WebSocket(wsUrl)
    
    ws.onopen = () => {
      console.log('WebSocket connected')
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
      setError('连接失败，请重试')
    }
    
    ws.onclose = () => {
      console.log('WebSocket disconnected')
      setTimeout(() => connectRef.current?.(), 3000)
    }
    
    wsRef.current = ws
  }, [setError])
  
  useEffect(() => {
    connectRef.current = connect
  }, [connect])
  
  const send = useCallback((type: string, data: Record<string, unknown>) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      const message: Message = {
        type,
        data,
        timestamp: Date.now(),
      }
      wsRef.current.send(JSON.stringify(message))
    }
  }, [])
  
  const disconnect = useCallback(() => {
    if (wsRef.current) {
      wsRef.current.close()
      wsRef.current = null
    }
  }, [])
  
  useEffect(() => {
    connect()
    return () => disconnect()
  }, [connect, disconnect])
  
  return { send, disconnect }
}

function handleMessage(message: Message) {
  const { setRoomState, setError } = useAppStore.getState()
  const { setGameState } = useGameStore.getState()
  
  switch (message.type) {
    case 'room_state':
      setRoomState(message.data as unknown as RoomState)
      break
      
    case 'game_state':
      setGameState(message.data as unknown as GameState)
      break
      
    case 'game_over':
      break
      
    case 'error':
      setError(message.data.message as string)
      break
  }
}
