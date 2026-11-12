import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  conversationsApi,
  messagesApi,
  type ConversationListParams,
  type MessageListParams,
} from '../services/messages.ts'

export function useMessages(params: MessageListParams) {
  return useQuery({
    queryKey: ['messages', params],
    queryFn: () => messagesApi.list(params),
    refetchInterval: 5000,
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
  return useQuery({
    queryKey: ['conversations', params],
    queryFn: () => conversationsApi.list(params),
    enabled,
    refetchInterval: enabled ? 4000 : false,
  })
}

export function useConvMessages(id: string | null) {
  return useQuery({
    queryKey: ['conversation-messages', id],
    queryFn: () => conversationsApi.messages(id!, { limit: 50 }),
    enabled: !!id,
    refetchInterval: 3000,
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
