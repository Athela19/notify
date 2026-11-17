import { History, KeyRound, Pencil, Play, Plus, Trash2, Webhook } from 'lucide-react'
import { useEffect, useState } from 'react'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import VerifyEmailAlert from '../components/devices/VerifyEmailAlert.tsx'
import DeliveriesDialog from '../components/webhooks/DeliveriesDialog.tsx'
import ShowSecretDialog from '../components/webhooks/ShowSecretDialog.tsx'
import WebhookFormDialog from '../components/webhooks/WebhookFormDialog.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import EmptyState from '../components/ui/EmptyState.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import IconButton from '../components/ui/IconButton.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import ResponsiveDataList from '../components/ui/ResponsiveDataList.tsx'
import SearchFilterBar from '../components/ui/SearchFilterBar.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import { useFormatDateTime, useMe } from '../hooks/useMe.ts'
import {
  useCreateWebhook,
  useDeleteWebhook,
  useRotateWebhook,
  useTestWebhook,
  useUpdateWebhook,
  useWebhooks,
} from '../hooks/useWebhooks.ts'
import { errorMessage } from '../lib/errors.ts'
import {
  eventLabels,
  webhookStatusLabels,
  webhookStatusTone,
} from '../lib/webhooks.ts'
import type { WebhookEndpoint, WebhookInput, WebhookStatus } from '../types/webhook.ts'

const PER_PAGE = 10

const gridCols =
  'grid grid-cols-[minmax(0,1.6fr)_minmax(0,1.2fr)_minmax(0,0.8fr)_minmax(0,0.9fr)_minmax(0,0.7fr)_minmax(0,1.6fr)] gap-3'

const skeletonColumns = [
  'h-4 w-56',
  'h-5 w-36 rounded-full',
  'h-5 w-20 rounded-full',
  'h-4 w-28',
  'h-4 w-14',
  'ml-auto h-8 w-44',
]

type Feedback = {
  title: string
  message: string
  tone: 'success' | 'error' | 'info'
}

export default function Webhooks() {
  const { data: session } = useMe()
  const formatDateTime = useFormatDateTime()
  const toast = useToast()

  const [queryInput, setQueryInput] = useState('')
  const [query, setQuery] = useState('')
  const [statusFilter, setStatusFilter] = useState<'' | WebhookStatus>('')
  const [page, setPage] = useState(1)

  const [formOpen, setFormOpen] = useState(false)
  const [editTarget, setEditTarget] = useState<WebhookEndpoint | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const [secret, setSecret] = useState<string | null>(null)
  const [secretTitle, setSecretTitle] = useState('Endpoint webhook dibuat')
  const [rotateTarget, setRotateTarget] = useState<WebhookEndpoint | null>(null)
  const [rotateError, setRotateError] = useState<string | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<WebhookEndpoint | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [deliveriesTarget, setDeliveriesTarget] = useState<WebhookEndpoint | null>(null)
  const [testingID, setTestingID] = useState<string | null>(null)
  const [verifyOpen, setVerifyOpen] = useState(false)
  const [feedback, setFeedback] = useState<Feedback | null>(null)

  const create = useCreateWebhook()
  const update = useUpdateWebhook()
  const remove = useDeleteWebhook()
  const rotate = useRotateWebhook()
  const test = useTestWebhook()

  const verified = Boolean(session?.user.email_verified_at)
  const hasActiveFilter = query.length > 0 || statusFilter !== ''

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQuery(queryInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [queryInput])

  const webhooks = useWebhooks({
    q: query || undefined,
    status: statusFilter || undefined,
    page,
    per_page: PER_PAGE,
  })

  const rows = webhooks.data?.endpoints ?? []
  const meta = webhooks.data?.meta
  const loading = webhooks.isLoading
  const showEmpty = webhooks.isSuccess && rows.length === 0

  useEffect(() => {
    if (webhooks.isError) {
      setFeedback({
        title: 'Gagal memuat webhook',
        message: errorMessage(webhooks.error),
        tone: 'error',
      })
    }
  }, [webhooks.isError, webhooks.error])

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
      setFormError(null)
      setFormOpen(true)
    })
  }

  function openEdit(endpoint: WebhookEndpoint) {
    requireVerified(() => {
      setEditTarget(endpoint)
      setFormError(null)
      setFormOpen(true)
    })
  }

  function submitForm(input: WebhookInput) {
    setFormError(null)
    if (editTarget) {
      update.mutate(
        { id: editTarget.id, input },
        {
          onSuccess: () => {
            setFormOpen(false)
            setEditTarget(null)
            toast.push({ title: 'Endpoint diperbarui', tone: 'success' })
          },
          onError: (err) => setFormError(errorMessage(err)),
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
      onError: (err) => setFormError(errorMessage(err)),
    })
  }

  function runRotate() {
    if (!rotateTarget) {
      return
    }
    setRotateError(null)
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
      onError: (err) => setRotateError(errorMessage(err)),
    })
  }

  function runDelete() {
    if (!deleteTarget) {
      return
    }
    setDeleteError(null)
    remove.mutate(deleteTarget.id, {
      onSuccess: () => {
        setDeleteTarget(null)
        toast.push({ title: 'Endpoint dihapus', tone: 'success' })
      },
      onError: (err) => setDeleteError(errorMessage(err)),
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

  function clearFilters() {
    setQueryInput('')
    setQuery('')
    setStatusFilter('')
    setPage(1)
  }

  const emptyContent = hasActiveFilter ? (
    <EmptyState
      icon={Webhook}
      title="Tidak ada endpoint yang cocok"
      description="Ubah kata kunci atau status, lalu coba lagi."
      action={
        <Button size="sm" variant="outline" onClick={clearFilters}>
          Reset filter
        </Button>
      }
      className="h-full"
    />
  ) : (
    <EmptyState
      icon={Webhook}
      title="Belum ada endpoint webhook"
      description="Terima event device dan pesan secara real-time di server Anda dengan signature HMAC."
      action={
        <Button onClick={openCreate}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Tambah endpoint
        </Button>
      }
      className="h-full"
    />
  )

  function actions(endpoint: WebhookEndpoint) {
    return (
      <span className="flex flex-wrap justify-end gap-1" role="cell">
        <IconButton
          label="Kirim test"
          size="sm"
          variant="ghost"
          disabled={endpoint.status !== 'active' || testingID === endpoint.id}
          onClick={() => runTest(endpoint)}
        >
          <Play className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
        <IconButton
          label="Riwayat delivery"
          size="sm"
          variant="ghost"
          onClick={() => setDeliveriesTarget(endpoint)}
        >
          <History className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
        <IconButton
          label="Edit endpoint"
          size="sm"
          variant="ghost"
          onClick={() => openEdit(endpoint)}
        >
          <Pencil className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
        <IconButton
          label="Rotasi secret"
          size="sm"
          variant="ghost"
          onClick={() => {
            setRotateError(null)
            setRotateTarget(endpoint)
          }}
        >
          <KeyRound className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
        <IconButton
          label="Hapus endpoint"
          size="sm"
          variant="ghost"
          className="text-danger"
          onClick={() => {
            setDeleteError(null)
            setDeleteTarget(endpoint)
          }}
        >
          <Trash2 className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
      </span>
    )
  }

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-4">
      <PageHeader
        title="Webhooks"
        description="Kirim event platform ke endpoint tenant secara real-time dan aman."
        toolbar={
          <SearchFilterBar
            search={
              <SearchInput
                label="Cari webhook"
                value={queryInput}
                onChange={(event) => setQueryInput(event.target.value)}
                placeholder="Cari URL atau event…"
                maxLength={200}
              />
            }
            filters={
              <FilterSelect
                label="Filter status"
                className="w-full sm:w-52"
                value={statusFilter}
                onValueChange={(next) => {
                  setStatusFilter(next as '' | WebhookStatus)
                  setPage(1)
                }}
                options={[
                  { value: '', label: 'Semua status' },
                  { value: 'active', label: webhookStatusLabels.active },
                  { value: 'paused', label: webhookStatusLabels.paused },
                  { value: 'disabled', label: webhookStatusLabels.disabled },
                ]}
              />
            }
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
          { label: 'Aksi', className: 'text-right' },
        ]}
        gridCols={gridCols}
        skeletonColumns={skeletonColumns}
        loading={loading}
        busy={loading || webhooks.isFetching}
        empty={showEmpty ? emptyContent : null}
        footer={
          <Pagination
            meta={meta}
            page={page}
            loading={loading || webhooks.isFetching}
            onChange={setPage}
            label="endpoint"
            className="shrink-0"
          />
        }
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
                <Badge key={event} tone="info">
                  {eventLabels[event] ?? event}
                </Badge>
              ))}
              {endpoint.events.length > 2 && (
                <Badge tone="neutral">+{endpoint.events.length - 2}</Badge>
              )}
            </span>
            <span role="cell">
              <Badge tone={webhookStatusTone(endpoint.status)}>
                {webhookStatusLabels[endpoint.status]}
              </Badge>
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {formatDateTime(endpoint.last_delivery_at)}
            </span>
            <span className="text-neutral-600" role="cell">
              {endpoint.success_rate.toFixed(0)}%
            </span>
            {actions(endpoint)}
          </>
        )}
        renderCard={(endpoint) => (
          <>
            <div className="flex items-start justify-between gap-3">
              <p className="min-w-0 break-all font-semibold text-neutral-900">{endpoint.url}</p>
              <Badge tone={webhookStatusTone(endpoint.status)}>
                {webhookStatusLabels[endpoint.status]}
              </Badge>
            </div>

            <div className="flex flex-wrap gap-1">
              {endpoint.events.slice(0, 3).map((event) => (
                <Badge key={event} tone="info">
                  {eventLabels[event] ?? event}
                </Badge>
              ))}
              {endpoint.events.length > 3 && (
                <Badge tone="neutral">+{endpoint.events.length - 3}</Badge>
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

            <div className="flex flex-wrap gap-1.5">
              <Button
                size="sm"
                variant="outline"
                disabled={endpoint.status !== 'active' || testingID === endpoint.id}
                onClick={() => runTest(endpoint)}
              >
                <Play className="h-3.5 w-3.5" strokeWidth={1.75} aria-hidden="true" />
                Test
              </Button>
              <Button
                size="sm"
                variant="outline"
                onClick={() => setDeliveriesTarget(endpoint)}
              >
                <History className="h-3.5 w-3.5" strokeWidth={1.75} aria-hidden="true" />
                Riwayat
              </Button>
              <Button size="sm" variant="outline" onClick={() => openEdit(endpoint)}>
                <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} aria-hidden="true" />
                Edit
              </Button>
              <Button
                size="sm"
                variant="outline"
                onClick={() => {
                  setRotateError(null)
                  setRotateTarget(endpoint)
                }}
              >
                <KeyRound className="h-3.5 w-3.5" strokeWidth={1.75} aria-hidden="true" />
                Secret
              </Button>
              <Button
                size="sm"
                variant="outline"
                className="text-danger"
                onClick={() => {
                  setDeleteError(null)
                  setDeleteTarget(endpoint)
                }}
              >
                <Trash2 className="h-3.5 w-3.5" strokeWidth={1.75} aria-hidden="true" />
                Hapus
              </Button>
            </div>
          </>
        )}
      />

      <WebhookFormDialog
        open={formOpen}
        endpoint={editTarget}
        loading={create.isPending || update.isPending}
        error={formError}
        onClose={() => {
          if (!create.isPending && !update.isPending) {
            setFormOpen(false)
            setEditTarget(null)
            setFormError(null)
          }
        }}
        onSubmit={submitForm}
      />

      <ShowSecretDialog
        secret={secret}
        title={secretTitle}
        onClose={() => setSecret(null)}
      />

      <DeliveriesDialog endpoint={deliveriesTarget} onClose={() => setDeliveriesTarget(null)} />

      <ConfirmActionDialog
        open={rotateTarget !== null}
        title="Rotasi secret endpoint?"
        description="Secret baru ditampilkan sekali. Signature dengan secret lama masih diterima selama 24 jam agar penerima dapat beralih dengan aman."
        confirmLabel="Rotasi secret"
        loading={rotate.isPending}
        error={rotateError}
        onConfirm={runRotate}
        onClose={() => {
          if (!rotate.isPending) {
            setRotateTarget(null)
            setRotateError(null)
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
        error={deleteError}
        onConfirm={runDelete}
        onClose={() => {
          if (!remove.isPending) {
            setDeleteTarget(null)
            setDeleteError(null)
          }
        }}
      />

      <VerifyEmailAlert
        open={verifyOpen}
        email={session?.user.email}
        message="Verifikasi email dulu ya sebelum mengelola webhook."
        onClose={() => setVerifyOpen(false)}
      />

      <FeedbackDialog
        open={feedback !== null}
        title={feedback?.title ?? ''}
        message={feedback?.message ?? ''}
        tone={feedback?.tone ?? 'info'}
        onClose={() => setFeedback(null)}
      />
    </section>
  )
}
