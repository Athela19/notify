import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useSyncExternalStore } from 'react'
import {
  getRealtimeConnected,
  subscribeRealtimeConnected,
} from '../lib/realtimeStore.ts'
import {
  conversationsApi,
  messagesApi,
  type ConversationListParams,
  type MessageListParams,
} from '../services/messages.ts'

function useRealtimePollInterval(fallbackMs: number) {
  const realtimeConnected = useSyncExternalStore(
    subscribeRealtimeConnected,
    getRealtimeConnected,
    () => false,
  )
  return realtimeConnected ? false : fallbackMs
}

export function useMessageHistoryPage(params: MessageListParams) {
  return useQuery({
    queryKey: ['messages', 'page', params],
    queryFn: () => messagesApi.listPage(params),
    placeholderData: (previous) => previous,
  })
}

export function useMessage(id: string | null) {
  return useQuery({
    queryKey: ['message', id],
    queryFn: () => messagesApi.get(id!),
    enabled: !!id,
  })
}

export function useSendMessage() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: messagesApi.send,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['messages'] })
      void qc.invalidateQueries({ queryKey: ['conversations'] })
    },
  })
}

export function useResendMessage() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: messagesApi.resend,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['messages'] })
      void qc.invalidateQueries({ queryKey: ['message'] })
      void qc.invalidateQueries({ queryKey: ['conversation-messages'] })
    },
  })
}

export function useHideMessage() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: messagesApi.hide,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['messages'] })
    },
  })
}

export function useConversations(params: ConversationListParams, enabled = true) {
  const refetchInterval = useRealtimePollInterval(4000)
  return useQuery({
    queryKey: ['conversations', params],
    queryFn: () => conversationsApi.list(params),
    enabled,
    refetchInterval: enabled ? refetchInterval : false,
  })
}

export function useConversationsInfinite(params: ConversationListParams, enabled = true) {
  const refetchInterval = useRealtimePollInterval(4000)
  return useInfiniteQuery({
    queryKey: ['conversations', 'infinite', params],
    queryFn: ({ pageParam }) =>
      conversationsApi.list({ ...params, limit: 20, cursor: pageParam ?? undefined }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
    placeholderData: (previous) => previous,
    enabled,
    refetchInterval: enabled ? refetchInterval : false,
  })
}

export function useConvMessages(id: string | null) {
  const refetchInterval = useRealtimePollInterval(3000)
  return useInfiniteQuery({
    queryKey: ['conversation-messages', id],
    queryFn: ({ pageParam }) =>
      conversationsApi.messages(id!, { limit: 50, cursor: pageParam ?? undefined }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.meta?.next_cursor ?? undefined,
    enabled: !!id,
    refetchInterval,
  })
}

export function useReply() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, text, file }: { id: string; text?: string; file?: File | null }) =>
      conversationsApi.reply(id, { text, file }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['conversation-messages'] })
      void qc.invalidateQueries({ queryKey: ['conversations'] })
      void qc.invalidateQueries({ queryKey: ['messages'] })
    },
  })
}

export function useMarkRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: conversationsApi.read,
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: ['conversations'] })
    },
  })
}
