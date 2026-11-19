import { ChevronDown, ScrollText } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import Badge from '../ui/Badge.tsx'
import Button from '../ui/Button.tsx'
import Card from '../ui/Card.tsx'
import DataTable from '../ui/DataTable.tsx'
import Dialog from '../ui/Dialog.tsx'
import EmptyState from '../ui/EmptyState.tsx'
import Input from '../ui/Input.tsx'
import ListErrorState from '../ui/ListErrorState.tsx'
import ListToolbar from '../ui/ListToolbar.tsx'
import RowActionsMenu from '../ui/RowActionsMenu.tsx'
import SectionHeader from '../ui/SectionHeader.tsx'
import Select from '../ui/Select.tsx'
import { useToast } from '../ui/Toast.tsx'
import { useAuditLogs } from '../../hooks/useAuditLogs.ts'
import { useFormatDateTime } from '../../hooks/useMe.ts'
import { errorMessage } from '../../lib/errors.ts'
import {
  auditActionLabel,
  auditActionOptions,
  auditActorLabels,
  auditResourceLabel,
  auditResourceOptions,
} from '../../lib/audit.ts'
import type { AuditActorType, AuditFilters, AuditLog } from '../../types/audit.ts'

const actorOptions = [
  { value: '', label: 'Semua aktor' },
  { value: 'user', label: 'User' },
  { value: 'api_key', label: 'API key' },
  { value: 'system', label: 'Sistem' },
  { value: 'admin', label: 'Admin' },
]

function toISO(value: string): string | undefined {
  if (!value) {
    return undefined
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return undefined
  }
  return date.toISOString()
}

function shortID(value?: string): string {
  if (!value) {
    return '—'
  }
  return value.length > 12 ? `${value.slice(0, 8)}…` : value
}

function actorTone(actor: AuditActorType): 'info' | 'warning' | 'neutral' {
  if (actor === 'api_key') {
    return 'warning'
  }
  if (actor === 'system' || actor === 'admin') {
    return 'neutral'
  }
  return 'info'
}

export default function AuditCard() {
  const formatDateTime = useFormatDateTime()
  const toast = useToast()
  const [action, setAction] = useState('')
  const [resourceType, setResourceType] = useState('')
  const [actorType, setActorType] = useState<'' | AuditActorType>('')
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [selected, setSelected] = useState<AuditLog | null>(null)

  const filters = useMemo<AuditFilters>(
    () => ({
      action: action || undefined,
      resource_type: resourceType || undefined,
      actor_type: actorType || undefined,
      from: toISO(from),
      to: toISO(to),
    }),
    [action, resourceType, actorType, from, to],
  )

  const query = useAuditLogs(filters)
  const rows = query.data?.pages.flatMap((page) => page.logs) ?? []
  const loaded = rows.length
  const hasFilter = Boolean(action || resourceType || actorType || from || to)

  useEffect(() => {
    if (query.isError) {
      setSelected(null)
      toast.push({
        title: 'Gagal memuat audit log',
        message: errorMessage(query.error),
        tone: 'error',
      })
    }
  }, [query.isError, query.error, toast])

  function reset() {
    setAction('')
    setResourceType('')
    setActorType('')
    setFrom('')
    setTo('')
  }

  return (
    <Card className="space-y-4">
      <SectionHeader
        title="Audit log"
        description="Jejak aksi penting di workspace, terbaru lebih dulu. Klik baris untuk melihat detail."
        className="mb-0"
      />

      <ListToolbar variant="grid">
        <Select
          label="Aksi"
          value={action}
          onValueChange={setAction}
          options={[{ value: '', label: 'Semua aksi' }, ...auditActionOptions]}
        />
        <Select
          label="Resource"
          value={resourceType}
          onValueChange={setResourceType}
          options={[{ value: '', label: 'Semua resource' }, ...auditResourceOptions]}
        />
        <Select
          label="Aktor"
          value={actorType}
          onValueChange={(value) => setActorType(value as '' | AuditActorType)}
          options={actorOptions}
        />
        <div className="grid grid-cols-2 gap-2 sm:col-span-2">
          <Input
            label="Dari"
            type="datetime-local"
            value={from}
            onChange={(event) => setFrom(event.target.value)}
          />
          <Input
            label="Sampai"
            type="datetime-local"
            value={to}
            onChange={(event) => setTo(event.target.value)}
          />
        </div>
        {hasFilter && (
          <div className="flex items-end justify-end sm:col-span-2">
            <Button size="sm" variant="outline" onClick={reset}>
              Reset filter
            </Button>
          </div>
        )}
      </ListToolbar>

      {query.isError ? (
        <ListErrorState
          message={errorMessage(query.error)}
          onRetry={() => void query.refetch()}
          className="rounded-lg border border-neutral-200 p-8"
        />
      ) : (
        <div className="overflow-hidden rounded-lg border border-neutral-200">
          <DataTable
            rows={rows}
            rowKey={(row) => row.id}
            onRowClick={(row) => setSelected(row)}
            loading={query.isLoading}
            empty={
              <EmptyState
                icon={ScrollText}
                title={hasFilter ? 'Tidak ada log yang cocok' : 'Belum ada audit log'}
                description={
                  hasFilter
                    ? 'Ubah filter atau rentang tanggal, lalu coba lagi.'
                    : 'Aktivitas penting akan muncul di sini setelah ada aksi tulis.'
                }
              />
            }
            columns={[
              {
                key: 'time',
                header: 'Waktu',
                cell: (row) => (
                  <span className="whitespace-nowrap text-[13px] text-neutral-600">
                    {formatDateTime(row.created_at)}
                  </span>
                ),
              },
              {
                key: 'action',
                header: 'Aksi',
                cell: (row) => (
                  <div className="min-w-0 space-y-0.5">
                    <p className="font-medium text-neutral-900">{auditActionLabel(row.action)}</p>
                    <p className="font-mono text-[11px] text-neutral-500">{row.action}</p>
                  </div>
                ),
              },
              {
                key: 'actor',
                header: 'Aktor',
                cell: (row) => (
                  <div className="space-y-1">
                    <Badge tone={actorTone(row.actor_type)}>
                      {auditActorLabels[row.actor_type] ?? row.actor_type}
                    </Badge>
                    {row.actor_id && (
                      <p className="font-mono text-[11px] text-neutral-500" title={row.actor_id}>
                        {shortID(row.actor_id)}
                      </p>
                    )}
                  </div>
                ),
              },
              {
                key: 'resource',
                header: 'Resource',
                cell: (row) => (
                  <div className="space-y-0.5">
                    <p className="text-[13px] text-neutral-700">
                      {auditResourceLabel(row.resource_type)}
                    </p>
                    {row.resource_id && (
                      <p className="font-mono text-[11px] text-neutral-500" title={row.resource_id}>
                        {shortID(row.resource_id)}
                      </p>
                    )}
                  </div>
                ),
              },
              {
                key: 'ip',
                header: 'IP',
                cell: (row) => (
                  <span className="font-mono text-[11px] text-neutral-500">{row.ip || '—'}</span>
                ),
              },
              {
                key: 'actions',
                header: <span className="sr-only">Aksi</span>,
                headerClassName: 'text-right',
                className: 'text-right',
                cell: (row) => (
                  <RowActionsMenu
                    label={`Aksi untuk audit ${auditActionLabel(row.action)}`}
                    items={[{ label: 'Lihat detail', onSelect: () => setSelected(row) }]}
                  />
                ),
              },
            ]}
          />
        </div>
      )}

      {!query.isError && (
        <div className="flex items-center justify-between gap-3">
          <p className="text-[12px] text-neutral-500">
            {loaded > 0 ? `${loaded} log dimuat` : 'Tidak ada log'}
          </p>
          {query.hasNextPage && (
            <Button
              size="sm"
              variant="outline"
              loading={query.isFetchingNextPage}
              onClick={() => query.fetchNextPage()}
            >
              <ChevronDown className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
              Muat lebih banyak
            </Button>
          )}
        </div>
      )}

      <Dialog
        open={selected !== null}
        title="Detail audit log"
        description={selected ? auditActionLabel(selected.action) : undefined}
        onClose={() => setSelected(null)}
        className="max-w-lg"
      >
        {selected && (
          <dl className="grid gap-3 text-sm">
            <Detail label="Waktu" value={formatDateTime(selected.created_at)} />
            <Detail label="Aksi" value={`${auditActionLabel(selected.action)} (${selected.action})`} />
            <Detail
              label="Aktor"
              value={`${auditActorLabels[selected.actor_type] ?? selected.actor_type}${
                selected.actor_id ? ` · ${selected.actor_id}` : ''
              }`}
            />
            <Detail
              label="Resource"
              value={`${auditResourceLabel(selected.resource_type)}${
                selected.resource_id ? ` · ${selected.resource_id}` : ''
              }`}
            />
            <Detail label="IP" value={selected.ip || '—'} />
            <Detail label="Request ID" value={selected.request_id || '—'} />
            {selected.reason && <Detail label="Keterangan" value={selected.reason} />}
          </dl>
        )}
      </Dialog>
    </Card>
  )
}

function Detail({ label, value }: { label: string; value: string }) {
  return (
    <div className="grid grid-cols-[6rem_minmax(0,1fr)] gap-2">
      <dt className="text-neutral-500">{label}</dt>
      <dd className="break-words font-medium text-neutral-800">{value}</dd>
    </div>
  )
}
