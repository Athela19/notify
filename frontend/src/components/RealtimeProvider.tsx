import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, type ReactNode } from 'react'
import { patchBroadcastCaches } from '../hooks/useBroadcasts.ts'
import { patchDeviceInLists } from '../hooks/useDevices.ts'
import { patchDeviceInConversations, patchMessageCaches } from '../hooks/useMessages.ts'
import { useTenantRealtime, type TenantRealtimeEvent } from '../hooks/useTenantRealtime.ts'
import { setRealtimeConnected } from '../lib/realtimeStore.ts'

export default function RealtimeProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()

  useEffect(() => {
    return () => setRealtimeConnected(false)
  }, [])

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
      }
    },
    [queryClient],
  )

  useTenantRealtime({
    enabled: true,
    onEvent,
    onConnectedChange,
  })

  return children
}
