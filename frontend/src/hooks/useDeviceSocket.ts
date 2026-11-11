import { useEffect, useRef } from 'react'
import { deviceWSURL } from '../services/devices.ts'

export type DeviceSocketEvent =
  | { type: 'qr'; payload: string; expires_at?: string }
  | { type: 'status'; status: string; occurred_at?: string }
  | { type: 'error'; code: string; message: string }

type Options = {
  deviceId: string | null
  enabled: boolean
  onEvent: (event: DeviceSocketEvent) => void
}

export function useDeviceSocket({ deviceId, enabled, onEvent }: Options) {
  const onEventRef = useRef(onEvent)
  onEventRef.current = onEvent

  useEffect(() => {
    if (!enabled || !deviceId) {
      return
    }

    let closed = false
    let socket: WebSocket | null = null
    let retry = 0
    let timer: ReturnType<typeof setTimeout> | undefined

    function open() {
      if (closed || !deviceId) {
        return
      }
      socket = new WebSocket(deviceWSURL(deviceId))
      socket.onopen = () => {
        retry = 0
      }
      socket.onclose = () => {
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
          const data = JSON.parse(String(message.data)) as DeviceSocketEvent
          if (data && typeof data.type === 'string') {
            onEventRef.current(data)
          }
        } catch {}
      }
    }

    open()
    return () => {
      closed = true
      if (timer) {
        clearTimeout(timer)
      }
      socket?.close()
    }
  }, [deviceId, enabled])
}
