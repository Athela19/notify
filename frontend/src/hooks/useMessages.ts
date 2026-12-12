import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { QueryClient } from '@tanstack/react-query'
import { useSyncExternalStore } from 'react'
import { isActiveConversation } from '../lib/activeConversation.ts'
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
import type { Conversation, CursorMeta, Message, MessageStatus } from '../types/message.ts'

type ConversationListResponse = {
  data: { conversations: Conversation[] }
  meta?: CursorMeta | null
}

type InfiniteConversationListResponse = {
  pages: ConversationListResponse[]
  pageParams: unknown[]
}

type ConvMessagesResponse = {
  data: { messages: Message[] }
  meta?: CursorMeta | null
}

export type InfiniteConvMessages = {
  pages: ConvMessagesResponse[]
  pageParams: unknown[]
}

type ConvCache = ConversationListResponse | InfiniteConversationListResponse

function mapConversations(
  cache: ConvCache | undefined,
  mapRows: (rows: Conversation[]) => Conversation[],
): ConvCache | undefined {
  if (!cache) {
    return cache
  }
  if ('pages' in cache) {
    return {
      ...cache,
      pages: cache.pages.map((page) => ({
        ...page,
        data: { ...page.data, conversations: mapRows(page.data.conversations ?? []) },
      })),
    }
  }
  return {
    ...cache,
    data: { ...cache.data, conversations: mapRows(cache.data.conversations ?? []) },
  }
}

function takeConversation(
  rows: Conversation[],
  id: string,
): [Conversation, Conversation[]] | null {
  const index = rows.findIndex((c) => c.id === id)
  if (index < 0) {
    return null
  }
  const rest = rows.slice()
  const [row] = rest.splice(index, 1)
  return [row, rest]
}

export function patchDeviceInConversations(
  queryClient: QueryClient,
  deviceId: string,
  status: string,
) {
  queryClient.setQueriesData(
    { queryKey: ['conversations'] },
    (prev: ConvCache | undefined) =>
      mapConversations(prev, (rows) =>
        rows.map((c) => (c.device_id === deviceId ? { ...c, device_status: status } : c)),
      ),
  )
}

export function patchConversationRead(queryClient: QueryClient, conversationId: string) {
  queryClient.setQueriesData({ queryKey: ['conversations'] }, (prev: ConvCache | undefined) =>
    mapConversations(prev, (rows) =>
      rows.map((c) => (c.id === conversationId && c.unread_count !== 0 ? { ...c, unread_count: 0 } : c)),
    ),
  )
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
        kind: 'updated'
        message_id: string
        conversation_id: string
        content?: Message['content']
        status?: string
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
    const unreadCount = isActiveConversation(event.conversation_id) ? 0 : event.unread_count
    const patchRow = (row: Conversation): Conversation => ({
      ...row,
      unread_count: unreadCount,
      preview: event.preview ?? row.preview,
      last_message_at: event.last_message_at,
    })
    const isStale = (row: Conversation): boolean =>
      !!row.last_message_at &&
      Date.parse(event.last_message_at) < Date.parse(row.last_message_at)
    queryClient.setQueriesData(
      { queryKey: ['conversations'] },
      (prev: ConvCache | undefined) => {
        if (!prev) {
          return prev
        }
        if ('pages' in prev) {
          let found: Conversation | null = null
          let stale = false
          const pages = prev.pages.map((page) => {
            const taken = takeConversation(page.data.conversations ?? [], event.conversation_id)
            if (!taken) {
              return page
            }
            const [row, rest] = taken
            if (isStale(row)) {
              stale = true
              return page
            }
            found = patchRow(row)
            return { ...page, data: { ...page.data, conversations: rest } }
          })
          if (stale) {
            return prev
          }
          if (!found) {
            void queryClient.invalidateQueries({ queryKey: ['conversations'] })
            return prev
          }
          if (pages.length === 0) {
            pages.push({ data: { conversations: [] }, meta: null })
          }
          const [first, ...rest] = pages
          return {
            ...prev,
            pages: [
              {
                ...first,
                data: { ...first.data, conversations: [found, ...(first.data.conversations ?? [])] },
              },
              ...rest,
            ],
          }
        }
        const taken = takeConversation(prev.data?.conversations ?? [], event.conversation_id)
        if (!taken) {
          void queryClient.invalidateQueries({ queryKey: ['conversations'] })
          return prev
        }
        const [row, rest] = taken
        if (isStale(row)) {
          return prev
        }
        return {
          ...prev,
          data: { ...prev.data, conversations: [patchRow(row), ...rest] },
        }
      },
    )
    return
  }

  if (event.kind === 'updated') {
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
            messages: (page.data.messages ?? []).map((m) =>
              m.id === event.message_id
                ? { ...m, content: event.content ?? m.content }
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
          ? { ...prev, message: { ...prev.message, content: event.content ?? prev.message.content } }
          : prev,
    )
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
            messages: (page.data.messages ?? []).map((m) =>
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
      if (prev.pages.some((page) => (page.data.messages ?? []).some((m) => m.id === created.id))) {
        return prev
      }
      const [first, ...rest] = prev.pages
      return {
        ...prev,
        pages: [
          { ...first, data: { ...first.data, messages: [created, ...(first.data.messages ?? [])] } },
          ...rest,
        ],
      }
    },
  )
  if (!(event.direction === 'inbound' && isActiveConversation(event.conversation_id))) {
    void queryClient.invalidateQueries({ queryKey: ['conversations'] })
  }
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
    onMutate: (id) => {
      patchConversationRead(qc, id)
    },
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: ['conversations'] })
    },
  })
}
