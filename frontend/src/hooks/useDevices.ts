import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { QueryClient } from '@tanstack/react-query'
import { useSyncExternalStore } from 'react'
import { ApiError } from '../services/http.ts'
import {
  getRealtimeConnected,
  subscribeRealtimeConnected,
} from '../lib/realtimeStore.ts'
import { devicesApi } from '../services/devices.ts'
import type {
  CreateDeviceInput,
  Device,
  DeviceListMeta,
  DeviceListParams,
  DeviceResponse,
  DeviceStatus,
} from '../types/device.ts'

export const deviceKeys = {
  all: ['devices'] as const,
  list: (params: DeviceListParams) => [...deviceKeys.all, 'list', params] as const,
}

export type DeviceListData = {
  devices: Device[]
  meta: DeviceListMeta
}

const TRANSITIONAL: ReadonlySet<DeviceStatus> = new Set(['connecting', 'qr_pending'])

const connectInflight = new Map<string, Promise<DeviceResponse>>()

function retryUnlessClientError(failureCount: number, error: Error) {
  if (error instanceof ApiError && error.status >= 400 && error.status < 500) {
    return false
  }
  return failureCount < 2
}

export function patchDeviceInLists(queryClient: QueryClient, device: Partial<Device> & { id: string }) {
  queryClient.setQueriesData<DeviceListData>({ queryKey: deviceKeys.all }, (prev) => {
    if (!prev) {
      return prev
    }
    const idx = prev.devices.findIndex((row) => row.id === device.id)
    if (idx === -1) {
      return prev
    }
    const devices = prev.devices.slice()
    devices[idx] = { ...devices[idx], ...device }
    return { ...prev, devices }
  })
}

export function useDevices(params: DeviceListParams) {
  const realtimeConnected = useSyncExternalStore(
    subscribeRealtimeConnected,
    getRealtimeConnected,
    () => false,
  )
  return useQuery({
    queryKey: deviceKeys.list(params),
    queryFn: async () => {
      const result = await devicesApi.list(params)
      return {
        devices: result.data.devices,
        meta: result.meta ?? { page: 1, per_page: 10, total: 0, total_pages: 0 },
      }
    },
    placeholderData: (previous) => previous,
    refetchInterval: (query) => {
      if (realtimeConnected) {
        return false
      }
      const rows = query.state.data?.devices ?? []
      return rows.some((device) => TRANSITIONAL.has(device.status)) ? 15_000 : 60_000
    },
    retry: retryUnlessClientError,
  })
}

export function useCreateDevice() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: CreateDeviceInput) => devicesApi.create(input),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: deviceKeys.all }),
  })
}

export function useDeleteDevice() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (device: Device) => devicesApi.remove(device.id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: deviceKeys.all }),
  })
}

export function useConnectDevice() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (device: Device) => {
      const existing = connectInflight.get(device.id)
      if (existing) {
        return existing
      }
      const request = devicesApi.connect(device.id).finally(() => {
        connectInflight.delete(device.id)
      })
      connectInflight.set(device.id, request)
      return request
    },
    onSuccess: (data) => patchDeviceInLists(queryClient, data.device),
  })
}

function useDeviceAction(fn: (id: string) => Promise<DeviceResponse>) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (device: Device) => fn(device.id),
    onSuccess: (data) => {
      patchDeviceInLists(queryClient, data.device)
      void queryClient.invalidateQueries({ queryKey: deviceKeys.all })
    },
  })
}

export function useDisconnectDevice() {
  return useDeviceAction(devicesApi.disconnect)
}

export function useLogoutDevice() {
  return useDeviceAction(devicesApi.logout)
}

export function useReconnectDevice() {
  return useDeviceAction(devicesApi.reconnect)
}

export function useDeactivateDevice() {
  return useDeviceAction(devicesApi.deactivate)
}

export function useActivateDevice() {
  return useDeviceAction(devicesApi.activate)
}
