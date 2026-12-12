import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { QueryClient } from '@tanstack/react-query'
import { useSyncExternalStore } from 'react'
import {
  getRealtimeConnected,
  subscribeRealtimeConnected,
} from '../lib/realtimeStore.ts'
import { broadcastsApi, type BroadcastListParams } from '../services/broadcasts.ts'
import type { Broadcast, BroadcastStatus, CreateBroadcastInput } from '../types/broadcast.ts'

type ListOpts = {
  refetchInterval?: number | false
}

type BroadcastListResponse = {
  data: { broadcasts: Broadcast[] }
  meta: unknown
}

type BroadcastDetailResponse = {
  broadcast: Broadcast
}

export type BroadcastPatch = {
  id: string
  device_id?: string
  status: BroadcastStatus
  total: number
  queued: number
  sent: number
  failed: number
  skipped: number
  scheduled_at?: string | null
}

export function patchBroadcastCaches(queryClient: QueryClient, patch: BroadcastPatch) {
  queryClient.setQueriesData<BroadcastListResponse>({ queryKey: ['broadcasts'] }, (prev) => {
    if (!prev?.data?.broadcasts) {
      return prev
    }
    const idx = prev.data.broadcasts.findIndex((row) => row.id === patch.id)
    if (idx === -1) {
      return prev
    }
    const broadcasts = prev.data.broadcasts.slice()
    broadcasts[idx] = {
      ...broadcasts[idx],
      status: patch.status,
      total: patch.total,
      queued: patch.queued,
      sent: patch.sent,
      failed: patch.failed,
      skipped: patch.skipped,
      scheduled_at: patch.scheduled_at ?? broadcasts[idx].scheduled_at,
    }
    return { ...prev, data: { ...prev.data, broadcasts } }
  })

  queryClient.setQueryData<BroadcastDetailResponse>(['broadcast', patch.id], (prev) => {
    if (!prev?.broadcast) {
      return prev
    }
    return {
      ...prev,
      broadcast: {
        ...prev.broadcast,
        status: patch.status,
        total: patch.total,
        queued: patch.queued,
        sent: patch.sent,
        failed: patch.failed,
        skipped: patch.skipped,
        scheduled_at: patch.scheduled_at ?? prev.broadcast.scheduled_at,
      },
    }
  })

  void queryClient.invalidateQueries({ queryKey: ['broadcast-recipients', patch.id] })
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
