import { Plus, Smartphone } from 'lucide-react'
import { useEffect, useState } from 'react'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import DeleteDeviceDialog from '../components/devices/DeleteDeviceDialog.tsx'
import DeviceActionsMenu from '../components/devices/DeviceActionsMenu.tsx'
import DeviceFormDialog from '../components/devices/DeviceFormDialog.tsx'
import PairingDialog from '../components/devices/PairingDialog.tsx'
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
import {
  useActivateDevice,
  useDeactivateDevice,
  useDevices,
  useDisconnectDevice,
  useLogoutDevice,
  useReconnectDevice,
} from '../hooks/useDevices.ts'
import { useListState, useMobileRows } from '../hooks/useListState.ts'
import { useMetaList } from '../hooks/useMeta.ts'
import { useFormatDateTime, useMe } from '../hooks/useMe.ts'
import {
  deviceStatusLabels,
  deviceStatusOptions,
  deviceStatusTone,
  sendPausedLabel,
} from '../lib/deviceStatus.ts'
import { errorMessage } from '../lib/errors.ts'
import type { Device, DeviceStatus } from '../types/device.ts'

const PER_PAGE = 10

const gridCols =
  'grid grid-cols-[minmax(0,1.2fr)_minmax(0,1.3fr)_minmax(0,0.9fr)_minmax(0,0.85fr)_3rem] gap-3'

const skeletonColumns = [
  'h-4 w-32',
  'h-4 w-36',
  'h-5 w-20 rounded-full',
  'h-4 w-24',
  'ml-auto h-8 w-8',
]

type ConfirmKind = 'disconnect' | 'logout' | 'deactivate'

function PausedBadge({ until }: { until: string }) {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 30000)
    return () => clearInterval(timer)
  }, [])
  const label = sendPausedLabel(until, now)
  if (!label) {
    return null
  }
  return <StatusBadge tone="warning">Terjeda (banyak gagal) · {label}</StatusBadge>
}

function DeviceStatusBadges({ device }: { device: Device }) {
  return (
    <>
      <StatusBadge tone={deviceStatusTone(device.status)}>
        {deviceStatusLabels[device.status]}
      </StatusBadge>
      {device.send_paused_until && <PausedBadge until={device.send_paused_until} />}
    </>
  )
}

export default function Devices() {
  const { data: session } = useMe()
  const formatDateTime = useFormatDateTime()
  const toast = useToast()
  const [formOpen, setFormOpen] = useState(false)
  const [verifyOpen, setVerifyOpen] = useState(false)
  const [pendingDelete, setPendingDelete] = useState<Device | null>(null)
  const [pairingDevice, setPairingDevice] = useState<Device | null>(null)
  const [confirm, setConfirm] = useState<{ kind: ConfirmKind; device: Device } | null>(null)
  const list = useListState({ initialFilters: { status: '' } })

  const disconnect = useDisconnectDevice()
  const logout = useLogoutDevice()
  const deactivate = useDeactivateDevice()
  const activate = useActivateDevice()
  const reconnect = useReconnectDevice()

  const verified = Boolean(session?.user.email_verified_at)
  const metaDeviceStatuses = useMetaList('device_statuses', deviceStatusOptions)
  const statusFilter = list.filters.status as '' | DeviceStatus
  const hasActiveFilter = list.query.length > 0 || statusFilter !== ''

  const devices = useDevices({
    q: list.query || undefined,
    status: statusFilter || undefined,
    page: list.page,
    per_page: PER_PAGE,
  })

  const rows = devices.data?.devices ?? []
  const meta = devices.data?.meta
  const loading = devices.isLoading
  const showEmpty = devices.isSuccess && rows.length === 0
  const mobile = useMobileRows({
    items: rows,
    page: list.page,
    meta,
    itemKey: (device) => device.id,
  })

  useEffect(() => {
    if (devices.isError) {
      toast.push({
        title: 'Gagal memuat',
        message: errorMessage(devices.error),
        tone: 'error',
      })
    }
  }, [devices.isError, devices.error, toast])

  function requireVerified(): boolean {
    if (!verified) {
      setVerifyOpen(true)
      return false
    }
    return true
  }

  function onAdd() {
    if (!requireVerified()) {
      return
    }
    setFormOpen(true)
  }

  function onConnect(device: Device) {
    if (!requireVerified()) {
      return
    }
    setPairingDevice(device)
  }

  function onReconnect(device: Device) {
    if (!requireVerified()) {
      return
    }
    reconnect.mutate(device, {
      onSuccess: (data) => setPairingDevice(data.device),
      onError: (err) =>
        toast.push({ title: 'Gagal menyambung ulang', message: errorMessage(err), tone: 'error' }),
    })
  }

  function onActivate(device: Device) {
    if (!requireVerified()) {
      return
    }
    activate.mutate(device, {
      onSuccess: (data) => setPairingDevice(data.device),
      onError: (err) =>
        toast.push({ title: 'Gagal mengaktifkan', message: errorMessage(err), tone: 'error' }),
    })
  }

  function runConfirm() {
    if (!confirm) {
      return
    }
    const { kind, device } = confirm
    const action =
      kind === 'disconnect' ? disconnect : kind === 'logout' ? logout : deactivate
    const okTitle =
      kind === 'disconnect'
        ? 'Perangkat diputus'
        : kind === 'logout'
          ? 'Logout berhasil'
          : 'Perangkat dinonaktifkan'
    const okMessage =
      kind === 'disconnect'
        ? `Koneksi “${device.name}” diputus sementara.`
        : kind === 'logout'
          ? `Perangkat “${device.name}” sudah keluar dari WhatsApp.`
          : `Perangkat “${device.name}” dinonaktifkan.`
    action.mutate(device, {
      onSuccess: () => {
        setConfirm(null)
        toast.push({ title: okTitle, message: okMessage, tone: 'success' })
      },
      onError: (err) => {
        toast.push({ title: 'Gagal memproses', message: errorMessage(err), tone: 'error' })
      },
    })
  }

  const confirmLoading = disconnect.isPending || logout.isPending || deactivate.isPending
  const menuProps = {
    onConnect,
    onReconnect,
    onDisconnect: (device: Device) => {
      if (!requireVerified()) return
      setConfirm({ kind: 'disconnect', device })
    },
    onLogout: (device: Device) => {
      if (!requireVerified()) return
      setConfirm({ kind: 'logout', device })
    },
    onDeactivate: (device: Device) => {
      if (!requireVerified()) return
      setConfirm({ kind: 'deactivate', device })
    },
    onActivate,
    onDelete: setPendingDelete,
  }

  const emptyContent = showEmpty ? (
    <ListEmptyState
      icon={Smartphone}
      entity="perangkat"
      hasFilter={hasActiveFilter}
      onReset={list.clearFilters}
      description="Tambahkan perangkat dan hubungkan dengan memindai QR WhatsApp."
      action={
        <Button onClick={onAdd}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Tambah Perangkat
        </Button>
      }
    />
  ) : null

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-6">
      <PageHeader
        title="Perangkat"
        search={
          <SearchInput
            label="Cari perangkat"
            value={list.queryInput}
            onChange={(event) => list.setQueryInput(event.target.value)}
            placeholder="Cari nama atau nomor…"
          />
        }
        filters={
          <FilterSelect
            label="Filter status"
            className="w-full sm:w-48"
            value={statusFilter}
            onValueChange={(next) => list.setFilter('status', next)}
            options={[
              { value: '', label: 'Semua status' },
              ...metaDeviceStatuses.map((option) => ({
                value: option,
                label: deviceStatusLabels[option as DeviceStatus] ?? option,
              })),
            ]}
          />
        }
        actions={
          <Button onClick={onAdd} className="h-10 shrink-0 self-center">
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah Perangkat
          </Button>
        }
      />

      <ResponsiveDataList
        items={rows}
        itemKey={(device) => device.id}
        columns={[
          { label: 'Nama' },
          { label: 'Nomor' },
          { label: 'Status' },
          { label: 'Terakhir terhubung' },
          { label: <span className="sr-only">Aksi</span>, className: 'text-right' },
        ]}
        gridCols={gridCols}
        skeletonColumns={skeletonColumns}
        loading={loading}
        busy={loading || devices.isFetching}
        empty={emptyContent}
        error={
          devices.isError ? (
            <ListErrorState onRetry={() => void devices.refetch()} />
          ) : undefined
        }
        footer={
          <Pagination
            meta={meta}
            page={list.page}
            loading={loading || devices.isFetching}
            onChange={list.setPage}
            className="shrink-0"
          />
        }
        mobile={{
          items: mobile.items,
          hasMore: mobile.hasMore,
          loadingMore: devices.isFetching,
          onLoadMore: () => list.setPage((page) => page + 1),
        }}
        ariaLabel="Daftar perangkat"
        renderRow={(device) => (
          <>
            <span className="truncate font-medium text-neutral-900" role="cell">
              {device.name}
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {device.phone_number ?? '—'}
            </span>
            <span role="cell" className="flex flex-col items-start gap-1">
              <DeviceStatusBadges device={device} />
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {formatDateTime(device.last_connected_at)}
            </span>
            <span className="flex justify-end" role="cell">
              <DeviceActionsMenu device={device} {...menuProps} />
            </span>
          </>
        )}
        renderCard={(device) => (
          <>
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <p className="font-semibold text-neutral-900">{device.name}</p>
                <p className="mt-0.5 text-[0.8125rem] text-neutral-500">
                  {device.phone_number ?? '—'}
                </p>
              </div>
              <div className="flex shrink-0 items-start gap-2">
                <div className="flex flex-col items-end gap-1">
                  <DeviceStatusBadges device={device} />
                </div>
                <DeviceActionsMenu device={device} {...menuProps} />
              </div>
            </div>
            <div className="text-[0.8125rem]">
              <p className="text-xs font-medium uppercase tracking-wide text-neutral-400">
                Terakhir terhubung
              </p>
              <p className="text-neutral-700">{formatDateTime(device.last_connected_at)}</p>
            </div>
          </>
        )}
      />

      <DeviceFormDialog
        open={formOpen}
        onClose={() => setFormOpen(false)}
        onFinished={(message) => toast.push({ title: 'Berhasil', message, tone: 'success' })}
      />
      <VerifyEmailAlert
        open={verifyOpen}
        email={session?.user.email}
        onClose={() => setVerifyOpen(false)}
      />
      <DeleteDeviceDialog
        device={pendingDelete}
        onClose={() => setPendingDelete(null)}
        onDeleted={(name) =>
          toast.push({
            title: 'Berhasil',
            message: `Perangkat “${name}” berhasil dihapus.`,
            tone: 'success',
          })
        }
      />
      <ConfirmActionDialog
        open={confirm !== null}
        title={
          confirm?.kind === 'disconnect'
            ? 'Putus koneksi?'
            : confirm?.kind === 'logout'
              ? 'Logout perangkat?'
              : 'Nonaktifkan perangkat?'
        }
        description={
          confirm?.kind === 'disconnect'
            ? `Koneksi “${confirm.device.name}” akan diputus sementara. Session tetap disimpan.`
            : confirm?.kind === 'logout'
              ? `Perangkat “${confirm.device.name}” akan keluar dari WhatsApp dan session dihapus.`
              : `Perangkat “${confirm?.device.name ?? ''}” akan dinonaktifkan. Session tetap disimpan.`
        }
        confirmLabel={
          confirm?.kind === 'disconnect'
            ? 'Putus'
            : confirm?.kind === 'logout'
              ? 'Logout'
              : 'Nonaktifkan'
        }
        destructive={confirm?.kind === 'logout'}
        loading={confirmLoading}
        onConfirm={runConfirm}
        onClose={() => {
          setConfirm(null)
        }}
      />
      <PairingDialog
        device={pairingDevice}
        onClose={() => setPairingDevice(null)}
        onConnected={() =>
          toast.push({
            title: 'Berhasil',
            message: 'Perangkat berhasil terhubung.',
            tone: 'success',
          })
        }
      />
    </section>
  )
}
