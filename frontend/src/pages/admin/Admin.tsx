import { Inbox, ScrollText, Smartphone, Webhook } from 'lucide-react'
import { useEffect, useState } from 'react'
import TenantDetailDialog from '../../components/admin/TenantDetailDialog.tsx'
import TenantStatusDialog from '../../components/admin/TenantStatusDialog.tsx'
import SettingsForm, { settingsFields } from '../../components/admin/SettingsForm.tsx'
import Button from '../../components/ui/Button.tsx'
import Card from '../../components/ui/Card.tsx'
import Dialog from '../../components/ui/Dialog.tsx'
import FilterSelect from '../../components/ui/FilterSelect.tsx'
import ListEmptyState from '../../components/ui/ListEmptyState.tsx'
import ListErrorState from '../../components/ui/ListErrorState.tsx'
import PageHeader from '../../components/ui/PageHeader.tsx'
import Pagination from '../../components/ui/Pagination.tsx'
import ResponsiveDataList from '../../components/ui/ResponsiveDataList.tsx'
import RowActionsMenu from '../../components/ui/RowActionsMenu.tsx'
import SearchFilterBar from '../../components/ui/SearchFilterBar.tsx'
import SearchInput from '../../components/ui/SearchInput.tsx'
import SectionHeader from '../../components/ui/SectionHeader.tsx'
import StatusBadge from '../../components/ui/StatusBadge.tsx'
import { useToast } from '../../components/ui/Toast.tsx'
import {
  useAdminAuditLogs,
  useAdminDevices,
  useAdminSettings,
  useAdminTenants,
  useAdminWebhookFailures,
  useUpdateSettings,
} from '../../hooks/useAdmin.ts'
import { useListState, useMobileRows } from '../../hooks/useListState.ts'
import { useFormatDateTime, useMe } from '../../hooks/useMe.ts'
import { deviceStatusLabels } from '../../lib/deviceStatus.ts'
import { errorMessage } from '../../lib/errors.ts'
import type { StatusTone } from '../../lib/status.ts'
import type {
  AdminAuditLog,
  AdminDevice,
  AdminTenant,
  WebhookFailure,
} from '../../types/admin.ts'
import type { DeviceStatus } from '../../types/device.ts'

const PER_PAGE = 10

type Tab = 'tenant' | 'device' | 'webhook' | 'audit' | 'settings'

const tabs: { key: Tab; label: string }[] = [
  { key: 'tenant', label: 'Tenant' },
  { key: 'device', label: 'Perangkat' },
  { key: 'webhook', label: 'Webhook' },
  { key: 'audit', label: 'Audit' },
  { key: 'settings', label: 'Pengaturan' },
]

function tenantTone(status: AdminTenant['status']): StatusTone {
  return status === 'active' ? 'success' : 'error'
}

function deviceTone(status: string): StatusTone {
  switch (status) {
    case 'connected':
      return 'success'
    case 'error':
    case 'suspended':
    case 'logged_out':
      return 'error'
    case 'pending':
    case 'connecting':
    case 'qr_pending':
      return 'warning'
    default:
      return 'neutral'
  }
}

function deviceLabel(status: string): string {
  return deviceStatusLabels[status as DeviceStatus] ?? status
}

const numberFmt = new Intl.NumberFormat('id-ID')
function formatCount(value: number | undefined): string {
  return value == null ? '—' : numberFmt.format(value)
}

export default function Admin() {
  const { data: session } = useMe()
  const toast = useToast()
  const formatDateTime = useFormatDateTime()
  const [tab, setTab] = useState<Tab>('tenant')
  const [statusTenant, setStatusTenant] = useState<AdminTenant | null>(null)
  const [detailId, setDetailId] = useState<string | null>(null)
  const [settingsEdit, setSettingsEdit] = useState(false)

  const tenantList = useListState({ initialFilters: { status: '' } })
  const deviceList = useListState({ initialFilters: { status: '' } })
  const auditList = useListState({ initialFilters: { actor_type: '' } })
  const webhookList = useListState({ initialFilters: { status: '' } })

  const tenants = useAdminTenants({
    q: tenantList.query || undefined,
    status: tenantList.filters.status || undefined,
    page: tenantList.page,
    per_page: PER_PAGE,
  })
  const devices = useAdminDevices({
    q: deviceList.query || undefined,
    status: deviceList.filters.status || undefined,
    page: deviceList.page,
    per_page: PER_PAGE,
  })
  const webhookFailures = useAdminWebhookFailures({
    q: webhookList.query || undefined,
    status: webhookList.filters.status || undefined,
    page: webhookList.page,
    per_page: PER_PAGE,
  })
  const auditLogs = useAdminAuditLogs({
    action: auditList.query || undefined,
    actor_type: auditList.filters.actor_type || undefined,
    page: auditList.page,
    per_page: PER_PAGE,
  })
  const settings = useAdminSettings()
  const updateSettings = useUpdateSettings()

  useEffect(() => {
    const failed = [tenants, devices, webhookFailures, auditLogs, settings].find(
      (query) => query.isError,
    )
    if (failed?.error) {
      toast.push({ title: 'Gagal memuat', message: errorMessage(failed.error), tone: 'error' })
    }
  }, [tenants.isError, devices.isError, webhookFailures.isError, auditLogs.isError, settings.isError])

  const tenantRows = tenants.data?.tenants ?? []
  const tenantMobile = useMobileRows({
    items: tenantRows,
    page: tenantList.page,
    meta: tenants.data?.meta,
    itemKey: (t) => t.id,
  })
  const deviceRows = devices.data?.devices ?? []
  const deviceMobile = useMobileRows({
    items: deviceRows,
    page: deviceList.page,
    meta: devices.data?.meta,
    itemKey: (d) => d.id,
  })
  const webhookRows = webhookFailures.data?.webhook_failures ?? []
  const webhookMobile = useMobileRows({
    items: webhookRows,
    page: webhookList.page,
    meta: webhookFailures.data?.meta,
    itemKey: (w) => w.id,
  })
  const auditRows = auditLogs.data?.audit_logs ?? []
  const auditMobile = useMobileRows({
    items: auditRows,
    page: auditList.page,
    meta: auditLogs.data?.meta,
    itemKey: (a) => a.id,
  })

  const searchNode =
    tab === 'tenant' ? (
      <SearchInput
        label="Cari tenant"
        value={tenantList.queryInput}
        onChange={(e) => tenantList.setQueryInput(e.target.value)}
        placeholder="Cari tenant…"
      />
    ) : tab === 'device' ? (
      <SearchInput
        label="Cari device"
        value={deviceList.queryInput}
        onChange={(e) => deviceList.setQueryInput(e.target.value)}
        placeholder="Cari perangkat…"
      />
    ) : tab === 'webhook' ? (
      <SearchInput
        label="Cari webhook"
        value={webhookList.queryInput}
        onChange={(e) => webhookList.setQueryInput(e.target.value)}
        placeholder="Cari event atau tenant…"
      />
    ) : tab === 'audit' ? (
      <SearchInput
        label="Cari aksi audit"
        value={auditList.queryInput}
        onChange={(e) => auditList.setQueryInput(e.target.value)}
        placeholder="Cari aksi…"
      />
    ) : undefined

  const filtersNode =
    tab === 'tenant' ? (
      <FilterSelect
        label="Filter status tenant"
        className="w-full sm:w-48"
        value={tenantList.filters.status}
        onValueChange={(next) => tenantList.setFilter('status', next)}
        options={[
          { value: '', label: 'Semua status' },
          { value: 'active', label: 'Aktif' },
          { value: 'suspended', label: 'Ditangguhkan' },
        ]}
      />
    ) : tab === 'device' ? (
      <FilterSelect
        label="Filter status device"
        className="w-full sm:w-48"
        value={deviceList.filters.status}
        onValueChange={(next) => deviceList.setFilter('status', next)}
        options={[
          { value: '', label: 'Semua status' },
          ...Object.entries(deviceStatusLabels).map(([value, label]) => ({ value, label })),
        ]}
      />
    ) : tab === 'webhook' ? (
      <FilterSelect
        label="Filter status webhook"
        className="w-full sm:w-48"
        value={webhookList.filters.status}
        onValueChange={(next) => webhookList.setFilter('status', next)}
        options={[
          { value: '', label: 'Semua status' },
          { value: 'failed', label: 'Gagal' },
          { value: 'exhausted', label: 'Habis percobaan' },
        ]}
      />
    ) : tab === 'audit' ? (
      <FilterSelect
        label="Filter tipe aktor"
        className="w-full sm:w-48"
        value={auditList.filters.actor_type}
        onValueChange={(next) => auditList.setFilter('actor_type', next)}
        options={[
          { value: '', label: 'Semua aktor' },
          { value: 'admin', label: 'Admin' },
          { value: 'user', label: 'Pengguna' },
          { value: 'api_key', label: 'API key' },
          { value: 'system', label: 'Sistem' },
        ]}
      />
    ) : undefined

  const tenantActions = (tenant: AdminTenant) => {
    const suspend = tenant.status === 'active'
    return (
      <RowActionsMenu
        label={`Aksi untuk ${tenant.name}`}
        items={[
          { label: 'Detail', onSelect: () => setDetailId(tenant.id) },
          {
            label: suspend ? 'Tangguhkan' : 'Aktifkan',
            danger: suspend,
            disabled: suspend && tenant.id === session?.tenant.id,
            onSelect: () => setStatusTenant(tenant),
          },
        ]}
      />
    )
  }

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-6">
      <PageHeader title="Konsol Admin" />

      <div className="flex flex-wrap gap-2" role="tablist" aria-label="Bagian konsol admin">
        {tabs.map((item) => (
          <Button
            key={item.key}
            variant={tab === item.key ? 'secondary' : 'ghost'}
            size="sm"
            role="tab"
            aria-selected={tab === item.key}
            onClick={() => setTab(item.key)}
          >
            {item.label}
          </Button>
        ))}
      </div>

      {(searchNode || filtersNode) && (
        <Card className="shrink-0">
          <SearchFilterBar search={searchNode} filters={filtersNode} />
        </Card>
      )}

      {tab === 'tenant' && (
        <ResponsiveDataList
          items={tenantRows}
          itemKey={(t) => t.id}
          columns={[
            { label: 'Tenant' },
            { label: 'Status' },
            { label: 'Zona waktu' },
            { label: 'Perangkat' },
            { label: 'Dibuat' },
            { label: <span className="sr-only">Aksi</span>, className: 'text-right' },
          ]}
          gridCols="grid grid-cols-[minmax(0,1.4fr)_minmax(0,0.8fr)_minmax(0,1fr)_minmax(0,0.7fr)_minmax(0,0.9fr)_3rem] gap-3"
          skeletonColumns={['h-4 w-36', 'h-5 w-20 rounded-full', 'h-4 w-28', 'h-4 w-10', 'h-4 w-24', 'ml-auto h-8 w-8']}
          loading={tenants.isLoading}
          busy={tenants.isLoading || tenants.isFetching}
          empty={
            tenants.isSuccess && tenantRows.length === 0 ? (
              <ListEmptyState
                icon={Inbox}
                entity="tenant"
                hasFilter={tenantList.query.length > 0 || tenantList.filters.status !== ''}
                onReset={tenantList.clearFilters}
                description="Tidak ada tenant yang cocok."
              />
            ) : null
          }
          error={
            tenants.isError ? <ListErrorState onRetry={() => void tenants.refetch()} /> : undefined
          }
          footer={
            <Pagination
              meta={tenants.data?.meta}
              page={tenantList.page}
              loading={tenants.isLoading || tenants.isFetching}
              onChange={tenantList.setPage}
              className="shrink-0"
            />
          }
          mobile={{
            items: tenantMobile.items,
            hasMore: tenantMobile.hasMore,
            loadingMore: tenants.isFetching,
            onLoadMore: () => tenantList.setPage((p) => p + 1),
          }}
          ariaLabel="Daftar tenant"
          renderRow={(tenant: AdminTenant) => (
            <>
              <span role="cell" className="min-w-0 truncate font-medium text-neutral-900">
                {tenant.name}
              </span>
              <span role="cell">
                <StatusBadge tone={tenantTone(tenant.status)}>
                  {tenant.status === 'active' ? 'Aktif' : 'Ditangguhkan'}
                </StatusBadge>
              </span>
              <span role="cell" className="truncate text-neutral-600">{tenant.timezone}</span>
              <span role="cell" className="tabular text-neutral-600">{formatCount(tenant.device_count)}</span>
              <span role="cell" className="truncate text-neutral-600">{formatDateTime(tenant.created_at)}</span>
              <span role="cell" className="flex justify-end">
                {tenantActions(tenant)}
              </span>
            </>
          )}
          renderCard={(tenant: AdminTenant) => (
            <>
              <div className="flex items-start justify-between gap-3">
                <p className="min-w-0 truncate font-semibold text-neutral-900">{tenant.name}</p>
                <div className="flex shrink-0 items-center gap-2">
                  <StatusBadge tone={tenantTone(tenant.status)}>
                    {tenant.status === 'active' ? 'Aktif' : 'Ditangguhkan'}
                  </StatusBadge>
                  {tenantActions(tenant)}
                </div>
              </div>
              <p className="text-[0.8125rem] text-neutral-500">
                {tenant.timezone} · {formatCount(tenant.device_count)} perangkat · {formatDateTime(tenant.created_at)}
              </p>
            </>
          )}
        />
      )}

      {tab === 'device' && (
        <ResponsiveDataList
          items={deviceRows}
          itemKey={(d) => d.id}
          columns={[{ label: 'Perangkat' }, { label: 'Tenant' }, { label: 'Nomor' }, { label: 'Status' }, { label: 'Terakhir terhubung' }]}
          gridCols="grid grid-cols-[minmax(0,1.2fr)_minmax(0,1.2fr)_minmax(0,1fr)_minmax(0,0.9fr)_minmax(0,1fr)] gap-3"
          skeletonColumns={['h-4 w-32', 'h-4 w-32', 'h-4 w-28', 'h-5 w-20 rounded-full', 'h-4 w-24']}
          loading={devices.isLoading}
          busy={devices.isLoading || devices.isFetching}
          empty={
            devices.isSuccess && deviceRows.length === 0 ? (
              <ListEmptyState
                icon={Smartphone}
                entity="perangkat"
                hasFilter={deviceList.query.length > 0 || deviceList.filters.status !== ''}
                onReset={deviceList.clearFilters}
                description="Tidak ada perangkat yang cocok."
              />
            ) : null
          }
          error={
            devices.isError ? <ListErrorState onRetry={() => void devices.refetch()} /> : undefined
          }
          footer={
            <Pagination
              meta={devices.data?.meta}
              page={deviceList.page}
              loading={devices.isLoading || devices.isFetching}
              onChange={deviceList.setPage}
              className="shrink-0"
            />
          }
          mobile={{
            items: deviceMobile.items,
            hasMore: deviceMobile.hasMore,
            loadingMore: devices.isFetching,
            onLoadMore: () => deviceList.setPage((p) => p + 1),
          }}
          ariaLabel="Daftar perangkat semua tenant"
          renderRow={(device: AdminDevice) => (
            <>
              <span role="cell" className="truncate font-medium text-neutral-900">{device.name}</span>
              <span role="cell" className="truncate text-neutral-600">{device.tenant_name}</span>
              <span role="cell" className="truncate text-neutral-600">{device.phone_number ?? '—'}</span>
              <span role="cell">
                <StatusBadge tone={deviceTone(device.status)}>{deviceLabel(device.status)}</StatusBadge>
              </span>
              <span role="cell" className="truncate text-neutral-600">{formatDateTime(device.last_connected_at)}</span>
            </>
          )}
          renderCard={(device: AdminDevice) => (
            <>
              <div className="flex items-start justify-between gap-3">
                <p className="font-semibold text-neutral-900">{device.name}</p>
                <StatusBadge tone={deviceTone(device.status)}>{deviceLabel(device.status)}</StatusBadge>
              </div>
              <p className="text-[0.8125rem] text-neutral-500">
                {device.tenant_name} · {device.phone_number ?? '—'}
              </p>
            </>
          )}
        />
      )}

      {tab === 'webhook' && (
        <ResponsiveDataList
          items={webhookRows}
          itemKey={(w) => w.id}
          columns={[{ label: 'Event' }, { label: 'Tenant' }, { label: 'Status' }, { label: 'Percobaan' }, { label: 'HTTP' }, { label: 'Waktu' }]}
          gridCols="grid grid-cols-[minmax(0,1.2fr)_minmax(0,0.8fr)_minmax(0,0.8fr)_minmax(0,0.7fr)_minmax(0,0.6fr)_minmax(0,1fr)] gap-3"
          skeletonColumns={['h-4 w-32', 'h-4 w-20', 'h-5 w-20 rounded-full', 'h-4 w-8', 'h-4 w-10', 'h-4 w-24']}
          loading={webhookFailures.isLoading}
          busy={webhookFailures.isLoading || webhookFailures.isFetching}
          empty={
            webhookFailures.isSuccess && webhookRows.length === 0 ? (
              <ListEmptyState
                icon={Webhook}
                entity="kegagalan webhook"
                hasFilter={webhookList.query.length > 0 || webhookList.filters.status !== ''}
                onReset={webhookList.clearFilters}
                description="Tidak ada webhook gagal yang cocok."
              />
            ) : null
          }
          error={
            webhookFailures.isError ? (
              <ListErrorState onRetry={() => void webhookFailures.refetch()} />
            ) : undefined
          }
          footer={
            <Pagination
              meta={webhookFailures.data?.meta}
              page={webhookList.page}
              loading={webhookFailures.isLoading || webhookFailures.isFetching}
              onChange={webhookList.setPage}
              className="shrink-0"
            />
          }
          mobile={{
            items: webhookMobile.items,
            hasMore: webhookMobile.hasMore,
            loadingMore: webhookFailures.isFetching,
            onLoadMore: () => webhookList.setPage((p) => p + 1),
          }}
          ariaLabel="Kegagalan webhook"
          renderRow={(failure: WebhookFailure) => (
            <>
              <span role="cell" className="truncate font-medium text-neutral-900">{failure.event_type || '—'}</span>
              <span role="cell" className="truncate text-neutral-600" title={failure.tenant_id}>{failure.tenant_name || `${failure.tenant_id.slice(0, 8)}…`}</span>
              <span role="cell">
                <StatusBadge tone="error">{failure.status === 'exhausted' ? 'Habis percobaan' : 'Gagal'}</StatusBadge>
              </span>
              <span role="cell" className="tabular text-neutral-600">{failure.attempt}</span>
              <span role="cell" className="tabular text-neutral-600">{failure.http_status ?? '—'}</span>
              <span role="cell" className="truncate text-neutral-600">{formatDateTime(failure.created_at)}</span>
            </>
          )}
          renderCard={(failure: WebhookFailure) => (
            <>
              <div className="flex items-start justify-between gap-3">
                <p className="font-semibold text-neutral-900">{failure.event_type || '—'}</p>
                <StatusBadge tone="error">{failure.status === 'exhausted' ? 'Habis percobaan' : 'Gagal'}</StatusBadge>
              </div>
              <p className="text-[0.8125rem] text-neutral-500">
                Percobaan {failure.attempt} · HTTP {failure.http_status ?? '—'} · {formatDateTime(failure.created_at)}
              </p>
            </>
          )}
        />
      )}

      {tab === 'audit' && (
        <ResponsiveDataList
          items={auditRows}
          itemKey={(a) => a.id}
          columns={[{ label: 'Waktu' }, { label: 'Aksi' }, { label: 'Aktor' }, { label: 'Resource' }, { label: 'Alasan' }]}
          gridCols="grid grid-cols-[minmax(0,1fr)_minmax(0,1.3fr)_minmax(0,0.8fr)_minmax(0,1fr)_minmax(0,1.4fr)] gap-3"
          skeletonColumns={['h-4 w-28', 'h-4 w-40', 'h-4 w-16', 'h-4 w-28', 'h-4 w-40']}
          loading={auditLogs.isLoading}
          busy={auditLogs.isLoading || auditLogs.isFetching}
          empty={
            auditLogs.isSuccess && auditRows.length === 0 ? (
              <ListEmptyState
                icon={ScrollText}
                entity="audit log"
                hasFilter={auditList.query.length > 0 || auditList.filters.actor_type !== ''}
                onReset={auditList.clearFilters}
                description="Tidak ada catatan yang cocok."
              />
            ) : null
          }
          error={
            auditLogs.isError ? <ListErrorState onRetry={() => void auditLogs.refetch()} /> : undefined
          }
          footer={
            <Pagination
              meta={auditLogs.data?.meta}
              page={auditList.page}
              loading={auditLogs.isLoading || auditLogs.isFetching}
              onChange={auditList.setPage}
              className="shrink-0"
            />
          }
          mobile={{
            items: auditMobile.items,
            hasMore: auditMobile.hasMore,
            loadingMore: auditLogs.isFetching,
            onLoadMore: () => auditList.setPage((p) => p + 1),
          }}
          ariaLabel="Audit log lintas tenant"
          renderRow={(audit: AdminAuditLog) => (
            <>
              <span role="cell" className="truncate text-neutral-600">{formatDateTime(audit.created_at)}</span>
              <span role="cell" className="truncate font-medium text-neutral-900">{audit.action}</span>
              <span role="cell" className="truncate text-neutral-600">{audit.actor_type}</span>
              <span role="cell" className="truncate text-neutral-600">{audit.resource_type || '—'}</span>
              <span role="cell" className="truncate text-neutral-600" title={audit.reason || undefined}>{audit.reason || '—'}</span>
            </>
          )}
          renderCard={(audit: AdminAuditLog) => (
            <>
              <p className="font-semibold text-neutral-900">{audit.action}</p>
              <p className="text-[0.8125rem] text-neutral-500">
                {audit.actor_type} · {formatDateTime(audit.created_at)}
                {audit.reason ? ` · ${audit.reason}` : ''}
              </p>
            </>
          )}
        />
      )}

      {tab === 'settings' && (
        <div>
          {settings.isError ? (
            <Card>
              <ListErrorState onRetry={() => void settings.refetch()} />
            </Card>
          ) : settings.data ? (
            <Card>
              <SectionHeader title="Pengaturan" className="mb-4" />
              <div className="divide-y divide-neutral-100">
                {settingsFields.map((field, index) => (
                  <div
                    key={field.key}
                    className={index === settingsFields.length - 1 ? 'border-b border-neutral-300 py-3.5' : 'py-3.5'}
                  >
                    <p className="text-sm text-neutral-500">{field.label}</p>
                    <p className="mt-0.5 text-[0.9375rem] font-medium tabular text-neutral-900">
                      {field.key === 'price_per_message_idr'
                        ? `Rp${formatCount(settings.data[field.key])}`
                        : formatCount(settings.data[field.key])}
                    </p>
                  </div>
                ))}
              </div>
              <div className="mt-4 flex justify-end">
                <Button onClick={() => setSettingsEdit(true)}>Edit</Button>
              </div>
            </Card>
          ) : (
            <Card className="py-6 text-center text-sm text-neutral-500">Memuat…</Card>
          )}
        </div>
      )}

      <TenantDetailDialog tenantId={detailId} onClose={() => setDetailId(null)} />
      <TenantStatusDialog
        key={statusTenant?.id ?? 'tertutup'}
        tenant={statusTenant}
        onClose={() => setStatusTenant(null)}
      />
      {settingsEdit && settings.data && (
        <Dialog open title="Edit pengaturan" onClose={() => setSettingsEdit(false)}>
          <SettingsForm
            key={JSON.stringify(settings.data)}
            bare
            initial={settings.data}
            title="Pengaturan"
            saving={updateSettings.isPending}
            onSave={async (values, reason) => {
              await updateSettings.mutateAsync({ values, reason })
              setSettingsEdit(false)
            }}
          />
        </Dialog>
      )}
    </section>
  )
}
