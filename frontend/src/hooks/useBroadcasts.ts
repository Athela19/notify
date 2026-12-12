import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useSyncExternalStore } from 'react'
import {
  getRealtimeConnected,
  subscribeRealtimeConnected,
} from '../lib/realtimeStore.ts'
import { broadcastsApi, type BroadcastListParams } from '../services/broadcasts.ts'
import type { CreateBroadcastInput } from '../types/broadcast.ts'

type ListOpts = {
  refetchInterval?: number | false
}

export function useBroadcasts(params: BroadcastListParams, opts: ListOpts = {}) {
  const realtimeConnected = useSyncExternalStore(
    subscribeRealtimeConnected,
    getRealtimeConnected,
    () => false,
  )
  return useQuery({
    queryKey: ['broadcasts', params],
    queryFn: () => broadcastsApi.list(params),
    refetchInterval: () => {
      if (opts.refetchInterval === false) {
        return false
      }
      if (opts.refetchInterval != null) {
        return opts.refetchInterval
      }
      return realtimeConnected ? false : 30_000
    },
  })
}

export function useBroadcast(id: string | null) {
  const realtimeConnected = useSyncExternalStore(
    subscribeRealtimeConnected,
    getRealtimeConnected,
    () => false,
  )
  return useQuery({
    queryKey: ['broadcast', id],
    queryFn: () => broadcastsApi.get(id!),
    enabled: !!id,
    refetchInterval: (q) => {
      const status = q.state.data?.broadcast.status
      const active = status === 'scheduled' || status === 'queued' || status === 'running'
      if (!active) {
        return false
      }
      return realtimeConnected ? false : 3000
    },
  })
}

export function useBroadcastRecipients(
  id: string | null,
  active = false,
  params: { page?: number; per_page?: number; status?: string; q?: string } = {},
) {
  const realtimeConnected = useSyncExternalStore(
    subscribeRealtimeConnected,
    getRealtimeConnected,
    () => false,
  )
  return useQuery({
    queryKey: ['broadcast-recipients', id, params],
    queryFn: () => broadcastsApi.recipients(id!, params),
    enabled: !!id,
    placeholderData: (previous) => previous,
    refetchInterval: () => {
      if (!active) {
        return false
      }
      return realtimeConnected ? false : 3000
    },
  })
}

export function useCreateBroadcast() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: CreateBroadcastInput) => broadcastsApi.create(input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['broadcasts'] })
      void qc.invalidateQueries({ queryKey: ['messages'] })
      void qc.invalidateQueries({ queryKey: ['conversations'] })
    },
  })
}

export function useUpdateBroadcastSchedule() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: { scheduled_at?: string; text?: string; name?: string } }) =>
      broadcastsApi.updateSchedule(id, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['broadcasts'] })
      void qc.invalidateQueries({ queryKey: ['broadcast'] })
    },
  })
}

export function useCancelBroadcast() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => broadcastsApi.cancel(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['broadcasts'] })
      void qc.invalidateQueries({ queryKey: ['broadcast'] })
      void qc.invalidateQueries({ queryKey: ['broadcast-recipients'] })
    },
  })
}
