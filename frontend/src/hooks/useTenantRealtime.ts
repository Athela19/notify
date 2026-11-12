import { useEffect, useRef } from 'react'
import { tenantRealtimeURL } from '../services/realtime.ts'
import type { BroadcastStatus } from '../types/broadcast.ts'
import type { DeviceStatus } from '../types/device.ts'

export type TenantRealtimeEvent =
  | { type: 'device.status'; device_id: string; status: DeviceStatus; occurred_at?: string }
  | { type: 'device.error'; device_id: string; code: string; message: string }
  | {
      type: 'broadcast.updated'
      broadcast_id: string
      device_id: string
      status: BroadcastStatus
      total: number
      queued: number
      sent: number
      failed: number
      skipped: number
    }

type Options = {
  enabled: boolean
  onEvent: (event: TenantRealtimeEvent) => void
  onConnectedChange?: (connected: boolean) => void
}

export function useTenantRealtime({ enabled, onEvent, onConnectedChange }: Options) {
  const onEventRef = useRef(onEvent)
  onEventRef.current = onEvent
  const onConnectedChangeRef = useRef(onConnectedChange)
  onConnectedChangeRef.current = onConnectedChange

  useEffect(() => {
    if (!enabled) {
      onConnectedChangeRef.current?.(false)
      return
    }

    let closed = false
    let socket: WebSocket | null = null
    let retry = 0
    let timer: ReturnType<typeof setTimeout> | undefined

    function open() {
      if (closed) {
        return
      }
      socket = new WebSocket(tenantRealtimeURL())
      socket.onopen = () => {
        retry = 0
        onConnectedChangeRef.current?.(true)
      }
      socket.onclose = () => {
        onConnectedChangeRef.current?.(false)
        if (closed) {
          return
        }
        const delay = Math.min(1000 * 2 ** retry, 15000)
        retry += 1
        timer = setTimeout(open, delay)
      }
      socket.onerror = () => {
        socket?.close()
      }
      socket.onmessage = (message) => {
        try {
          const data = JSON.parse(String(message.data)) as TenantRealtimeEvent
          if (data && typeof data.type === 'string') {
            onEventRef.current(data)
          }
        } catch {
          /* ignore malformed */
        }
      }
    }

    open()
    return () => {
      closed = true
      onConnectedChangeRef.current?.(false)
      if (timer) {
        clearTimeout(timer)
      }
      socket?.close()
    }
  }, [enabled])
}
