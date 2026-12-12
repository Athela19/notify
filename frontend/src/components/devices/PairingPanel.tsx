import { Loader2 } from 'lucide-react'
import QRCode from 'qrcode'
import { useEffect, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { useConnectDevice } from '../../hooks/useDevices.ts'
import { useDeviceSocket, type DeviceSocketEvent } from '../../hooks/useDeviceSocket.ts'
import { cn } from '../../lib/cn.ts'
import { errorMessage } from '../../lib/errors.ts'
import { devicesApi } from '../../services/devices.ts'
import type { Device, DeviceStatus } from '../../types/device.ts'
import Button from '../ui/Button.tsx'
import { ModalMessage, ModalStage } from '../ui/ModalStage.tsx'
import { useToast } from '../ui/Toast.tsx'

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
  const toast = useToast()
  const [phase, setPhase] = useState<PairingPhase>('initializing')
  const [qrData, setQrData] = useState<string | null>(null)
  const [qrImage, setQrImage] = useState<string | null>(null)
  const doneRef = useRef(false)

  useEffect(() => {
    doneRef.current = false
    setQrData(null)
    setQrImage(null)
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
          toast.push({ title: 'Gagal menghubungkan', message: errorMessage(err), tone: 'error' })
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
          toast.push({
            title: 'Gagal menampilkan QR',
            message: 'Kode QR tidak bisa ditampilkan. Coba hubungkan lagi.',
            tone: 'error',
          })
          setPhase('failed')
        }
      })
    return () => {
      cancelled = true
    }
  }, [qrData])

  function syncStatus(_status: DeviceStatus) {
    void queryClient.invalidateQueries({ queryKey: ['devices'] })
  }

  async function finishConnected() {
    if (doneRef.current) {
      return
    }
    doneRef.current = true
    setPhase('connected')
    try {
      const data = await devicesApi.get(device.id)
      void queryClient.invalidateQueries({ queryKey: ['devices'] })
      onConnected?.(data.device)
    } catch {
      const fallback = { ...device, status: 'connected' as const }
      void queryClient.invalidateQueries({ queryKey: ['devices'] })
      onConnected?.(fallback)
    }
  }

  function onEvent(event: DeviceSocketEvent) {
    if (event.type === 'qr') {
      setQrData(event.payload)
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
      toast.push({ title: 'Gagal menghubungkan', message: event.message, tone: 'error' })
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
    setQrData(null)
    setPhase('initializing')
    doneRef.current = false
    connect
      .mutateAsync(device)
      .then(() => setPhase('waiting_qr'))
      .catch((err: unknown) => {
        toast.push({ title: 'Gagal menghubungkan', message: errorMessage(err), tone: 'error' })
        setPhase('failed')
      })
  }

  const loading = phase === 'initializing' || phase === 'waiting_qr' || phase === 'connected'
  const showQr = Boolean(qrImage) && (phase === 'qr' || phase === 'expired')
  const isError = phase === 'failed' || phase === 'expired'

  return (
    <div className="space-y-4">
      {showQr ? (
        <div className="flex justify-center">
          <img
            src={qrImage!}
            alt="Kode QR WhatsApp"
            className={cn('h-[15rem] w-[15rem]', phase === 'expired' && 'opacity-40')}
          />
        </div>
      ) : loading ? (
        <ModalStage>
          <Loader2 className="h-8 w-8 animate-spin text-brand-500" aria-hidden="true" />
        </ModalStage>
      ) : null}

      <ModalMessage
        title={isError ? statusCopy(phase) : undefined}
        detail={isError ? undefined : statusCopy(phase)}
        tone={isError ? 'error' : 'neutral'}
      />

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
