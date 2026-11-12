import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { broadcastsApi, type BroadcastListParams } from '../services/broadcasts.ts'
import type { CreateBroadcastInput } from '../types/broadcast.ts'

type ListOpts = {
  refetchInterval?: number | false
}

export function useBroadcasts(params: BroadcastListParams, opts: ListOpts = {}) {
  return useQuery({
    queryKey: ['broadcasts', params],
    queryFn: () => broadcastsApi.list(params),
    refetchInterval: opts.refetchInterval ?? 4000,
  })
}

export function useBroadcast(id: string | null) {
  return useQuery({
    queryKey: ['broadcast', id],
    queryFn: () => broadcastsApi.get(id!),
    enabled: !!id,
    refetchInterval: (q) => {
      const status = q.state.data?.broadcast.status
      return status === 'queued' || status === 'running' ? 2500 : false
    },
  })
}

export function useBroadcastRecipients(id: string | null, active = false) {
  return useQuery({
    queryKey: ['broadcast-recipients', id],
    queryFn: () => broadcastsApi.recipients(id!, { per_page: 100 }),
    enabled: !!id,
    refetchInterval: active ? 3000 : false,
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
