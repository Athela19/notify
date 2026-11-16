import { KeyRound, Plus } from 'lucide-react'
import { useEffect, useState } from 'react'
import CreateKeyDialog from '../components/apikeys/CreateKeyDialog.tsx'
import ShowKeyDialog from '../components/apikeys/ShowKeyDialog.tsx'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import VerifyEmailAlert from '../components/devices/VerifyEmailAlert.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import EmptyState from '../components/ui/EmptyState.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import ResponsiveDataList from '../components/ui/ResponsiveDataList.tsx'
import SearchFilterBar from '../components/ui/SearchFilterBar.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import { useApiKeys, useCreateApiKey, useRevokeApiKey } from '../hooks/useApiKeys.ts'
import { useFormatDateTime, useMe } from '../hooks/useMe.ts'
import { errorMessage } from '../lib/errors.ts'
import type { ApiKey, ApiKeyCreateResult, ApiKeyStatus, CreateApiKeyInput } from '../types/apikey.ts'

const PER_PAGE = 10

const statusLabel: Record<ApiKeyStatus, string> = {
  active: 'Aktif',
  revoked: 'Dicabut',
}

const scopeLabel: Record<string, string> = {
  'messages:send': 'Kirim pesan',
  'messages:read': 'Baca pesan',
}

const gridCols =
  'grid grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,0.9fr)_minmax(0,0.9fr)_minmax(0,0.9fr)_minmax(0,0.75fr)_5rem] gap-3'

const skeletonColumns = [
  'h-4 w-28',
  'h-4 w-32',
  'h-5 w-20 rounded-full',
  'h-4 w-24',
  'h-4 w-24',
  'h-4 w-24',
  'h-5 w-16 rounded-full',
  'ml-auto h-8 w-14',
]

function statusTone(status: ApiKeyStatus): 'success' | 'neutral' {
  return status === 'active' ? 'success' : 'neutral'
}

function maskedKey(key: ApiKey): string {
  return `sk_live_${key.key_prefix}…`
}

type Feedback = {
  title: string
  message: string
  tone: 'success' | 'error' | 'info'
}

export default function ApiKeys() {
  const { data: session } = useMe()
  const formatDateTime = useFormatDateTime()
  const toast = useToast()

  const [createOpen, setCreateOpen] = useState(false)
  const [createError, setCreateError] = useState<string | null>(null)
  const [created, setCreated] = useState<ApiKeyCreateResult | null>(null)
  const [verifyOpen, setVerifyOpen] = useState(false)
  const [revokeTarget, setRevokeTarget] = useState<ApiKey | null>(null)
  const [revokeError, setRevokeError] = useState<string | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)

  const [queryInput, setQueryInput] = useState('')
  const [query, setQuery] = useState('')
  const [statusFilter, setStatusFilter] = useState<'' | ApiKeyStatus>('')
  const [page, setPage] = useState(1)

  const create = useCreateApiKey()
  const revoke = useRevokeApiKey()

  const verified = Boolean(session?.user.email_verified_at)
  const hasActiveFilter = query.length > 0 || statusFilter !== ''

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQuery(queryInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [queryInput])

  const apiKeys = useApiKeys({
    q: query || undefined,
    status: statusFilter || undefined,
    page,
    per_page: PER_PAGE,
  })

  const rows = apiKeys.data?.keys ?? []
  const meta = apiKeys.data?.meta
  const loading = apiKeys.isLoading
  const showEmpty = apiKeys.isSuccess && rows.length === 0

  useEffect(() => {
    if (apiKeys.isError) {
      setFeedback({
        title: 'Gagal memuat API key',
        message: errorMessage(apiKeys.error),
        tone: 'error',
      })
    }
  }, [apiKeys.isError, apiKeys.error])

  function onAdd() {
    if (!verified) {
      setVerifyOpen(true)
      return
    }
    setCreateError(null)
    setCreateOpen(true)
  }

  function submitCreate(input: CreateApiKeyInput) {
    setCreateError(null)
    create.mutate(input, {
      onSuccess: (result) => {
        setCreateOpen(false)
        setCreated(result)
      },
      onError: (err) => setCreateError(errorMessage(err)),
    })
  }

  function runRevoke() {
    if (!revokeTarget) {
      return
    }
    setRevokeError(null)
    revoke.mutate(revokeTarget.id, {
      onSuccess: () => {
        const name = revokeTarget.name
        setRevokeTarget(null)
        toast.push({
          title: 'API key dicabut',
          message: `Key “${name}” tidak dapat dipakai lagi.`,
          tone: 'success',
        })
      },
      onError: (err) => setRevokeError(errorMessage(err)),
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
      icon={KeyRound}
      title="Tidak ada API key yang cocok"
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
      icon={KeyRound}
      title="Belum ada API key"
      description="Buat key untuk integrasi server-to-server. Secret hanya ditampilkan sekali saat dibuat."
      action={
        <Button onClick={onAdd}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Buat API key
        </Button>
      }
      className="h-full"
    />
  )

  const pagination = (
    <Pagination
      meta={meta}
      page={page}
      loading={loading || apiKeys.isFetching}
      onChange={setPage}
      label="API key"
      className="shrink-0"
    />
  )

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-4">
      <PageHeader
        title="API Keys"
        description="Akses programatik ke endpoint pesan dan device."
        toolbar={
          <SearchFilterBar
            search={
              <SearchInput
                label="Cari API key"
                value={queryInput}
                onChange={(event) => setQueryInput(event.target.value)}
                placeholder="Cari nama atau prefix…"
                maxLength={100}
              />
            }
            filters={
              <FilterSelect
                label="Filter status"
                className="w-full sm:w-44"
                value={statusFilter}
                onValueChange={(next) => {
                  setStatusFilter(next as '' | ApiKeyStatus)
                  setPage(1)
                }}
                options={[
                  { value: '', label: 'Semua status' },
                  { value: 'active', label: statusLabel.active },
                  { value: 'revoked', label: statusLabel.revoked },
                ]}
              />
            }
          />
        }
        actions={
          <Button onClick={onAdd} className="h-10 shrink-0 self-center">
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Buat API key
          </Button>
        }
      />

      <ResponsiveDataList
        items={rows}
        itemKey={(key) => key.id}
        columns={[
          { label: 'Nama' },
          { label: 'Key' },
          { label: 'Scope' },
          { label: 'Dibuat' },
          { label: 'Terakhir dipakai' },
          { label: 'Kedaluwarsa' },
          { label: 'Status' },
          { label: 'Aksi', className: 'text-right' },
        ]}
        gridCols={gridCols}
        skeletonColumns={skeletonColumns}
        loading={loading}
        busy={loading || apiKeys.isFetching}
        empty={showEmpty ? emptyContent : null}
        footer={pagination}
        ariaLabel="Daftar API key"
        renderRow={(key) => (
          <>
            <span className="truncate font-medium text-neutral-900" role="cell">
              {key.name}
            </span>
            <span className="truncate font-mono text-[13px] text-neutral-600" role="cell">
              {maskedKey(key)}
            </span>
            <span className="flex flex-wrap gap-1" role="cell">
              {key.scopes.map((scope) => (
                <Badge key={scope} tone="info">
                  {scopeLabel[scope] ?? scope}
                </Badge>
              ))}
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {formatDateTime(key.created_at)}
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {formatDateTime(key.last_used_at)}
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {formatDateTime(key.expires_at)}
            </span>
            <span role="cell">
              <Badge tone={statusTone(key.status)}>{statusLabel[key.status]}</Badge>
            </span>
            <span className="flex justify-end" role="cell">
              {key.status === 'active' ? (
                <Button
                  size="sm"
                  variant="outline"
                  className="text-danger"
                  onClick={() => {
                    setRevokeError(null)
                    setRevokeTarget(key)
                  }}
                >
                  Cabut
                </Button>
              ) : (
                <span className="text-[13px] text-neutral-400">—</span>
              )}
            </span>
          </>
        )}
        renderCard={(key) => (
          <>
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <p className="font-semibold text-neutral-900">{key.name}</p>
                <p className="mt-0.5 truncate font-mono text-[12px] text-neutral-500">
                  {maskedKey(key)}
                </p>
              </div>
              <Badge tone={statusTone(key.status)}>{statusLabel[key.status]}</Badge>
            </div>

            <div className="flex flex-wrap gap-1">
              {key.scopes.map((scope) => (
                <Badge key={scope} tone="info">
                  {scopeLabel[scope] ?? scope}
                </Badge>
              ))}
            </div>

            <dl className="grid grid-cols-2 gap-2 text-[13px] text-neutral-500">
              <div>
                <dt>Dibuat</dt>
                <dd className="text-neutral-700">{formatDateTime(key.created_at)}</dd>
              </div>
              <div>
                <dt>Terakhir dipakai</dt>
                <dd className="text-neutral-700">{formatDateTime(key.last_used_at)}</dd>
              </div>
              <div>
                <dt>Kedaluwarsa</dt>
                <dd className="text-neutral-700">{formatDateTime(key.expires_at)}</dd>
              </div>
            </dl>

            {key.status === 'active' && (
              <Button
                size="sm"
                variant="outline"
                className="w-full text-danger"
                onClick={() => {
                  setRevokeError(null)
                  setRevokeTarget(key)
                }}
              >
                Cabut key
              </Button>
            )}
          </>
        )}
      />

      <CreateKeyDialog
        open={createOpen}
        loading={create.isPending}
        error={createError}
        onClose={() => {
          if (!create.isPending) {
            setCreateOpen(false)
            setCreateError(null)
          }
        }}
        onSubmit={submitCreate}
      />

      <ShowKeyDialog result={created} onClose={() => setCreated(null)} />

      <ConfirmActionDialog
        open={revokeTarget !== null}
        title="Cabut API key?"
        description={`Key “${revokeTarget?.name ?? ''}” akan langsung berhenti bekerja. Integrasi yang masih memakainya akan mendapat 401 UNAUTHORIZED.`}
        confirmLabel="Cabut key"
        destructive
        loading={revoke.isPending}
        error={revokeError}
        onConfirm={runRevoke}
        onClose={() => {
          if (!revoke.isPending) {
            setRevokeTarget(null)
            setRevokeError(null)
          }
        }}
      />

      <VerifyEmailAlert
        open={verifyOpen}
        email={session?.user.email}
        message="Verifikasi email dulu ya sebelum membuat API key."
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
