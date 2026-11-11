import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError } from '../services/http.ts'
import { devicesApi } from '../services/devices.ts'
import type { CreateDeviceInput, Device } from '../types/device.ts'

export const deviceKeys = {
  all: ['devices'] as const,
}

function retryUnlessClientError(failureCount: number, error: Error) {
  if (error instanceof ApiError && error.status >= 400 && error.status < 500) {
    return false
  }
  return failureCount < 2
}

export function useDevices() {
  return useQuery({
    queryKey: deviceKeys.all,
    queryFn: async () => {
      const data = await devicesApi.list()
      return data.devices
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
    mutationFn: (device: Device) => devicesApi.connect(device.id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: deviceKeys.all }),
  })
}
