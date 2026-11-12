import { API_BASE } from './http.ts'

export function tenantRealtimeURL(): string {
  const path = `${API_BASE}/realtime/ws`
  if (path.startsWith('http://') || path.startsWith('https://')) {
    const url = new URL(path)
    url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
    return url.toString()
  }
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${proto}//${window.location.host}${path}`
}
