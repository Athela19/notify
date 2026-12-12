import { useQuery } from '@tanstack/react-query'
import { eventLabels, webhookEvents } from '../lib/webhooks.ts'
import { metaApi } from '../services/meta.ts'
import type { Meta } from '../types/meta.ts'

export function useMeta() {
  return useQuery({
    queryKey: ['meta'],
    queryFn: metaApi.get,
    staleTime: Infinity,
    retry: false,
  })
}

export function useMetaList(key: keyof Meta, fallback: string[]): string[] {
  const { data } = useMeta()
  const values = data?.[key]
  return values && values.length > 0 ? values : fallback
}

export function useWebhookEventOptions(): Array<{ value: string; label: string }> {
  const values = useMetaList(
    'webhook_events',
    webhookEvents.map((event) => event.value),
  )
  return values.map((value) => ({ value, label: eventLabels[value] ?? value }))
}
