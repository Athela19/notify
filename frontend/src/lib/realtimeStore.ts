let connected = false
const listeners = new Set<() => void>()

export function setRealtimeConnected(value: boolean) {
  if (connected === value) {
    return
  }
  connected = value
  for (const listener of listeners) {
    listener()
  }
}

export function getRealtimeConnected(): boolean {
  return connected
}

export function subscribeRealtimeConnected(listener: () => void): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}
