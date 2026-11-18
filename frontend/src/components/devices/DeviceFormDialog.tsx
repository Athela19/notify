import { Loader2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import Input from '../ui/Input.tsx'
import { ModalMessage, ModalStage } from '../ui/ModalStage.tsx'
import { useToast } from '../ui/Toast.tsx'
import { useCreateDevice } from '../../hooks/useDevices.ts'
import { useFormatDateTime } from '../../hooks/useMe.ts'
import { cn } from '../../lib/cn.ts'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import type { Device } from '../../types/device.ts'
import PairingPanel from './PairingPanel.tsx'

type Step = 1 | 2 | 3

type Props = {
  open: boolean
  onClose: () => void
  onFinished?: (message: string) => void
}

const statusLabel: Record<Device['status'], string> = {
  pending: 'Menunggu',
  connecting: 'Menghubungkan',
  qr_pending: 'Menunggu QR',
  connected: 'Terhubung',
  disconnected: 'Terputus',
  logged_out: 'Keluar',
  error: 'Error',
  suspended: 'Ditangguhkan',
}

export default function DeviceFormDialog({ open, onClose, onFinished }: Props) {
  const formatDateTime = useFormatDateTime()
  const [step, setStep] = useState<Step>(1)
  const [name, setName] = useState('')
  const [created, setCreated] = useState<Device | null>(null)
  const [confirmed, setConfirmed] = useState<Device | null>(null)
  const create = useCreateDevice()
  const toast = useToast()
  const fields = fieldErrors(create.error)

  useEffect(() => {
    if (!open) {
      return
    }
    setStep(1)
    setName('')
    setCreated(null)
    setConfirmed(null)
    create.reset()
  }, [open])

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    create.mutate(
      { name },
      {
        onSuccess: (data) => {
          setCreated(data.device)
          setStep(2)
        },
        onError: (err) => {
          if (!Object.keys(fieldErrors(err)).length) {
            toast.push({ title: 'Gagal menyimpan', message: errorMessage(err), tone: 'error' })
          }
        },
      },
    )
  }

  function skipConnect() {
    onFinished?.('Device berhasil ditambahkan. Anda bisa menghubungkan nanti.')
    onClose()
  }

  function finishConfirm() {
    onFinished?.('Device berhasil terhubung.')
    onClose()
  }

  const title =
    step === 1 ? 'Tambah Device' : step === 2 ? 'Hubungkan Device' : 'Konfirmasi Data'

  return (
    <Dialog open={open} title={title} onClose={onClose} className={step === 2 ? 'max-w-lg' : undefined}>
      <StepIndicator step={step} />

      {step === 1 && (
        <div className="mt-4 space-y-4">
          {create.isPending ? (
            <>
              <ModalStage>
                <Loader2 className="h-8 w-8 animate-spin text-brand-500" aria-hidden="true" />
                <span className="sr-only">Menyimpan</span>
              </ModalStage>
              <ModalMessage detail="Menyimpan device…" />
            </>
          ) : (
            <form onSubmit={submit} className="space-y-4" noValidate>
              <Input
                label="Nama device"
                name="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                error={fields.name}
                maxLength={64}
                autoComplete="off"
                placeholder="Nomor Utama"
                required
              />
              <div className="flex justify-end gap-2 pt-1">
                <Button type="button" variant="outline" onClick={onClose}>
                  Batal
                </Button>
                <Button type="submit" disabled={!name.trim()}>
                  Lanjut
                </Button>
              </div>
            </form>
          )}
        </div>
      )}

      {step === 2 && created && (
        <div className="mt-4">
          <PairingPanel
            device={created}
            onConnected={(device) => {
              setConfirmed(device)
              setStep(3)
            }}
            onCancel={skipConnect}
            cancelLabel="Lewati"
          />
        </div>
      )}

      {step === 3 && confirmed && (
        <div className="mt-4 space-y-4">
          <dl className="space-y-3 text-sm">
            <div className="flex justify-between gap-4">
              <dt className="text-neutral-500">Nama</dt>
              <dd className="font-medium text-neutral-900">{confirmed.name}</dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-neutral-500">Nomor</dt>
              <dd className="font-medium text-neutral-900">{confirmed.phone_number ?? '—'}</dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-neutral-500">Status</dt>
              <dd className="font-medium text-neutral-900">{statusLabel[confirmed.status]}</dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-neutral-500">Terakhir terhubung</dt>
              <dd className="font-medium text-neutral-900">{formatDateTime(confirmed.last_connected_at)}</dd>
            </div>
          </dl>
          <div className="flex justify-end">
            <Button type="button" onClick={finishConfirm}>
              Selesai
            </Button>
          </div>
        </div>
      )}
    </Dialog>
  )
}

function StepIndicator({ step }: { step: Step }) {
  return (
    <ol className="flex items-center gap-2" aria-label="Langkah tambah device">
      <StepItem index={1} label="Detail" active={step === 1} done={step > 1} />
      <div className="h-px flex-1 bg-neutral-200" aria-hidden="true" />
      <StepItem index={2} label="Connect" active={step === 2} done={step > 2} />
      <div className="h-px flex-1 bg-neutral-200" aria-hidden="true" />
      <StepItem index={3} label="Selesai" active={step === 3} done={false} />
    </ol>
  )
}

function StepItem({
  index,
  label,
  active,
  done,
}: {
  index: number
  label: string
  active: boolean
  done: boolean
}) {
  return (
    <li
      className={cn(
        'flex items-center gap-2 text-sm',
        active || done ? 'text-neutral-900' : 'text-neutral-400',
      )}
      aria-current={active ? 'step' : undefined}
    >
      <span
        className={cn(
          'inline-flex h-6 w-6 items-center justify-center rounded-full text-xs font-semibold',
          active && 'bg-brand-500 text-white',
          done && 'bg-brand-100 text-brand-700',
          !active && !done && 'bg-neutral-100 text-neutral-500',
        )}
      >
        {index}
      </span>
      <span className="font-medium">{label}</span>
    </li>
  )
}
