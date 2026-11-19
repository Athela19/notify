import { History, KeyRound, Pencil, Play, Plus, Trash2, Webhook } from 'lucide-react'
import { useEffect, useState } from 'react'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import VerifyEmailAlert from '../components/devices/VerifyEmailAlert.tsx'
import DeliveriesDialog from '../components/webhooks/DeliveriesDialog.tsx'
import ShowSecretDialog from '../components/webhooks/ShowSecretDialog.tsx'
import WebhookFormDialog from '../components/webhooks/WebhookFormDialog.tsx'
import Button from '../components/ui/Button.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import ListEmptyState from '../components/ui/ListEmptyState.tsx'
import ListErrorState from '../components/ui/ListErrorState.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import ResponsiveDataList from '../components/ui/ResponsiveDataList.tsx'
import RowActionsMenu from '../components/ui/RowActionsMenu.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import StatusBadge from '../components/ui/StatusBadge.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import { useListState, useMobileRows } from '../hooks/useListState.ts'
import { useFormatDateTime, useMe } from '../hooks/useMe.ts'
import {
  useCreateWebhook,
  useDeleteWebhook,
  useRotateWebhook,
  useTestWebhook,
  useUpdateWebhook,
  useWebhooks,
} from '../hooks/useWebhooks.ts'
import { errorMessage, fieldErrors } from '../lib/errors.ts'
import {
  eventLabels,
  webhookStatusLabels,
  webhookStatusTone,
} from '../lib/webhooks.ts'
import type { WebhookEndpoint, WebhookInput, WebhookStatus } from '../types/webhook.ts'

const PER_PAGE = 10

const gridCols =
  'grid grid-cols-[minmax(0,1.6fr)_minmax(0,1.2fr)_minmax(0,0.8fr)_minmax(0,0.9fr)_minmax(0,0.7fr)_3rem] gap-3'

const skeletonColumns = [
  'h-4 w-56',
  'h-5 w-36 rounded-full',
  'h-5 w-20 rounded-full',
  'h-4 w-28',
  'h-4 w-14',
  'ml-auto h-8 w-8',
]

export default function Webhooks() {
  const { data: session } = useMe()
  const formatDateTime = useFormatDateTime()
  const toast = useToast()

  const list = useListState({ initialFilters: { status: '' } })
  const [formOpen, setFormOpen] = useState(false)
  const [editTarget, setEditTarget] = useState<WebhookEndpoint | null>(null)
  const [formFields, setFormFields] = useState<Record<string, string> | undefined>(undefined)
  const [secret, setSecret] = useState<string | null>(null)
  const [secretTitle, setSecretTitle] = useState('Endpoint webhook dibuat')
  const [rotateTarget, setRotateTarget] = useState<WebhookEndpoint | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<WebhookEndpoint | null>(null)
  const [deliveriesTarget, setDeliveriesTarget] = useState<WebhookEndpoint | null>(null)
  const [testingID, setTestingID] = useState<string | null>(null)
  const [verifyOpen, setVerifyOpen] = useState(false)

  const create = useCreateWebhook()
  const update = useUpdateWebhook()
  const remove = useDeleteWebhook()
  const rotate = useRotateWebhook()
  const test = useTestWebhook()

  const verified = Boolean(session?.user.email_verified_at)
  const statusFilter = list.filters.status as '' | WebhookStatus
  const hasActiveFilter = list.query.length > 0 || statusFilter !== ''

  const webhooks = useWebhooks({
    q: list.query || undefined,
    status: statusFilter || undefined,
    page: list.page,
    per_page: PER_PAGE,
  })

  const rows = webhooks.data?.endpoints ?? []
  const meta = webhooks.data?.meta
  const loading = webhooks.isLoading
  const showEmpty = webhooks.isSuccess && rows.length === 0
  const mobile = useMobileRows({
    items: rows,
    page: list.page,
    meta,
    itemKey: (endpoint) => endpoint.id,
  })

  useEffect(() => {
    if (webhooks.isError) {
      toast.push({
        title: 'Gagal memuat webhook',
        message: errorMessage(webhooks.error),
        tone: 'error',
      })
    }
  }, [webhooks.isError, webhooks.error, toast])

  function requireVerified(action: () => void) {
    if (!verified) {
      setVerifyOpen(true)
      return
    }
    action()
  }

  function openCreate() {
    requireVerified(() => {
      setEditTarget(null)
      setFormFields(undefined)
      setFormOpen(true)
    })
  }

  function openEdit(endpoint: WebhookEndpoint) {
    requireVerified(() => {
      setEditTarget(endpoint)
      setFormFields(undefined)
      setFormOpen(true)
    })
  }

  function submitForm(input: WebhookInput) {
    setFormFields(undefined)
    if (editTarget) {
      update.mutate(
        { id: editTarget.id, input },
        {
          onSuccess: () => {
            setFormOpen(false)
            setEditTarget(null)
            toast.push({ title: 'Endpoint diperbarui', tone: 'success' })
          },
          onError: (err) => handleFormError(err, 'Gagal memperbarui endpoint'),
        },
      )
      return
    }
    create.mutate(input, {
      onSuccess: (result) => {
        setFormOpen(false)
        setSecretTitle('Endpoint webhook dibuat')
        setSecret(result.secret)
      },
      onError: (err) => handleFormError(err, 'Gagal membuat endpoint'),
    })
  }

  function handleFormError(err: unknown, title: string) {
    const fields = fieldErrors(err)
    if (Object.keys(fields).length > 0) {
      setFormFields(fields)
      return
    }
    toast.push({ title, message: errorMessage(err), tone: 'error' })
  }

  function runRotate() {
    if (!rotateTarget) {
      return
    }
    rotate.mutate(rotateTarget.id, {
      onSuccess: (result) => {
        setRotateTarget(null)
        setSecretTitle('Secret berhasil dirotasi')
        setSecret(result.secret)
        toast.push({
          title: 'Secret dirotasi',
          message: 'Secret lama masih valid selama 24 jam.',
          tone: 'success',
        })
      },
      onError: (err) =>
        toast.push({ title: 'Gagal merotasi secret', message: errorMessage(err), tone: 'error' }),
    })
  }

  function runDelete() {
    if (!deleteTarget) {
      return
    }
    remove.mutate(deleteTarget.id, {
      onSuccess: () => {
        setDeleteTarget(null)
        toast.push({ title: 'Endpoint dihapus', tone: 'success' })
      },
      onError: (err) =>
        toast.push({ title: 'Gagal menghapus endpoint', message: errorMessage(err), tone: 'error' }),
    })
  }

  function runTest(endpoint: WebhookEndpoint) {
    setTestingID(endpoint.id)
    test.mutate(endpoint.id, {
      onSuccess: () => {
        setTestingID(null)
        toast.push({
          title: 'Test event dijadwalkan',
          message: 'Buka riwayat delivery untuk melihat hasilnya.',
          tone: 'success',
        })
      },
      onError: (err) => {
        setTestingID(null)
        toast.push({
          title: 'Gagal mengirim test',
          message: errorMessage(err),
          tone: 'error',
        })
      },
    })
  }

  function actions(endpoint: WebhookEndpoint) {
    return (
      <RowActionsMenu
        label={`Aksi untuk ${endpoint.url}`}
        items={[
          {
            label: 'Kirim test',
            icon: Play,
            disabled: endpoint.status !== 'active' || testingID === endpoint.id,
            onSelect: () => runTest(endpoint),
          },
          {
            label: 'Riwayat delivery',
            icon: History,
            onSelect: () => setDeliveriesTarget(endpoint),
          },
          { label: 'Edit endpoint', icon: Pencil, onSelect: () => openEdit(endpoint) },
          {
            label: 'Rotasi secret',
            icon: KeyRound,
            onSelect: () => setRotateTarget(endpoint),
          },
          {
            label: 'Hapus endpoint',
            icon: Trash2,
            danger: true,
            onSelect: () => setDeleteTarget(endpoint),
          },
        ]}
      />
    )
  }

  const emptyContent = showEmpty ? (
    <ListEmptyState
      icon={Webhook}
      entity="endpoint webhook"
      hasFilter={hasActiveFilter}
      onReset={list.clearFilters}
      description="Terima event perangkat dan pesan secara real-time di server Anda dengan signature HMAC."
      action={
        <Button onClick={openCreate}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Tambah endpoint
        </Button>
      }
    />
  ) : null

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-4">
      <PageHeader
        title="Webhooks"
        search={
          <SearchInput
            label="Cari webhook"
            value={list.queryInput}
            onChange={(event) => list.setQueryInput(event.target.value)}
            placeholder="Cari URL atau event…"
            maxLength={200}
          />
        }
        filters={
          <FilterSelect
            label="Filter status"
            className="w-full sm:w-52"
            value={statusFilter}
            onValueChange={(next) => list.setFilter('status', next)}
            options={[
              { value: '', label: 'Semua status' },
              { value: 'active', label: webhookStatusLabels.active },
              { value: 'paused', label: webhookStatusLabels.paused },
              { value: 'disabled', label: webhookStatusLabels.disabled },
            ]}
          />
        }
        actions={
          <Button onClick={openCreate} className="h-10 shrink-0 self-center">
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah endpoint
          </Button>
        }
      />

      <ResponsiveDataList
        items={rows}
        itemKey={(endpoint) => endpoint.id}
        columns={[
          { label: 'Endpoint' },
          { label: 'Event' },
          { label: 'Status' },
          { label: 'Terakhir kirim' },
          { label: 'Berhasil' },
          { label: <span className="sr-only">Aksi</span>, className: 'text-right' },
        ]}
        gridCols={gridCols}
        skeletonColumns={skeletonColumns}
        loading={loading}
        busy={loading || webhooks.isFetching}
        empty={emptyContent}
        error={
          webhooks.isError ? (
            <ListErrorState onRetry={() => void webhooks.refetch()} />
          ) : undefined
        }
        footer={
          <Pagination
            meta={meta}
            page={list.page}
            loading={loading || webhooks.isFetching}
            onChange={list.setPage}
            label="endpoint"
            className="shrink-0"
          />
        }
        mobile={{
          items: mobile.items,
          hasMore: mobile.hasMore,
          loadingMore: webhooks.isFetching,
          onLoadMore: () => list.setPage((page) => page + 1),
        }}
        ariaLabel="Daftar endpoint webhook"
        renderRow={(endpoint) => (
          <>
            <span className="min-w-0" role="cell">
              <span className="block truncate font-medium text-neutral-900" title={endpoint.url}>
                {endpoint.url}
              </span>
              {endpoint.consecutive_failures > 0 && (
                <span className="block text-[11px] text-warning">
                  {endpoint.consecutive_failures} kegagalan berturut-turut
                </span>
              )}
            </span>
            <span className="flex flex-wrap gap-1" role="cell">
              {endpoint.events.slice(0, 2).map((event) => (
                <StatusBadge key={event} tone="info">
                  {eventLabels[event] ?? event}
                </StatusBadge>
              ))}
              {endpoint.events.length > 2 && (
                <StatusBadge tone="neutral">+{endpoint.events.length - 2}</StatusBadge>
              )}
            </span>
            <span role="cell">
              <StatusBadge tone={webhookStatusTone(endpoint.status)}>
                {webhookStatusLabels[endpoint.status]}
              </StatusBadge>
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {formatDateTime(endpoint.last_delivery_at)}
            </span>
            <span className="text-neutral-600" role="cell">
              {endpoint.success_rate.toFixed(0)}%
            </span>
            <span className="flex justify-end" role="cell">
              {actions(endpoint)}
            </span>
          </>
        )}
        renderCard={(endpoint) => (
          <>
            <div className="flex items-start justify-between gap-3">
              <p className="min-w-0 break-all font-semibold text-neutral-900">{endpoint.url}</p>
              <div className="flex shrink-0 items-center gap-2">
                <StatusBadge tone={webhookStatusTone(endpoint.status)}>
                  {webhookStatusLabels[endpoint.status]}
                </StatusBadge>
                {actions(endpoint)}
              </div>
            </div>

            <div className="flex flex-wrap gap-1">
              {endpoint.events.slice(0, 3).map((event) => (
                <StatusBadge key={event} tone="info">
                  {eventLabels[event] ?? event}
                </StatusBadge>
              ))}
              {endpoint.events.length > 3 && (
                <StatusBadge tone="neutral">+{endpoint.events.length - 3}</StatusBadge>
              )}
            </div>

            <dl className="grid grid-cols-2 gap-2 text-[13px] text-neutral-500">
              <div>
                <dt>Terakhir kirim</dt>
                <dd className="text-neutral-700">{formatDateTime(endpoint.last_delivery_at)}</dd>
              </div>
              <div>
                <dt>Keberhasilan</dt>
                <dd className="text-neutral-700">{endpoint.success_rate.toFixed(0)}%</dd>
              </div>
              {endpoint.consecutive_failures > 0 && (
                <div className="col-span-2 text-warning">
                  {endpoint.consecutive_failures} kegagalan berturut-turut
                </div>
              )}
            </dl>
          </>
        )}
      />

      <WebhookFormDialog
        open={formOpen}
        endpoint={editTarget}
        loading={create.isPending || update.isPending}
        fields={formFields}
        onClose={() => {
          if (!create.isPending && !update.isPending) {
            setFormOpen(false)
            setEditTarget(null)
            setFormFields(undefined)
          }
        }}
        onSubmit={submitForm}
      />

      <ShowSecretDialog secret={secret} title={secretTitle} onClose={() => setSecret(null)} />

      <DeliveriesDialog endpoint={deliveriesTarget} onClose={() => setDeliveriesTarget(null)} />

      <ConfirmActionDialog
        open={rotateTarget !== null}
        title="Rotasi secret endpoint?"
        description="Secret baru ditampilkan sekali. Signature dengan secret lama masih diterima selama 24 jam agar penerima dapat beralih dengan aman."
        confirmLabel="Rotasi secret"
        loading={rotate.isPending}
        onConfirm={runRotate}
        onClose={() => {
          if (!rotate.isPending) {
            setRotateTarget(null)
          }
        }}
      />

      <ConfirmActionDialog
        open={deleteTarget !== null}
        title="Hapus endpoint webhook?"
        description={`Event untuk ${deleteTarget?.url ?? 'endpoint ini'} akan berhenti dikirim dan seluruh riwayat delivery ikut terhapus.`}
        confirmLabel="Hapus endpoint"
        destructive
        loading={remove.isPending}
        onConfirm={runDelete}
        onClose={() => {
          if (!remove.isPending) {
            setDeleteTarget(null)
          }
        }}
      />

      <VerifyEmailAlert
        open={verifyOpen}
        email={session?.user.email}
        message="Verifikasi email dulu ya sebelum mengelola webhook."
        onClose={() => setVerifyOpen(false)}
      />
    </section>
  )
}
