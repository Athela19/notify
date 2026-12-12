import { KeyRound, Plus } from 'lucide-react'
import { useEffect, useState } from 'react'
import ApiKeyActionsMenu from '../components/apikeys/ApiKeyActionsMenu.tsx'
import CreateKeyDialog from '../components/apikeys/CreateKeyDialog.tsx'
import ShowKeyDialog from '../components/apikeys/ShowKeyDialog.tsx'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import VerifyEmailAlert from '../components/devices/VerifyEmailAlert.tsx'
import Button from '../components/ui/Button.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import ListEmptyState from '../components/ui/ListEmptyState.tsx'
import ListErrorState from '../components/ui/ListErrorState.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import ResponsiveDataList from '../components/ui/ResponsiveDataList.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import StatusBadge from '../components/ui/StatusBadge.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import { useApiKeys, useCreateApiKey, useRevokeApiKey } from '../hooks/useApiKeys.ts'
import { useListState, useMobileRows } from '../hooks/useListState.ts'
import { useMetaList } from '../hooks/useMeta.ts'
import { useFormatDateTime, useMe } from '../hooks/useMe.ts'
import {
  apiKeyStatusLabels,
  apiKeyStatusOptions,
  apiKeyStatusTone,
} from '../lib/apikeyStatus.ts'
import { errorMessage, fieldErrors } from '../lib/errors.ts'
import type { ApiKey, ApiKeyCreateResult, ApiKeyStatus, CreateApiKeyInput } from '../types/apikey.ts'

const PER_PAGE = 10

const gridCols =
  'grid grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,0.6fr)_3rem] gap-3'

const skeletonColumns = [
  'h-4 w-32',
  'h-4 w-28',
  'h-4 w-28',
  'h-5 w-16 rounded-full',
  'ml-auto h-8 w-8',
]

export default function ApiKeys() {
  const { data: session } = useMe()
  const formatDateTime = useFormatDateTime()
  const toast = useToast()

  const [createOpen, setCreateOpen] = useState(false)
  const [createFields, setCreateFields] = useState<Record<string, string> | undefined>(undefined)
  const [created, setCreated] = useState<ApiKeyCreateResult | null>(null)
  const [verifyOpen, setVerifyOpen] = useState(false)
  const [revokeTarget, setRevokeTarget] = useState<ApiKey | null>(null)
  const list = useListState({ initialFilters: { status: '' } })

  const create = useCreateApiKey()
  const revoke = useRevokeApiKey()

  const verified = Boolean(session?.user.email_verified_at)
  const metaApiKeyStatuses = useMetaList('api_key_statuses', apiKeyStatusOptions)
  const statusFilter = list.filters.status as '' | ApiKeyStatus
  const hasActiveFilter = list.query.length > 0 || statusFilter !== ''

  const apiKeys = useApiKeys({
    q: list.query || undefined,
    status: statusFilter || undefined,
    page: list.page,
    per_page: PER_PAGE,
  })

  const rows = apiKeys.data?.keys ?? []
  const meta = apiKeys.data?.meta
  const loading = apiKeys.isLoading
  const showEmpty = apiKeys.isSuccess && rows.length === 0
  const mobile = useMobileRows({
    items: rows,
    page: list.page,
    meta,
    itemKey: (key) => key.id,
  })

  useEffect(() => {
    if (apiKeys.isError) {
      toast.push({
        title: 'Gagal memuat API key',
        message: errorMessage(apiKeys.error),
        tone: 'error',
      })
    }
  }, [apiKeys.isError, apiKeys.error, toast])

  function onAdd() {
    if (!verified) {
      setVerifyOpen(true)
      return
    }
    setCreateFields(undefined)
    setCreateOpen(true)
  }

  function submitCreate(input: CreateApiKeyInput) {
    setCreateFields(undefined)
    create.mutate(input, {
      onSuccess: (result) => {
        setCreateOpen(false)
        setCreated(result)
      },
      onError: (err) => {
        const fields = fieldErrors(err)
        if (Object.keys(fields).length > 0) {
          setCreateFields(fields)
          return
        }
        toast.push({
          title: 'Gagal membuat kunci API',
          message: errorMessage(err),
          tone: 'error',
        })
      },
    })
  }

  function runRevoke() {
    if (!revokeTarget) {
      return
    }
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
      onError: (err) =>
        toast.push({ title: 'Gagal mencabut API key', message: errorMessage(err), tone: 'error' }),
    })
  }

  const emptyContent = showEmpty ? (
    <ListEmptyState
      icon={KeyRound}
      entity="API key"
      hasFilter={hasActiveFilter}
      onReset={list.clearFilters}
      description="Buat key untuk integrasi server-to-server. Secret hanya ditampilkan sekali saat dibuat."
      action={
        <Button onClick={onAdd}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Buat kunci API
        </Button>
      }
    />
  ) : null

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-6">
      <PageHeader
        title="Kunci API"
        search={
          <SearchInput
            label="Cari API key"
            value={list.queryInput}
            onChange={(event) => list.setQueryInput(event.target.value)}
            placeholder="Cari nama atau prefix…"
            maxLength={100}
          />
        }
        filters={
          <FilterSelect
            label="Filter status"
            className="w-full sm:w-44"
            value={statusFilter}
            onValueChange={(next) => list.setFilter('status', next)}
            options={[
              { value: '', label: 'Semua status' },
              ...metaApiKeyStatuses.map((option) => ({
                value: option,
                label: apiKeyStatusLabels[option as ApiKeyStatus] ?? option,
              })),
            ]}
          />
        }
        actions={
          <Button onClick={onAdd} className="h-10 shrink-0 self-center">
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Buat kunci API
          </Button>
        }
      />

      <ResponsiveDataList
        items={rows}
        itemKey={(key) => key.id}
        columns={[
          { label: 'Nama' },
          { label: 'Dibuat' },
          { label: 'Kedaluwarsa' },
          { label: 'Status' },
          { label: <span className="sr-only">Aksi</span>, className: 'text-right' },
        ]}
        gridCols={gridCols}
        skeletonColumns={skeletonColumns}
        loading={loading}
        busy={loading || apiKeys.isFetching}
        empty={emptyContent}
        error={
          apiKeys.isError ? (
            <ListErrorState onRetry={() => void apiKeys.refetch()} />
          ) : undefined
        }
        footer={
          <Pagination
            meta={meta}
            page={list.page}
            loading={loading || apiKeys.isFetching}
            onChange={list.setPage}
            className="shrink-0"
          />
        }
        mobile={{
          items: mobile.items,
          hasMore: mobile.hasMore,
          loadingMore: apiKeys.isFetching,
          onLoadMore: () => list.setPage((page) => page + 1),
        }}
        ariaLabel="Daftar kunci API"
        renderRow={(key) => (
          <>
            <span className="truncate font-medium text-neutral-900" role="cell">
              {key.name}
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {formatDateTime(key.created_at)}
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {key.expires_at ? formatDateTime(key.expires_at) : 'Tanpa batas'}
            </span>
            <span role="cell">
              <StatusBadge tone={apiKeyStatusTone(key.status)}>
                {apiKeyStatusLabels[key.status]}
              </StatusBadge>
            </span>
            <span className="flex justify-end" role="cell">
              <ApiKeyActionsMenu apiKey={key} onRevoke={(target) => setRevokeTarget(target)} />
            </span>
          </>
        )}
        renderCard={(key) => (
          <>
            <div className="flex items-start justify-between gap-3">
              <p className="min-w-0 truncate font-semibold text-neutral-900">{key.name}</p>
              <div className="flex shrink-0 items-center gap-2">
                <StatusBadge tone={apiKeyStatusTone(key.status)}>
                  {apiKeyStatusLabels[key.status]}
                </StatusBadge>
                <ApiKeyActionsMenu apiKey={key} onRevoke={(target) => setRevokeTarget(target)} />
              </div>
            </div>

            <dl className="grid grid-cols-2 gap-2 text-[0.8125rem] text-neutral-500">
              <div>
                <dt>Dibuat</dt>
                <dd className="text-neutral-700">{formatDateTime(key.created_at)}</dd>
              </div>
              <div>
                <dt>Kedaluwarsa</dt>
                <dd className="text-neutral-700">
                  {key.expires_at ? formatDateTime(key.expires_at) : 'Tanpa batas'}
                </dd>
              </div>
            </dl>
          </>
        )}
      />

      <CreateKeyDialog
        open={createOpen}
        loading={create.isPending}
        fields={createFields}
        onClose={() => {
          if (!create.isPending) {
            setCreateOpen(false)
            setCreateFields(undefined)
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
        onConfirm={runRevoke}
        onClose={() => {
          if (!revoke.isPending) {
            setRevokeTarget(null)
          }
        }}
      />

      <VerifyEmailAlert
        open={verifyOpen}
        email={session?.user.email}
        message="Verifikasi email dulu ya sebelum membuat API key."
        onClose={() => setVerifyOpen(false)}
      />
    </section>
  )
}
