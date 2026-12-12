import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useRef, type ReactNode } from 'react'
import { patchBroadcastCaches } from '../hooks/useBroadcasts.ts'
import { patchDeviceInLists } from '../hooks/useDevices.ts'
import {
  patchConversationRead,
  patchDeviceInConversations,
  patchMessageCaches,
} from '../hooks/useMessages.ts'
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
        patchConversationRead(queryClient, conversationId)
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

  // Server does not replay missed events, so resync by refetching.
  const resync = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: ['conversations'] })
    void queryClient.invalidateQueries({ queryKey: ['conversation-messages'] })
    void queryClient.invalidateQueries({ queryKey: ['messages'] })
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
      if (event.type === 'device.status') {
        patchDeviceInLists(queryClient, {
          id: event.device_id,
          status: event.status,
        })
        patchDeviceInConversations(queryClient, event.device_id, event.status)
        return
      }
      if (event.type === 'device.send_paused') {
        patchDeviceInLists(queryClient, {
          id: event.device_id,
          send_paused_until: event.send_paused_until,
        })
        return
      }
      if (event.type === 'broadcast.updated') {
        patchBroadcastCaches(queryClient, {
          id: event.broadcast_id,
          device_id: event.device_id,
          status: event.status,
          total: event.total,
          queued: event.queued,
          sent: event.sent,
          failed: event.failed,
          skipped: event.skipped,
          scheduled_at: event.scheduled_at,
        })
        return
      }
      if (event.type === 'message.created') {
        patchMessageCaches(queryClient, {
          kind: 'created',
          message_id: event.message_id,
          conversation_id: event.conversation_id,
          device_id: event.device_id,
          direction: event.direction,
          msg_type: event.msg_type,
          status: event.status,
          content: event.content,
          created_at: event.created_at,
          to: event.to,
        })
        if (event.direction === 'inbound' && isActiveConversation(event.conversation_id)) {
          scheduleActiveMarkRead(event.conversation_id)
        }
        return
      }
      if (event.type === 'message.updated') {
        patchMessageCaches(queryClient, {
          kind: 'updated',
          message_id: event.message_id,
          conversation_id: event.conversation_id,
          content: event.content,
          status: event.status,
        })
        return
      }
      if (event.type === 'message.status') {
        patchMessageCaches(queryClient, {
          kind: 'status',
          message_id: event.message_id,
          conversation_id: event.conversation_id,
          status: event.status,
          failure_code: event.failure_code,
          failure_reason: event.failure_reason,
        })
        return
      }
      if (event.type === 'conversation.updated') {
        patchMessageCaches(queryClient, {
          kind: 'conversation',
          conversation_id: event.conversation_id,
          device_id: event.device_id,
          unread_count: event.unread_count,
          preview: event.preview,
          last_message_at: event.last_message_at,
        })
        if (event.unread_count > 0 && isActiveConversation(event.conversation_id)) {
          scheduleActiveMarkRead(event.conversation_id)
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
