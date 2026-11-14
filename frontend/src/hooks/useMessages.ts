import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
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
  type MessageListParams,
} from '../services/messages.ts'
import type { Conversation, Message, MessageStatus } from '../types/message.ts'

type ConversationListResponse = {
  data: { conversations: Conversation[] }
  meta?: unknown
}

type ConvMessagesResponse = {
  data: { messages: Message[] }
  meta?: unknown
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
    queryClient.setQueriesData<ConvMessagesResponse>(
      { queryKey: ['conversation-messages', event.conversation_id] },
      (prev) => {
        if (!prev?.data?.messages) {
          return prev
        }
        const messages = prev.data.messages.map((m) =>
          m.id === event.message_id
            ? {
                ...m,
                status: event.status as MessageStatus,
                failure_code: event.failure_code ?? m.failure_code,
                failure_reason: event.failure_reason ?? m.failure_reason,
              }
            : m,
        )
        return { ...prev, data: { ...prev.data, messages } }
      },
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

  queryClient.setQueriesData<ConvMessagesResponse>(
    { queryKey: ['conversation-messages', event.conversation_id] },
    (prev) => {
      if (!prev?.data?.messages) {
        void queryClient.invalidateQueries({ queryKey: ['conversation-messages', event.conversation_id] })
        return prev
      }
      if (prev.data.messages.some((m) => m.id === created.id)) {
        return prev
      }
      return {
        ...prev,
        data: { ...prev.data, messages: [...prev.data.messages, created] },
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

export function useMessages(params: MessageListParams) {
  const refetchInterval = useRealtimePollInterval(5000)
  return useQuery({
    queryKey: ['messages', params],
    queryFn: () => messagesApi.list(params),
    refetchInterval,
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

export function useConvMessages(id: string | null) {
  const refetchInterval = useRealtimePollInterval(3000)
  return useQuery({
    queryKey: ['conversation-messages', id],
    queryFn: () => conversationsApi.messages(id!, { limit: 50 }),
    enabled: !!id,
    refetchInterval,
  })
}

export function useReply() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, text }: { id: string; text: string }) => conversationsApi.reply(id, text),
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
