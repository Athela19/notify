import { Loader2 } from 'lucide-react'
import QRCode from 'qrcode'
import { useEffect, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { useConnectDevice, patchDeviceInLists } from '../../hooks/useDevices.ts'
import { useDeviceSocket, type DeviceSocketEvent } from '../../hooks/useDeviceSocket.ts'
import { errorMessage } from '../../lib/errors.ts'
import { devicesApi } from '../../services/devices.ts'
import type { Device, DeviceStatus } from '../../types/device.ts'
import Button from '../ui/Button.tsx'

export type PairingPhase = 'initializing' | 'waiting_qr' | 'qr' | 'connected' | 'expired' | 'failed'

type Props = {
  device: Device
  onConnected?: (device: Device) => void
  onCancel: () => void
  cancelLabel?: string
}

const PATCHABLE_STATUS: ReadonlySet<string> = new Set([
  'pending',
  'connecting',
  'qr_pending',
  'connected',
  'error',
])

export default function PairingPanel({
  device,
  onConnected,
  onCancel,
  cancelLabel = 'Batal',
}: Props) {
  const queryClient = useQueryClient()
  const connect = useConnectDevice()
  const [phase, setPhase] = useState<PairingPhase>('initializing')
  const [qrData, setQrData] = useState<string | null>(null)
  const [qrImage, setQrImage] = useState<string | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const doneRef = useRef(false)

  useEffect(() => {
    doneRef.current = false
    setQrData(null)
    setQrImage(null)
    setMessage(null)
    if (device.status === 'connecting' || device.status === 'qr_pending') {
      setPhase('waiting_qr')
      return
    }
    setPhase('initializing')
    let cancelled = false
    connect
      .mutateAsync(device)
      .then(() => {
        if (!cancelled) {
          setPhase('waiting_qr')
        }
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          setMessage(errorMessage(err))
          setPhase('failed')
        }
      })
    return () => {
      cancelled = true
    }
  }, [device.id, device.status])

  useEffect(() => {
    if (!qrData) {
      setQrImage(null)
      return
    }
    let cancelled = false
    QRCode.toDataURL(qrData, {
      errorCorrectionLevel: 'M',
      margin: 2,
      width: 240,
      color: { dark: '#111111', light: '#ffffff' },
    })
      .then((url) => {
        if (!cancelled) {
          setQrImage(url)
          setPhase((prev) => (prev === 'connected' || prev === 'failed' || prev === 'expired' ? prev : 'qr'))
        }
      })
      .catch(() => {
        if (!cancelled) {
          setMessage('QR tidak bisa ditampilkan. Coba hubungkan lagi.')
          setPhase('failed')
        }
      })
    return () => {
      cancelled = true
    }
  }, [qrData])

  function syncStatus(status: DeviceStatus) {
    patchDeviceInLists(queryClient, { ...device, status })
  }

  async function finishConnected() {
    if (doneRef.current) {
      return
    }
    doneRef.current = true
    setPhase('connected')
    try {
      const data = await devicesApi.get(device.id)
      patchDeviceInLists(queryClient, data.device)
      onConnected?.(data.device)
    } catch {
      const fallback = { ...device, status: 'connected' as const }
      patchDeviceInLists(queryClient, fallback)
      onConnected?.(fallback)
    }
  }

  function onEvent(event: DeviceSocketEvent) {
    if (event.type === 'qr') {
      setQrData(event.payload)
      setMessage(null)
      return
    }
    if (event.type === 'status') {
      if (PATCHABLE_STATUS.has(event.status) && event.status !== 'connected') {
        syncStatus(event.status as DeviceStatus)
      }
      if (event.status === 'qr_pending') {
        setPhase((prev) => (prev === 'qr' || prev === 'connected' ? prev : 'waiting_qr'))
      }
      if (event.status === 'connected') {
        void finishConnected()
      }
      if (event.status === 'pending') {
        setPhase('expired')
      }
      if (event.status === 'error') {
        setPhase('failed')
      }
      return
    }
    if (event.type === 'error') {
      setMessage(event.message)
      const expired = event.code === 'PAIRING_TIMEOUT'
      setPhase(expired ? 'expired' : 'failed')
      syncStatus(expired ? 'pending' : 'error')
    }
  }

  useDeviceSocket({
    deviceId: device.id,
    enabled: phase !== 'failed' && phase !== 'connected' && phase !== 'expired',
    onEvent,
  })

  function retry() {
    setMessage(null)
    setQrData(null)
    setPhase('initializing')
    doneRef.current = false
    connect
      .mutateAsync(device)
      .then(() => setPhase('waiting_qr'))
      .catch((err: unknown) => {
        setMessage(errorMessage(err))
        setPhase('failed')
      })
  }

  const loading = phase === 'initializing' || phase === 'waiting_qr' || phase === 'connected'

  return (
    <div className="space-y-4">
      <p className="text-center text-sm text-neutral-500">{statusCopy(phase)}</p>

      {message && <p className="text-center text-sm text-danger">{message}</p>}

      <div className="flex justify-center">
        {qrImage && phase === 'qr' ? (
          <img src={qrImage} alt="Kode QR WhatsApp" className="h-[240px] w-[240px]" />
        ) : (
          <div className="flex h-[240px] w-[240px] items-center justify-center">
            {loading ? (
              <Loader2 className="h-8 w-8 animate-spin text-brand-500" aria-hidden="true" />
            ) : (
              <p className="text-sm text-neutral-500">QR belum tersedia</p>
            )}
          </div>
        )}
      </div>

      <div className="flex justify-center gap-2">
        {(phase === 'expired' || phase === 'failed') && (
          <Button type="button" onClick={retry}>
            Coba lagi
          </Button>
        )}
        {phase !== 'connected' && (
          <Button type="button" variant="outline" onClick={onCancel}>
            {cancelLabel}
          </Button>
        )}
      </div>
    </div>
  )
}

function statusCopy(phase: PairingPhase): string {
  switch (phase) {
    case 'initializing':
      return 'Menyiapkan koneksi…'
    case 'waiting_qr':
      return 'Menunggu kode QR…'
    case 'qr':
      return 'Pindai QR dengan WhatsApp di HP Anda.'
    case 'connected':
      return 'Berhasil terhubung. Menyimpan data…'
    case 'expired':
      return 'Waktu habis. Silakan coba lagi.'
    case 'failed':
      return 'Gagal menghubungkan.'
  }
}
