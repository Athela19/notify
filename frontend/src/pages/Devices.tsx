import { Check, ChevronDown, ChevronLeft, ChevronRight, Copy, Plus, Search, Smartphone } from 'lucide-react'
import { useEffect, useState } from 'react'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import DeleteDeviceDialog from '../components/devices/DeleteDeviceDialog.tsx'
import DeviceActionsMenu from '../components/devices/DeviceActionsMenu.tsx'
import DeviceFormDialog from '../components/devices/DeviceFormDialog.tsx'
import PairingDialog from '../components/devices/PairingDialog.tsx'
import VerifyEmailAlert from '../components/devices/VerifyEmailAlert.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import PageLoader from '../components/PageLoader.tsx'
import {
  useActivateDevice,
  useDeactivateDevice,
  useDevices,
  useDisconnectDevice,
  useLogoutDevice,
} from '../hooks/useDevices.ts'
import { useMe } from '../hooks/useMe.ts'
import { cn } from '../lib/cn.ts'
import { errorMessage } from '../lib/errors.ts'
import { formatDateTime } from '../lib/format.ts'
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

const gridCols =
  'grid grid-cols-[minmax(0,1.2fr)_minmax(0,1.3fr)_minmax(0,0.9fr)_minmax(0,0.85fr)_minmax(0,1fr)_minmax(0,1fr)_5rem] gap-3'

function CopyID({ id }: { id: string }) {
  const [copied, setCopied] = useState(false)
  return (
    <button
      type="button"
      title="Salin device id"
      aria-label="Salin device id"
      onClick={async (event) => {
        event.stopPropagation()
        try {
          await navigator.clipboard.writeText(id)
          setCopied(true)
          window.setTimeout(() => setCopied(false), 1200)
        } catch {
          /* ignore */
        }
      }}
      className="inline-flex max-w-full items-center gap-1 rounded px-1 py-0.5 font-mono text-[11px] text-neutral-500 transition duration-hover hover:bg-neutral-100 hover:text-neutral-800"
    >
      <span className="truncate">{id}</span>
      {copied ? (
        <Check className="h-3 w-3 shrink-0 text-success" strokeWidth={2} aria-hidden="true" />
      ) : (
        <Copy className="h-3 w-3 shrink-0" strokeWidth={1.75} aria-hidden="true" />
      )}
    </button>
  )
}

const PER_PAGE = 10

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
  const [formOpen, setFormOpen] = useState(false)
  const [verifyOpen, setVerifyOpen] = useState(false)
  const [pendingDelete, setPendingDelete] = useState<Device | null>(null)
  const [pairingDevice, setPairingDevice] = useState<Device | null>(null)
  const [confirm, setConfirm] = useState<{ kind: ConfirmKind; device: Device } | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)
  const [queryInput, setQueryInput] = useState('')
  const [query, setQuery] = useState('')
  const [statusFilter, setStatusFilter] = useState<'' | DeviceStatus>('')
  const [page, setPage] = useState(1)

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
  const totalPages = Math.max(meta?.total_pages ?? 0, 1)
  const currentPage = meta?.page ?? page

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
    action.mutate(device, {
      onSuccess: () => {
        setConfirm(null)
        setFeedback({ title: 'Berhasil', message: okMessage || okTitle, tone: 'success' })
      },
      onError: (err) => {
        setConfirm(null)
        setFeedback({ title: 'Gagal', message: errorMessage(err), tone: 'error' })
      },
    })
  }

  function clearFilters() {
    setQueryInput('')
    setQuery('')
    setStatusFilter('')
    setPage(1)
  }

  const confirmLoading = disconnect.isPending || logout.isPending || deactivate.isPending
  const menuProps = {
    onConnect,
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

  return (
    <section className="space-y-6">
      <header className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <h1 className="shrink-0 text-[28px] font-bold leading-9 text-neutral-900">Devices</h1>

        <div className="flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-center lg:max-w-3xl lg:justify-end">
          <div className="flex min-w-0 flex-1 items-center gap-3">
            <label className="relative block min-w-0 flex-1">
              <span className="sr-only">Cari device</span>
              <Search
                className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-400"
                strokeWidth={1.75}
                aria-hidden="true"
              />
              <input
                type="search"
                value={queryInput}
                onChange={(event) => setQueryInput(event.target.value)}
                placeholder="Cari nama atau nomor…"
                className="h-10 w-full rounded-md border border-neutral-200 bg-white py-2 pl-9 pr-3 text-sm text-neutral-900 placeholder:text-neutral-400 transition duration-hover focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100"
              />
            </label>

            <label className="relative block w-full shrink-0 sm:w-48">
              <span className="sr-only">Filter status</span>
              <select
                value={statusFilter}
                onChange={(event) => {
                  setStatusFilter(event.target.value as '' | DeviceStatus)
                  setPage(1)
                }}
                className={cn(
                  'h-10 w-full cursor-pointer appearance-none rounded-md border border-neutral-200 bg-white py-2 pl-3 pr-9 text-center text-sm text-neutral-900 transition duration-hover',
                  'hover:border-neutral-300 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100',
                )}
              >
                <option value="">Semua status</option>
                {statusOptions.map((option) => (
                  <option key={option} value={option}>
                    {statusLabel[option]}
                  </option>
                ))}
              </select>
              <ChevronDown
                className="pointer-events-none absolute right-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-400"
                strokeWidth={1.75}
                aria-hidden="true"
              />
            </label>
          </div>

          <Button onClick={onAdd} className="shrink-0">
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah Device
          </Button>
        </div>
      </header>

      {devices.isLoading && <PageLoader label="Memuat device" />}

      {devices.isSuccess && !hasActiveFilter && rows.length === 0 && (
        <Card className="border-dashed p-10 text-center">
          <Smartphone className="mx-auto h-8 w-8 text-neutral-300" strokeWidth={1.5} aria-hidden="true" />
          <p className="mt-3 text-sm font-medium text-neutral-700">Belum ada device</p>
          <p className="mt-1 text-[13px] text-neutral-500">
            Tambahkan device dan hubungkan dengan memindai QR WhatsApp.
          </p>
          <Button className="mt-4" onClick={onAdd}>
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah Device
          </Button>
        </Card>
      )}

      {devices.isSuccess && hasActiveFilter && rows.length === 0 && (
        <Card className="border-dashed p-8 text-center">
          <p className="text-sm font-medium text-neutral-700">Tidak ada device yang cocok</p>
          <p className="mt-1 text-[13px] text-neutral-500">Ubah kata kunci atau status, lalu coba lagi.</p>
          <Button className="mt-4" size="sm" variant="outline" onClick={clearFilters}>
            Reset filter
          </Button>
        </Card>
      )}

      {devices.isSuccess && rows.length > 0 && (
        <>
          <div className="hidden md:block">
            <div
              className={cn(
                gridCols,
                'rounded-lg border border-neutral-200 bg-white px-4 py-3 text-[13px] font-medium text-neutral-500',
              )}
              role="row"
            >
              <span role="columnheader">Nama</span>
              <span role="columnheader">Device ID</span>
              <span role="columnheader">Nomor</span>
              <span role="columnheader">Status</span>
              <span role="columnheader">Terakhir terhubung</span>
              <span role="columnheader">Dibuat</span>
              <span className="text-right" role="columnheader">
                Aksi
              </span>
            </div>

            <div role="rowgroup" aria-label="Daftar device">
              {rows.map((device) => (
                <div
                  key={device.id}
                  className={cn(
                    gridCols,
                    'items-center border-b border-neutral-200 px-4 py-3 text-sm last:border-b-0',
                  )}
                  role="row"
                >
                  <span className="truncate font-medium text-neutral-900" role="cell">
                    {device.name}
                  </span>
                  <span className="min-w-0" role="cell">
                    <CopyID id={device.id} />
                  </span>
                  <span className="truncate text-neutral-600" role="cell">
                    {device.phone_number ?? '—'}
                  </span>
                  <span role="cell">
                    <Badge tone={statusTone(device.status)}>{statusLabel[device.status]}</Badge>
                  </span>
                  <span className="truncate text-neutral-600" role="cell">
                    {formatDateTime(device.last_connected_at)}
                  </span>
                  <span className="truncate text-neutral-600" role="cell">
                    {formatDateTime(device.created_at)}
                  </span>
                  <span className="flex justify-end" role="cell">
                    <DeviceActionsMenu device={device} {...menuProps} />
                  </span>
                </div>
              ))}
            </div>
          </div>

          <div className="grid gap-3 md:hidden">
            {rows.map((device) => (
              <Card key={device.id} className="space-y-3 p-4 shadow-none">
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <p className="font-semibold text-neutral-900">{device.name}</p>
                    <p className="mt-0.5 text-[13px] text-neutral-500">{device.phone_number ?? '—'}</p>
                    <div className="mt-1">
                      <CopyID id={device.id} />
                    </div>
                  </div>
                  <div className="flex shrink-0 items-center gap-2">
                    <Badge tone={statusTone(device.status)}>{statusLabel[device.status]}</Badge>
                    <DeviceActionsMenu device={device} {...menuProps} />
                  </div>
                </div>
                <dl className="grid grid-cols-2 gap-2 text-[13px] text-neutral-500">
                  <div>
                    <dt>Terakhir terhubung</dt>
                    <dd className="text-neutral-700">{formatDateTime(device.last_connected_at)}</dd>
                  </div>
                  <div>
                    <dt>Dibuat</dt>
                    <dd className="text-neutral-700">{formatDateTime(device.created_at)}</dd>
                  </div>
                </dl>
              </Card>
            ))}
          </div>

          {(meta?.total_pages ?? 0) > 1 && (
            <div className="flex items-center justify-center gap-3 pt-2">
              <Button
                size="sm"
                variant="ghost"
                className="px-2"
                aria-label="Halaman sebelumnya"
                disabled={currentPage <= 1 || devices.isFetching}
                onClick={() => setPage(currentPage - 1)}
              >
                <ChevronLeft className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
              </Button>
              <span className="min-w-[3rem] text-center text-sm text-neutral-700">{currentPage}</span>
              <Button
                size="sm"
                variant="ghost"
                className="px-2"
                aria-label="Halaman berikutnya"
                disabled={currentPage >= totalPages || devices.isFetching}
                onClick={() => setPage(currentPage + 1)}
              >
                <ChevronRight className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
              </Button>
            </div>
          )}
        </>
      )}

      <DeviceFormDialog
        open={formOpen}
        onClose={() => setFormOpen(false)}
        onFinished={(message) => setFeedback({ title: 'Berhasil', message, tone: 'success' })}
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
          setFeedback({
            title: 'Berhasil',
            message: `Device “${name}” berhasil dihapus.`,
            tone: 'success',
          })
        }
        onError={(message) => setFeedback({ title: 'Gagal menghapus', message, tone: 'error' })}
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
        onConfirm={runConfirm}
        onClose={() => setConfirm(null)}
      />
      <PairingDialog
        device={pairingDevice}
        onClose={() => setPairingDevice(null)}
        onConnected={() =>
          setFeedback({
            title: 'Berhasil',
            message: 'Device berhasil terhubung.',
            tone: 'success',
          })
        }
      />
      <FeedbackDialog
        open={feedback !== null}
        title={feedback?.title ?? ''}
        message={feedback?.message ?? ''}
        tone={feedback?.tone}
        onClose={() => setFeedback(null)}
      />
    </section>
  )
}
