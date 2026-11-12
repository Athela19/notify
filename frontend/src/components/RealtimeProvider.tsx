import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, type ReactNode } from 'react'
import { patchBroadcastCaches } from '../hooks/useBroadcasts.ts'
import { patchDeviceInLists } from '../hooks/useDevices.ts'
import { useTenantRealtime, type TenantRealtimeEvent } from '../hooks/useTenantRealtime.ts'
import { setRealtimeConnected } from '../lib/realtimeStore.ts'

export default function RealtimeProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()

  useEffect(() => {
    return () => setRealtimeConnected(false)
  }, [])

  const onEvent = useCallback(
    (event: TenantRealtimeEvent) => {
      if (event.type === 'device.status') {
        patchDeviceInLists(queryClient, {
          id: event.device_id,
          status: event.status,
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
        })
      }
    },
    [queryClient],
  )

  useTenantRealtime({
    enabled: true,
    onEvent,
    onConnectedChange: setRealtimeConnected,
  })

  return children
}
