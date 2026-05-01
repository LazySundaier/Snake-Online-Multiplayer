import { getDeviceId } from './deviceId'

const API_BASE = `http://${window.location.hostname}:8080`

export async function getUser(): Promise<string | null> {
  const deviceId = getDeviceId()
  try {
    const res = await fetch(`${API_BASE}/api/user?deviceId=${deviceId}`)
    if (res.ok) {
      const data = await res.json()
      return data.username
    }
  } catch (err) {
    console.error('Failed to get user:', err)
  }
  return null
}

export async function registerUser(username: string): Promise<{ success: boolean; error?: string }> {
  const deviceId = getDeviceId()
  try {
    const res = await fetch(`${API_BASE}/api/user`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceId, username }),
    })
    if (res.ok) {
      return { success: true }
    }
    const data = await res.json()
    return { success: false, error: data.error }
  } catch (err) {
    return { success: false, error: '网络错误' }
  }
}
