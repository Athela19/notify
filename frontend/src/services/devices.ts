import { API_BASE, apiRequest } from './http.ts'
import type { CreateDeviceInput, DeviceListResponse, DeviceResponse } from '../types/device.ts'

export const devicesApi = {
  list: () => apiRequest<DeviceListResponse>('/devices'),
  create: (input: CreateDeviceInput) =>
    apiRequest<DeviceResponse>('/devices', { method: 'POST', body: input }),
  remove: (id: string) => apiRequest<void>(`/devices/${id}`, { method: 'DELETE' }),
  connect: (id: string) => apiRequest<DeviceResponse>(`/devices/${id}/connect`, { method: 'POST' }),
}

export function deviceWSURL(id: string): string {
  const path = `${API_BASE}/devices/${id}/ws`
  if (path.startsWith('http://') || path.startsWith('https://')) {
    const url = new URL(path)
    url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
    return url.toString()
  }
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${proto}//${window.location.host}${path}`
}
