import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { QueryClient } from '@tanstack/react-query'
import { useSyncExternalStore } from 'react'
import {
  getRealtimeConnected,
  subscribeRealtimeConnected,
} from '../lib/realtimeStore.ts'
import {
  conversationsApi,
  messagesApi,
  type ConversationListParams,
  type ConversationPageParams,
  type MessageListParams,
} from '../services/messages.ts'
import type { Conversation, CursorMeta, Message, MessageStatus } from '../types/message.ts'

type ConversationListResponse = {
  data: { conversations: Conversation[] }
  meta?: unknown
}

type ConvMessagesResponse = {
  data: { messages: Message[] }
  meta?: CursorMeta | null
}

export type InfiniteConvMessages = {
  pages: ConvMessagesResponse[]
  pageParams: unknown[]
}

export function patchMessageCaches(
  queryClient: QueryClient,
  event:
    | {
        kind: 'created'
        message_id: string
        conversation_id: string
        device_id: string
        direction: 'inbound' | 'outbound'
        msg_type: string
        status: string
        content?: Message['content']
        created_at: string
        to?: string | null
      }
    | {
        kind: 'status'
        message_id: string
        conversation_id: string
        status: string
        failure_code?: string
        failure_reason?: string
      }
    | {
        kind: 'conversation'
        conversation_id: string
        device_id: string
        unread_count: number
        preview?: string
        last_message_at: string
      },
) {
  if (event.kind === 'conversation') {
    queryClient.setQueriesData<ConversationListResponse>({ queryKey: ['conversations'] }, (prev) => {
      if (!prev?.data?.conversations) {
        return prev
      }
      const idx = prev.data.conversations.findIndex((c) => c.id === event.conversation_id)
      if (idx === -1) {
        void queryClient.invalidateQueries({ queryKey: ['conversations'] })
        return prev
      }
      const conversations = prev.data.conversations.slice()
      conversations[idx] = {
        ...conversations[idx],
        unread_count: event.unread_count,
        preview: event.preview ?? conversations[idx].preview,
        last_message_at: event.last_message_at,
      }
      const [row] = conversations.splice(idx, 1)
      conversations.unshift(row)
      return { ...prev, data: { ...prev.data, conversations } }
    })
    return
  }

  if (event.kind === 'status') {
    queryClient.setQueriesData<InfiniteConvMessages>(
      { queryKey: ['conversation-messages', event.conversation_id] },
      (prev) => {
        if (!prev?.pages) {
          return prev
        }
        const pages = prev.pages.map((page) => ({
          ...page,
          data: {
            ...page.data,
            messages: page.data.messages.map((m) =>
              m.id === event.message_id
                ? {
                    ...m,
                    status: event.status as MessageStatus,
                    failure_code: event.failure_code ?? m.failure_code,
                    failure_reason: event.failure_reason ?? m.failure_reason,
                  }
                : m,
            ),
          },
        }))
        return { ...prev, pages }
      },
    )
    queryClient.setQueryData<{ message: Message; status_events: unknown[] }>(
      ['message', event.message_id],
      (prev) =>
        prev
          ? {
              ...prev,
              message: {
                ...prev.message,
                status: event.status as MessageStatus,
                failure_code: event.failure_code ?? prev.message.failure_code,
                failure_reason: event.failure_reason ?? prev.message.failure_reason,
              },
            }
          : prev,
    )
    return
  }

  const created: Message = {
    id: event.message_id,
    tenant_id: '',
    device_id: event.device_id,
    conversation_id: event.conversation_id,
    direction: event.direction,
    type: event.msg_type,
    content: event.content ?? {},
    status: event.status as MessageStatus,
    source: 'platform',
    created_at: event.created_at,
    to: event.to,
  }

  queryClient.setQueriesData<InfiniteConvMessages>(
    { queryKey: ['conversation-messages', event.conversation_id] },
    (prev) => {
      if (!prev?.pages?.length) {
        void queryClient.invalidateQueries({
          queryKey: ['conversation-messages', event.conversation_id],
        })
        return prev
      }
      if (prev.pages.some((page) => page.data.messages.some((m) => m.id === created.id))) {
        return prev
      }
      const [first, ...rest] = prev.pages
      return {
        ...prev,
        pages: [
          { ...first, data: { ...first.data, messages: [created, ...first.data.messages] } },
          ...rest,
        ],
      }
    },
  )
  void queryClient.invalidateQueries({ queryKey: ['conversations'] })
  void queryClient.invalidateQueries({ queryKey: ['messages'] })
}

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

export function useConversations(params: ConversationListParams, enabled = true) {
  const refetchInterval = useRealtimePollInterval(4000)
  return useQuery({
    queryKey: ['conversations', params],
    queryFn: () => conversationsApi.list(params),
    enabled,
    refetchInterval: enabled ? refetchInterval : false,
  })
}

export function useConversationsPage(params: ConversationPageParams, enabled = true) {
  const refetchInterval = useRealtimePollInterval(4000)
  return useQuery({
    queryKey: ['conversations', params],
    queryFn: () => conversationsApi.listPage(params),
    enabled,
    placeholderData: (previous) => previous,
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
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['conversations'] })
    },
  })
}
