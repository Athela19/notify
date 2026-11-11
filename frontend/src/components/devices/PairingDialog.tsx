import QRCode from 'qrcode'
import { useEffect, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { useConnectDevice, deviceKeys } from '../../hooks/useDevices.ts'
import { useDeviceSocket, type DeviceSocketEvent } from '../../hooks/useDeviceSocket.ts'
import { errorMessage } from '../../lib/errors.ts'
import type { Device } from '../../types/device.ts'
import Alert from '../ui/Alert.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'

type Phase = 'initializing' | 'waiting_qr' | 'qr' | 'connected' | 'expired' | 'failed'

type Props = {
  device: Device | null
  onClose: () => void
}

export default function PairingDialog({ device, onClose }: Props) {
  const open = Boolean(device)
  const queryClient = useQueryClient()
  const connect = useConnectDevice()
  const [phase, setPhase] = useState<Phase>('initializing')
  const [qrData, setQrData] = useState<string | null>(null)
  const [qrImage, setQrImage] = useState<string | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const [bootError, setBootError] = useState<string | null>(null)

  useEffect(() => {
    if (!device) {
      return
    }
    setPhase('initializing')
    setQrData(null)
    setQrImage(null)
    setMessage(null)
    setBootError(null)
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
          setBootError(errorMessage(err))
          setPhase('failed')
        }
      })
    return () => {
      cancelled = true
    }
  }, [device?.id])

  useEffect(() => {
    if (!qrData) {
      setQrImage(null)
      return
    }
    let cancelled = false
    QRCode.toDataURL(qrData, {
      errorCorrectionLevel: 'M',
      margin: 2,
      width: 280,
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
          setMessage('QR tidak dapat ditampilkan. Coba Connect lagi.')
          setPhase('failed')
        }
      })
    return () => {
      cancelled = true
    }
  }, [qrData])

  function onEvent(event: DeviceSocketEvent) {
    if (event.type === 'qr') {
      setQrData(event.payload)
      setMessage(null)
      return
    }
    if (event.type === 'status') {
      if (event.status === 'qr_pending') {
        setPhase((prev) => (prev === 'qr' || prev === 'connected' ? prev : 'waiting_qr'))
      }
      if (event.status === 'connected') {
        setPhase('connected')
        void queryClient.invalidateQueries({ queryKey: deviceKeys.all })
        window.setTimeout(() => onClose(), 1200)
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
      setPhase(event.code === 'PAIRING_TIMEOUT' ? 'expired' : 'failed')
      void queryClient.invalidateQueries({ queryKey: deviceKeys.all })
    }
  }

  useDeviceSocket({
    deviceId: device?.id ?? null,
    enabled: open && phase !== 'failed' && phase !== 'connected' && !bootError,
    onEvent,
  })

  const title = device ? `Hubungkan ${device.name}` : 'Hubungkan device'
  const description = statusCopy(phase)

  return (
    <Dialog open={open} title={title} description={description} onClose={onClose} className="max-w-lg">
      <div className="space-y-4">
        {(bootError || message) && (
          <Alert tone="error" title={phase === 'expired' ? 'QR kedaluwarsa' : 'Pairing gagal'}>
            {bootError ?? message}
          </Alert>
        )}

        <div className="flex justify-center rounded-lg border border-neutral-200 bg-white p-4">
          {qrImage ? (
            <img src={qrImage} alt="Kode QR WhatsApp" className="h-[280px] w-[280px]" />
          ) : (
            <div className="flex h-[280px] w-[280px] items-center justify-center bg-neutral-50 text-sm text-neutral-500">
              {phase === 'initializing' || phase === 'waiting_qr' ? 'Menyiapkan QR…' : 'QR belum tersedia'}
            </div>
          )}
        </div>

        <ol className="list-decimal space-y-1 pl-5 text-sm text-neutral-600">
          <li>Buka WhatsApp di HP Anda.</li>
          <li>Pilih Perangkat tertaut → Tautkan perangkat.</li>
          <li>Pindai QR di atas sebelum kedaluwarsa.</li>
        </ol>

        <div className="flex justify-end gap-2">
          {(phase === 'expired' || phase === 'failed') && device && (
            <Button
              onClick={() => {
                setBootError(null)
                setMessage(null)
                setQrData(null)
                setPhase('initializing')
                connect
                  .mutateAsync(device)
                  .then(() => setPhase('waiting_qr'))
                  .catch((err: unknown) => {
                    setBootError(errorMessage(err))
                    setPhase('failed')
                  })
              }}
            >
              Coba lagi
            </Button>
          )}
          <Button variant="outline" onClick={onClose}>
            {phase === 'connected' ? 'Tutup' : 'Batal'}
          </Button>
        </div>
      </div>
    </Dialog>
  )
}

function statusCopy(phase: Phase): string {
  switch (phase) {
    case 'initializing':
      return 'Memulai koneksi…'
    case 'waiting_qr':
      return 'Menunggu kode QR dari server…'
    case 'qr':
      return 'Pindai QR dengan WhatsApp di HP Anda.'
    case 'connected':
      return 'Device berhasil terhubung.'
    case 'expired':
      return 'Sesi pairing berakhir. Anda bisa mencoba lagi.'
    case 'failed':
      return 'Pairing tidak berhasil.'
  }
}
