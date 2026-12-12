import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useRef, type ReactNode } from 'react'
import { useTenantRealtime, type TenantRealtimeEvent } from '../hooks/useTenantRealtime.ts'
import { isActiveConversation } from '../lib/activeConversation.ts'
import { setRealtimeConnected } from '../lib/realtimeStore.ts'
import { conversationsApi } from '../services/messages.ts'

export default function RealtimeProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()
  const markReadTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const markReadFor = useRef<string | null>(null)

  useEffect(
    () => () => {
      setRealtimeConnected(false)
      if (markReadTimer.current) {
        clearTimeout(markReadTimer.current)
      }
    },
    [],
  )

  const scheduleActiveMarkRead = useCallback(
    (conversationId: string) => {
      if (markReadTimer.current && markReadFor.current === conversationId) {
        return
      }
      if (markReadTimer.current) {
        clearTimeout(markReadTimer.current)
      }
      markReadFor.current = conversationId
      markReadTimer.current = setTimeout(() => {
        markReadTimer.current = null
        markReadFor.current = null
        if (!isActiveConversation(conversationId)) {
          return
        }
        void conversationsApi
          .read(conversationId)
          .catch(() => undefined)
          .finally(() => {
            void queryClient.invalidateQueries({ queryKey: ['conversations'] })
          })
      }, 300)
    },
    [queryClient],
  )

  const resync = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: ['conversations'] })
    void queryClient.invalidateQueries({ queryKey: ['conversation-messages'] })
    void queryClient.invalidateQueries({ queryKey: ['messages'] })
    void queryClient.invalidateQueries({ queryKey: ['devices'] })
    void queryClient.invalidateQueries({ queryKey: ['broadcasts'] })
    void queryClient.invalidateQueries({ queryKey: ['broadcast'] })
  }, [queryClient])

  const onConnectedChange = useCallback(
    (connected: boolean) => {
      setRealtimeConnected(connected)
      if (connected) {
        resync()
      }
    },
    [resync],
  )

  useEffect(() => {
    const onVisible = () => {
      if (document.visibilityState === 'visible') {
        resync()
      }
    }
    document.addEventListener('visibilitychange', onVisible)
    window.addEventListener('focus', resync)
    return () => {
      document.removeEventListener('visibilitychange', onVisible)
      window.removeEventListener('focus', resync)
    }
  }, [resync])

  const onEvent = useCallback(
    (event: TenantRealtimeEvent) => {
      if (event.type === 'device.status' || event.type === 'device.send_paused') {
        void queryClient.invalidateQueries({ queryKey: ['devices'] })
        void queryClient.invalidateQueries({ queryKey: ['conversations'] })
        return
      }
      if (event.type === 'broadcast.updated') {
        void queryClient.invalidateQueries({ queryKey: ['broadcasts'] })
        void queryClient.invalidateQueries({ queryKey: ['broadcast', event.broadcast_id] })
        void queryClient.invalidateQueries({
          queryKey: ['broadcast-recipients', event.broadcast_id],
        })
        return
      }
      if (event.type === 'message.created') {
        void queryClient.invalidateQueries({
          queryKey: ['conversation-messages', event.conversation_id],
        })
        void queryClient.invalidateQueries({ queryKey: ['messages'] })
        if (event.direction === 'inbound' && isActiveConversation(event.conversation_id)) {
          scheduleActiveMarkRead(event.conversation_id)
        } else {
          void queryClient.invalidateQueries({ queryKey: ['conversations'] })
        }
        return
      }
      if (event.type === 'message.updated' || event.type === 'message.status') {
        void queryClient.invalidateQueries({
          queryKey: ['conversation-messages', event.conversation_id],
        })
        void queryClient.invalidateQueries({ queryKey: ['message', event.message_id] })
        return
      }
      if (event.type === 'conversation.updated') {
        if (event.unread_count > 0 && isActiveConversation(event.conversation_id)) {
          scheduleActiveMarkRead(event.conversation_id)
        } else {
          void queryClient.invalidateQueries({ queryKey: ['conversations'] })
        }
      }
    },
    [queryClient, scheduleActiveMarkRead],
  )

  useTenantRealtime({
    enabled: true,
    onEvent,
    onConnectedChange,
  })

  return children
}
