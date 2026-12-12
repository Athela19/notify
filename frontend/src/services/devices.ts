import { API_BASE, apiRequest, apiRequestWithMeta } from './http.ts'
import type {
  CreateDeviceInput,
  DeviceListMeta,
  DeviceListParams,
  DeviceListResponse,
  DeviceResponse,
} from '../types/device.ts'

function listQuery(params: DeviceListParams = {}): string {
  const query = new URLSearchParams()
  if (params.q?.trim()) {
    query.set('q', params.q.trim())
  }
  if (params.status) {
    query.set('status', params.status)
  }
  query.set('page', String(params.page ?? 1))
  query.set('per_page', String(params.per_page ?? 10))
  const value = query.toString()
  return value ? `?${value}` : ''
}

export const devicesApi = {
  list: (params: DeviceListParams = {}) =>
    apiRequestWithMeta<DeviceListResponse, DeviceListMeta>(`/devices${listQuery(params)}`),
  get: (id: string) => apiRequest<DeviceResponse>(`/devices/${id}`),
  create: (input: CreateDeviceInput) =>
    apiRequest<DeviceResponse>('/devices', { method: 'POST', body: input }),
  remove: (id: string) => apiRequest<void>(`/devices/${id}`, { method: 'DELETE' }),
  connect: (id: string) => apiRequest<DeviceResponse>(`/devices/${id}/connect`, { method: 'POST' }),
  disconnect: (id: string) =>
    apiRequest<DeviceResponse>(`/devices/${id}/disconnect`, { method: 'POST' }),
  logout: (id: string) => apiRequest<DeviceResponse>(`/devices/${id}/logout`, { method: 'POST' }),
  deactivate: (id: string) =>
    apiRequest<DeviceResponse>(`/devices/${id}/deactivate`, { method: 'POST' }),
  activate: (id: string) =>
    apiRequest<DeviceResponse>(`/devices/${id}/activate`, { method: 'POST' }),
  reconnect: (id: string) =>
    apiRequest<DeviceResponse>(`/devices/${id}/reconnect`, { method: 'POST' }),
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
