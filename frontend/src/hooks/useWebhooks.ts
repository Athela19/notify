import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { webhooksApi } from '../services/webhooks.ts'
import type {
  DeliveryListParams,
  WebhookDelivery,
  WebhookEndpoint,
  WebhookInput,
  WebhookListParams,
} from '../types/webhook.ts'

export const webhookKeys = {
  all: ['webhooks'] as const,
  list: (params: WebhookListParams) => [...webhookKeys.all, 'list', params] as const,
  deliveries: (id: string, params: DeliveryListParams) =>
    [...webhookKeys.all, 'deliveries', id, params] as const,
}

export function useWebhooks(params: WebhookListParams) {
  return useQuery({
    queryKey: webhookKeys.list(params),
    queryFn: async () => {
      const result = await webhooksApi.list(params)
      return {
        endpoints: result.data.endpoints,
        meta: result.meta ?? { page: 1, per_page: 10, total: 0, total_pages: 0 },
      }
    },
    placeholderData: (previous) => previous,
    staleTime: 15_000,
  })
}

export function useWebhookDeliveries(id: string | null, params: DeliveryListParams) {
  return useQuery<{ deliveries: WebhookDelivery[]; meta: { page: number; per_page: number; total: number; total_pages: number } }>({
    queryKey: webhookKeys.deliveries(id ?? '', params),
    queryFn: async () => {
      const result = await webhooksApi.deliveries(id!, params)
      return {
        deliveries: result.data.deliveries,
        meta: result.meta ?? { page: 1, per_page: 10, total: 0, total_pages: 0 },
      }
    },
    enabled: Boolean(id),
    placeholderData: (previous) => previous,
    staleTime: 5_000,
  })
}

export function useCreateWebhook() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: WebhookInput) => webhooksApi.create(input),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: webhookKeys.all }),
  })
}

export function useUpdateWebhook() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: WebhookInput }) =>
      webhooksApi.update(id, input),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: webhookKeys.all }),
  })
}

export function useDeleteWebhook() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => webhooksApi.remove(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: webhookKeys.all }),
  })
}

export function useRotateWebhook() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => webhooksApi.rotate(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: webhookKeys.all }),
  })
}

export function useTestWebhook() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => webhooksApi.test(id),
    onSuccess: (_data, id) => {
      queryClient.invalidateQueries({ queryKey: webhookKeys.all })
      queryClient.invalidateQueries({ queryKey: [...webhookKeys.all, 'deliveries', id] })
    },
  })
}

export function useRedeliverWebhook(endpointID: string | null) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (deliveryID: string) => webhooksApi.redeliver(deliveryID),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: webhookKeys.all })
      if (endpointID) {
        queryClient.invalidateQueries({ queryKey: [...webhookKeys.all, 'deliveries', endpointID] })
      }
    },
  })
}

export function isWebhookEndpoint(value: unknown): value is WebhookEndpoint {
  return typeof value === 'object' && value !== null && 'id' in value
}
