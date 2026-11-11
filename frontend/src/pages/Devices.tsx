import { Plus, Smartphone } from 'lucide-react'
import { useState } from 'react'
import DeleteDeviceDialog from '../components/devices/DeleteDeviceDialog.tsx'
import DeviceActionsMenu from '../components/devices/DeviceActionsMenu.tsx'
import DeviceFormDialog from '../components/devices/DeviceFormDialog.tsx'
import PairingDialog from '../components/devices/PairingDialog.tsx'
import VerifyEmailAlert from '../components/devices/VerifyEmailAlert.tsx'
import Alert from '../components/ui/Alert.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import { useDevices } from '../hooks/useDevices.ts'
import { useMe } from '../hooks/useMe.ts'
import { errorMessage } from '../lib/errors.ts'
import { formatDateTime } from '../lib/format.ts'
import type { Device, DeviceStatus } from '../types/device.ts'

const statusLabel: Record<DeviceStatus, string> = {
  pending: 'Pending',
  connecting: 'Connecting',
  qr_pending: 'Menunggu QR',
  connected: 'Connected',
  disconnected: 'Disconnected',
  logged_out: 'Logged out',
  error: 'Error',
  suspended: 'Suspended',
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
  const devices = useDevices()
  const [formOpen, setFormOpen] = useState(false)
  const [verifyOpen, setVerifyOpen] = useState(false)
  const [pendingDelete, setPendingDelete] = useState<Device | null>(null)
  const [pairingDevice, setPairingDevice] = useState<Device | null>(null)
  const [flash, setFlash] = useState<string | null>(null)

  const verified = Boolean(session?.user.email_verified_at)

  function onAdd() {
    setFlash(null)
    if (!verified) {
      setVerifyOpen(true)
      return
    }
    setFormOpen(true)
  }

  function onConnect(device: Device) {
    setFlash(null)
    if (!verified) {
      setVerifyOpen(true)
      return
    }
    setPairingDevice(device)
  }

  function onDelete(device: Device) {
    setFlash(null)
    setPendingDelete(device)
  }

  return (
    <section className="space-y-6">
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div className="space-y-1">
          <h1 className="text-[28px] font-bold leading-9 text-neutral-900">Devices</h1>
          <p className="text-sm text-neutral-500">Kelola device WhatsApp untuk workspace Anda.</p>
        </div>
        <Button onClick={onAdd}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Tambah Device
        </Button>
      </header>

      {flash && (
        <Alert tone="success" title="Berhasil">
          {flash}
        </Alert>
      )}

      {devices.isError && (
        <Alert tone="error" title="Gagal memuat device" className="items-center">
          <div className="flex flex-wrap items-center gap-3">
            <span>{errorMessage(devices.error)}</span>
            <Button size="sm" variant="outline" onClick={() => devices.refetch()}>
              Coba lagi
            </Button>
          </div>
        </Alert>
      )}

      {devices.isLoading && <DeviceSkeleton />}

      {devices.isSuccess && devices.data.length === 0 && (
        <Card className="border-dashed p-10 text-center">
          <Smartphone className="mx-auto h-8 w-8 text-neutral-300" strokeWidth={1.5} aria-hidden="true" />
          <p className="mt-3 text-sm font-medium text-neutral-700">Belum ada device</p>
          <p className="mt-1 text-[13px] text-neutral-500">
            Tambahkan device lalu Connect untuk memindai QR WhatsApp.
          </p>
          <Button className="mt-4" onClick={onAdd}>
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah Device
          </Button>
        </Card>
      )}

      {devices.isSuccess && devices.data.length > 0 && (
        <>
          <div className="hidden overflow-hidden rounded-lg border border-neutral-200 bg-white md:block">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-neutral-200 bg-neutral-50 text-[13px] text-neutral-500">
                <tr>
                  <th className="px-4 py-3 font-medium">Nama</th>
                  <th className="px-4 py-3 font-medium">Nomor</th>
                  <th className="px-4 py-3 font-medium">Status</th>
                  <th className="px-4 py-3 font-medium">Terakhir terhubung</th>
                  <th className="px-4 py-3 font-medium">Dibuat</th>
                  <th className="px-4 py-3 font-medium text-right">Aksi</th>
                </tr>
              </thead>
              <tbody>
                {devices.data.map((device) => (
                  <tr key={device.id} className="border-b border-neutral-100 last:border-0">
                    <td className="px-4 py-3 font-medium text-neutral-900">{device.name}</td>
                    <td className="px-4 py-3 text-neutral-600">{device.phone_number ?? '—'}</td>
                    <td className="px-4 py-3">
                      <Badge tone={statusTone(device.status)}>{statusLabel[device.status]}</Badge>
                    </td>
                    <td className="px-4 py-3 text-neutral-600">{formatDateTime(device.last_connected_at)}</td>
                    <td className="px-4 py-3 text-neutral-600">{formatDateTime(device.created_at)}</td>
                    <td className="px-4 py-3">
                      <div className="flex justify-end">
                        <DeviceActionsMenu device={device} onConnect={onConnect} onDelete={onDelete} />
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div className="grid gap-3 md:hidden">
            {devices.data.map((device) => (
              <Card key={device.id} className="space-y-3 p-4">
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <p className="font-semibold text-neutral-900">{device.name}</p>
                    <p className="mt-0.5 text-[13px] text-neutral-500">{device.phone_number ?? '—'}</p>
                  </div>
                  <div className="flex shrink-0 items-center gap-2">
                    <Badge tone={statusTone(device.status)}>{statusLabel[device.status]}</Badge>
                    <DeviceActionsMenu device={device} onConnect={onConnect} onDelete={onDelete} />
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
        </>
      )}

      <DeviceFormDialog open={formOpen} onClose={() => setFormOpen(false)} />
      <VerifyEmailAlert
        open={verifyOpen}
        email={session?.user.email}
        onClose={() => setVerifyOpen(false)}
      />
      <DeleteDeviceDialog
        device={pendingDelete}
        onClose={() => setPendingDelete(null)}
        onDeleted={(name) => setFlash(`Device “${name}” berhasil dihapus.`)}
      />
      <PairingDialog device={pairingDevice} onClose={() => setPairingDevice(null)} />
    </section>
  )
}

function DeviceSkeleton() {
  return (
    <div className="space-y-3" aria-hidden="true">
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-16 animate-pulse rounded-lg border border-neutral-200 bg-neutral-100" />
      ))}
    </div>
  )
}
