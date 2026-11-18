import { Plus, Smartphone } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import DeleteDeviceDialog from '../components/devices/DeleteDeviceDialog.tsx'
import DeviceActionsMenu from '../components/devices/DeviceActionsMenu.tsx'
import DeviceFormDialog from '../components/devices/DeviceFormDialog.tsx'
import PairingDialog from '../components/devices/PairingDialog.tsx'
import VerifyEmailAlert from '../components/devices/VerifyEmailAlert.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import DataList, {
  DataListCard,
  DataListHeader,
  DataListRow,
} from '../components/ui/DataList.tsx'
import { ListCardsSkeleton, ListRowsSkeleton } from '../components/ui/DataListSkeleton.tsx'
import EmptyState from '../components/ui/EmptyState.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import SearchFilterBar from '../components/ui/SearchFilterBar.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import {
  useActivateDevice,
  useDeactivateDevice,
  useDevices,
  useDisconnectDevice,
  useLogoutDevice,
} from '../hooks/useDevices.ts'
import { useFormatDateTime, useMe } from '../hooks/useMe.ts'
import { errorMessage } from '../lib/errors.ts'
import type { Device, DeviceStatus } from '../types/device.ts'

const statusLabel: Record<DeviceStatus, string> = {
  pending: 'Menunggu',
  connecting: 'Menghubungkan',
  qr_pending: 'Menunggu QR',
  connected: 'Terhubung',
  disconnected: 'Terputus',
  logged_out: 'Keluar',
  error: 'Error',
  suspended: 'Ditangguhkan',
}

const statusOptions: DeviceStatus[] = [
  'connected',
  'disconnected',
  'pending',
  'qr_pending',
  'connecting',
  'logged_out',
  'suspended',
  'error',
]

const PER_PAGE = 10

const gridCols =
  'grid grid-cols-[minmax(0,1.2fr)_minmax(0,1.3fr)_minmax(0,0.9fr)_minmax(0,0.85fr)] gap-3'

const skeletonColumns = [
  'h-4 w-32',
  'h-4 w-36',
  'h-5 w-20 rounded-full',
  'h-4 w-24',
]

type ConfirmKind = 'disconnect' | 'logout' | 'deactivate'

type Feedback = {
  title: string
  message: string
  tone: 'success' | 'error' | 'info'
}

function statusTone(status: DeviceStatus): 'neutral' | 'success' | 'warning' | 'error' | 'info' {
  switch (status) {
    case 'connected':
      return 'success'
    case 'error':
    case 'suspended':
      return 'error'
    case 'connecting':
    case 'qr_pending':
      return 'info'
    case 'disconnected':
    case 'logged_out':
      return 'warning'
    default:
      return 'neutral'
  }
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
  const [confirmError, setConfirmError] = useState<string | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)
  const [queryInput, setQueryInput] = useState('')
  const [query, setQuery] = useState('')
  const [statusFilter, setStatusFilter] = useState<'' | DeviceStatus>('')
  const [page, setPage] = useState(1)
  const [mobileRows, setMobileRows] = useState<Device[]>([])
  const sentinelRef = useRef<HTMLDivElement>(null)

  const disconnect = useDisconnectDevice()
  const logout = useLogoutDevice()
  const deactivate = useDeactivateDevice()
  const activate = useActivateDevice()

  const verified = Boolean(session?.user.email_verified_at)
  const hasActiveFilter = query.length > 0 || statusFilter !== ''

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQuery(queryInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [queryInput])

  const devices = useDevices({
    q: query || undefined,
    status: statusFilter || undefined,
    page,
    per_page: PER_PAGE,
  })

  const rows = devices.data?.devices ?? []
  const meta = devices.data?.meta
  const loading = devices.isLoading
  const showEmpty = devices.isSuccess && rows.length === 0
  const hasMore = Boolean(meta && meta.page < meta.total_pages)

  // Akumulasi data untuk infinite scroll khusus mobile.
  useEffect(() => {
    if (!devices.data) return
    const dataPage = devices.data.meta?.page ?? 1
    if (dataPage !== page) return
    const pageDevices = devices.data.devices
    if (page === 1) {
      setMobileRows(pageDevices)
      return
    }
    setMobileRows((prev) => {
      const seen = new Set(prev.map((d) => d.id))
      const next = [...prev]
      for (const device of pageDevices) {
        if (!seen.has(device.id)) next.push(device)
      }
      return next
    })
  }, [devices.data, page])

  // Sentinels infinite scroll mobile.
  useEffect(() => {
    if (!hasMore) return
    const el = sentinelRef.current
    if (!el) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting && !devices.isFetching) {
          setPage((current) => current + 1)
        }
      },
      { rootMargin: '150px', threshold: 0 },
    )
    observer.observe(el)
    return () => observer.disconnect()
  }, [hasMore, devices.isFetching])

  useEffect(() => {
    if (devices.isError) {
      setFeedback({
        title: 'Gagal memuat',
        message: errorMessage(devices.error),
        tone: 'error',
      })
    }
  }, [devices.isError, devices.error])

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

  function onActivate(device: Device) {
    if (!requireVerified()) {
      return
    }
    activate.mutate(device, {
      onSuccess: (data) => setPairingDevice(data.device),
      onError: (err) =>
        setFeedback({ title: 'Gagal mengaktifkan', message: errorMessage(err), tone: 'error' }),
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
        ? 'Device diputus'
        : kind === 'logout'
          ? 'Logout berhasil'
          : 'Device dinonaktifkan'
    const okMessage =
      kind === 'disconnect'
        ? `Koneksi “${device.name}” diputus sementara.`
        : kind === 'logout'
          ? `Device “${device.name}” sudah keluar dari WhatsApp.`
          : `Device “${device.name}” dinonaktifkan.`
    setConfirmError(null)
    action.mutate(device, {
      onSuccess: () => {
        setConfirm(null)
        setConfirmError(null)
        toast.push({ title: okTitle, message: okMessage, tone: 'success' })
      },
      onError: (err) => {
        setConfirmError(errorMessage(err))
      },
    })
  }

  function clearFilters() {
    setQueryInput('')
    setQuery('')
    setStatusFilter('')
    setPage(1)
    setMobileRows([])
  }

  const confirmLoading = disconnect.isPending || logout.isPending || deactivate.isPending
  const menuProps = {
    onConnect,
    onDisconnect: (device: Device) => {
      if (!requireVerified()) return
      setConfirmError(null)
      setConfirm({ kind: 'disconnect', device })
    },
    onLogout: (device: Device) => {
      if (!requireVerified()) return
      setConfirmError(null)
      setConfirm({ kind: 'logout', device })
    },
    onDeactivate: (device: Device) => {
      if (!requireVerified()) return
      setConfirmError(null)
      setConfirm({ kind: 'deactivate', device })
    },
    onActivate,
    onDelete: setPendingDelete,
  }

  const emptyContent = hasActiveFilter ? (
    <EmptyState
      icon={Smartphone}
      title="Tidak ada device yang cocok"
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
      icon={Smartphone}
      title="Belum ada device"
      description="Tambahkan device dan hubungkan dengan memindai QR WhatsApp."
      action={
        <Button onClick={onAdd}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Tambah Device
        </Button>
      }
      className="h-full"
    />
  )

  const pagination = (
    <Pagination
      meta={meta}
      page={page}
      loading={loading || devices.isFetching}
      onChange={setPage}
      label="device"
      className="shrink-0"
    />
  )

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-4">
      <PageHeader
        title="Devices"
        toolbar={
          <SearchFilterBar
            search={
              <SearchInput
                label="Cari device"
                value={queryInput}
                onChange={(event) => setQueryInput(event.target.value)}
                placeholder="Cari nama atau nomor…"
              />
            }
            filters={
              <FilterSelect
                label="Filter status"
                className="w-full sm:w-48"
                value={statusFilter}
                onValueChange={(next) => {
                  setStatusFilter(next as '' | DeviceStatus)
                  setPage(1)
                  setMobileRows([])
                }}
                options={[
                  { value: '', label: 'Semua status' },
                  ...statusOptions.map((option) => ({
                    value: option,
                    label: statusLabel[option],
                  })),
                ]}
              />
            }
          />
        }
        actions={
          <Button onClick={onAdd} className="h-10 shrink-0 self-center">
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah Device
          </Button>
        }
      />

      <DataList
        className="hidden md:flex"
        header={
          <DataListHeader
            gridCols={gridCols}
            columns={[
              { label: 'Nama' },
              { label: 'Nomor' },
              { label: 'Status' },
              { label: 'Terakhir terhubung' },
            ]}
          />
        }
        footer={pagination}
        busy={loading || devices.isFetching}
        role="rowgroup"
        ariaLabel="Daftar device"
      >
        {loading && <ListRowsSkeleton gridCols={gridCols} columns={skeletonColumns} />}
        {showEmpty && emptyContent}
        {!loading &&
          !showEmpty &&
          rows.map((device) => (
            <DataListRow key={device.id} gridCols={gridCols}>
              <span className="truncate font-medium text-neutral-900" role="cell">
                {device.name}
              </span>
              <span className="truncate text-neutral-600" role="cell">
                {device.phone_number ?? '—'}
              </span>
              <span role="cell">
                <Badge tone={statusTone(device.status)}>{statusLabel[device.status]}</Badge>
              </span>
              <span
                className="flex items-center justify-between gap-2 truncate text-neutral-600"
                role="cell"
              >
                <span className="truncate">{formatDateTime(device.last_connected_at)}</span>
                <DeviceActionsMenu device={device} {...menuProps} />
              </span>
            </DataListRow>
          ))}
      </DataList>

      <div className="flex min-h-0 flex-1 flex-col space-y-3 overflow-y-auto md:hidden">
        {loading && mobileRows.length === 0 && <ListCardsSkeleton />}
        {showEmpty && emptyContent}
        {!loading &&
          mobileRows.map((device) => (
            <DataListCard key={device.id}>
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <p className="font-semibold text-neutral-900">{device.name}</p>
                  <p className="mt-0.5 text-[13px] text-neutral-500">
                    {device.phone_number ?? '—'}
                  </p>
                </div>
                <div className="flex shrink-0 items-center gap-2">
                  <Badge tone={statusTone(device.status)}>{statusLabel[device.status]}</Badge>
                  <DeviceActionsMenu device={device} {...menuProps} />
                </div>
              </div>
              <div className="text-[13px]">
                <p className="text-[11px] font-medium uppercase tracking-wide text-neutral-400">
                  Terakhir terhubung
                </p>
                <p className="text-neutral-700">{formatDateTime(device.last_connected_at)}</p>
              </div>
            </DataListCard>
          ))}
        {hasMore && (
          <div
            ref={sentinelRef}
            className="flex items-center justify-center py-2 text-[12px] text-neutral-400"
          >
            {devices.isFetching ? 'Memuat…' : ''}
          </div>
        )}
      </div>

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
            message: `Device “${name}” berhasil dihapus.`,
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
              ? 'Logout device?'
              : 'Nonaktifkan device?'
        }
        description={
          confirm?.kind === 'disconnect'
            ? `Koneksi “${confirm.device.name}” akan diputus sementara. Session tetap disimpan.`
            : confirm?.kind === 'logout'
              ? `Device “${confirm.device.name}” akan keluar dari WhatsApp dan session dihapus.`
              : `Device “${confirm?.device.name ?? ''}” akan dinonaktifkan. Session tetap disimpan.`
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
        error={confirmError}
        onConfirm={runConfirm}
        onClose={() => {
          setConfirm(null)
          setConfirmError(null)
        }}
      />
      <PairingDialog
        device={pairingDevice}
        onClose={() => setPairingDevice(null)}
        onConnected={() =>
          toast.push({
            title: 'Berhasil',
            message: 'Device berhasil terhubung.',
            tone: 'success',
          })
        }
      />
      <FeedbackDialog
        open={feedback !== null && feedback.tone === 'error'}
        title={feedback?.title ?? ''}
        message={feedback?.message ?? ''}
        tone="error"
        onClose={() => setFeedback(null)}
      />
    </section>
  )
}
