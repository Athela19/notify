import { History, RefreshCw } from 'lucide-react'
import { useEffect, useState } from 'react'
import Alert from '../ui/Alert.tsx'
import Badge from '../ui/Badge.tsx'
import DataTable from '../ui/DataTable.tsx'
import Dialog from '../ui/Dialog.tsx'
import ListEmptyState from '../ui/ListEmptyState.tsx'
import ListErrorState from '../ui/ListErrorState.tsx'
import Pagination from '../ui/Pagination.tsx'
import RowActionsMenu from '../ui/RowActionsMenu.tsx'
import Select from '../ui/Select.tsx'
import { useToast } from '../ui/Toast.tsx'
import { useFormatDateTime } from '../../hooks/useMe.ts'
import { useRedeliverWebhook, useWebhookDeliveries } from '../../hooks/useWebhooks.ts'
import { errorMessage } from '../../lib/errors.ts'
import {
  deliveryStatusLabels,
  deliveryStatusTone,
  eventLabels,
  webhookEvents,
} from '../../lib/webhooks.ts'
import type { DeliveryStatus, WebhookDelivery, WebhookEndpoint } from '../../types/webhook.ts'

const PER_PAGE = 10

type Props = {
  endpoint: WebhookEndpoint | null
  onClose: () => void
}

export default function DeliveriesDialog({ endpoint, onClose }: Props) {
  const formatDateTime = useFormatDateTime()
  const toast = useToast()
  const [status, setStatus] = useState<DeliveryStatus | ''>('')
  const [eventType, setEventType] = useState('')
  const [page, setPage] = useState(1)

  useEffect(() => {
    setStatus('')
    setEventType('')
    setPage(1)
  }, [endpoint?.id])

  const query = useWebhookDeliveries(endpoint?.id ?? null, {
    status,
    event_type: eventType || undefined,
    page,
    per_page: PER_PAGE,
  })
  const redeliver = useRedeliverWebhook(endpoint?.id ?? null)

  const rows = query.data?.deliveries ?? []
  const meta = query.data?.meta
  const hasFilter = Boolean(status || eventType)

  useEffect(() => {
    if (query.isError) {
      toast.push({
        title: 'Gagal memuat riwayat delivery',
        message: errorMessage(query.error),
        tone: 'error',
      })
    }
  }, [query.isError, query.error, toast])

  function runRedeliver(delivery: WebhookDelivery) {
    redeliver.mutate(delivery.id, {
      onSuccess: () => {
        toast.push({
          title: 'Delivery dijadwalkan ulang',
          message: 'Dispatcher akan mengirim event ini pada siklus berikutnya.',
          tone: 'success',
        })
      },
      onError: (err) => {
        toast.push({
          title: 'Gagal menjadwalkan ulang',
          message: errorMessage(err),
          tone: 'error',
        })
      },
    })
  }

  function resetFilters() {
    setStatus('')
    setEventType('')
    setPage(1)
  }

  return (
    <Dialog
      open={endpoint !== null}
      title="Riwayat delivery"
      description={endpoint?.url}
      onClose={onClose}
      className="max-w-5xl"
      header={
        <div className="space-y-3">
          <div className="grid gap-2 sm:grid-cols-2">
            <Select
              label="Status"
              value={status}
              onValueChange={(value) => {
                setStatus(value as DeliveryStatus | '')
                setPage(1)
              }}
              options={[
                { value: '', label: 'Semua status' },
                { value: 'pending', label: deliveryStatusLabels.pending },
                { value: 'success', label: deliveryStatusLabels.success },
                { value: 'failed', label: deliveryStatusLabels.failed },
                { value: 'exhausted', label: deliveryStatusLabels.exhausted },
              ]}
            />
            <Select
              label="Event"
              value={eventType}
              onValueChange={(value) => {
                setEventType(value)
                setPage(1)
              }}
              options={[
                { value: '', label: 'Semua event' },
                ...webhookEvents.map((event) => ({ value: event.value, label: event.label })),
                { value: 'webhook.test', label: 'Test manual' },
              ]}
            />
          </div>
          <Alert tone="info">
            Pengiriman bersifat at-least-once. Gunakan <code>event_id</code> di payload untuk
            menjaga idempotensi penerima.
          </Alert>
        </div>
      }
    >
      <div className="space-y-3">
        <div className="max-h-[55vh] overflow-auto rounded-lg border border-neutral-200">
          {query.isError ? (
            <ListErrorState
              message={errorMessage(query.error)}
              onRetry={() => void query.refetch()}
              className="py-8"
            />
          ) : (
            <DataTable
              rows={rows}
              rowKey={(row) => row.id}
              loading={query.isLoading}
              empty={
                <ListEmptyState
                  icon={History}
                  entity="delivery"
                  hasFilter={hasFilter}
                  onReset={resetFilters}
                  description="Belum ada event yang dikirim ke endpoint ini."
                  className="py-6"
                />
              }
              columns={[
                {
                  key: 'event',
                  header: 'Event',
                  cell: (row) => (
                    <div className="space-y-0.5">
                      <p className="font-medium text-neutral-900">
                        {eventLabels[row.event_type] ?? row.event_type}
                      </p>
                      <p className="font-mono text-[11px] text-neutral-500">{row.event_type}</p>
                    </div>
                  ),
                },
                {
                  key: 'status',
                  header: 'Status',
                  cell: (row) => (
                    <div className="space-y-1">
                      <Badge tone={deliveryStatusTone(row.status)}>
                        {deliveryStatusLabels[row.status]}
                      </Badge>
                      <p className="text-[11px] text-neutral-500">Percobaan {row.attempt}</p>
                    </div>
                  ),
                },
                {
                  key: 'response',
                  header: 'Respons',
                  cell: (row) => (
                    <div className="max-w-[18rem] space-y-0.5 text-[13px]">
                      <p className="text-neutral-700">
                        {row.http_status ? `HTTP ${row.http_status}` : 'Tidak ada respons HTTP'}
                        {row.response_ms != null ? ` · ${row.response_ms} ms` : ''}
                      </p>
                      {row.response_snippet && (
                        <p className="truncate text-[11px] text-neutral-500" title={row.response_snippet}>
                          {row.response_snippet}
                        </p>
                      )}
                    </div>
                  ),
                },
                {
                  key: 'created',
                  header: 'Dibuat',
                  cell: (row) => (
                    <div className="space-y-0.5 text-[13px] text-neutral-600">
                      <p>{formatDateTime(row.created_at)}</p>
                      {row.next_attempt_at && row.status === 'failed' && (
                        <p className="text-[11px] text-warning">
                          Berikutnya {formatDateTime(row.next_attempt_at)}
                        </p>
                      )}
                    </div>
                  ),
                },
                {
                  key: 'actions',
                  header: <span className="sr-only">Aksi</span>,
                  headerClassName: 'text-right',
                  className: 'text-right',
                  cell: (row) => (
                    <RowActionsMenu
                      label={`Aksi untuk delivery ${eventLabels[row.event_type] ?? row.event_type}`}
                      items={[
                        {
                          label: 'Kirim ulang',
                          icon: RefreshCw,
                          disabled: redeliver.isPending || row.status === 'pending',
                          onSelect: () => runRedeliver(row),
                        },
                      ]}
                    />
                  ),
                },
              ]}
            />
          )}
        </div>

        <Pagination
          meta={meta}
          page={page}
          compact
          loading={query.isLoading || query.isFetching}
          onChange={setPage}
          label="delivery"
        />
      </div>
    </Dialog>
  )
}
