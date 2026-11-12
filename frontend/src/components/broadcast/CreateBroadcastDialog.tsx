import { useEffect, useMemo, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import type { Device } from '../../types/device.ts'
import { cn } from '../../lib/cn.ts'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import Input from '../ui/Input.tsx'
import Select from '../ui/Select.tsx'

type Step = 1 | 2 | 3

type Props = {
  open: boolean
  devices: Device[]
  loading?: boolean
  onClose: () => void
  onSubmit: (input: {
    device_id: string
    name: string
    text: string
    recipients: string[]
    file?: File | null
    csv?: File | null
  }) => void
}

const fieldClass =
  'w-full rounded-md border border-neutral-200 bg-white px-3 py-2 text-sm text-neutral-900 transition duration-hover placeholder:text-neutral-400 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100'

const fileClass =
  'block w-full text-sm text-neutral-600 file:mr-3 file:rounded-md file:border-0 file:bg-neutral-100 file:px-3 file:py-2 file:text-sm file:font-medium file:text-neutral-700'

const MAX_MEDIA_BYTES = 16 * 1024 * 1024
const MAX_CSV_BYTES = 2 * 1024 * 1024

function splitRecipients(raw: string): string[] {
  return raw
    .split(/[\n,;]+/)
    .map((s) => s.trim())
    .filter(Boolean)
}

export default function CreateBroadcastDialog({ open, devices, loading, onClose, onSubmit }: Props) {
  const [step, setStep] = useState<Step>(1)
  const [deviceId, setDeviceId] = useState('')
  const [name, setName] = useState('')
  const [recipientsRaw, setRecipientsRaw] = useState('')
  const [csv, setCsv] = useState<File | null>(null)
  const [text, setText] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [fileError, setFileError] = useState<string | null>(null)
  const wasOpen = useRef(false)

  useEffect(() => {
    if (!open) {
      wasOpen.current = false
      return
    }
    if (wasOpen.current) {
      return
    }
    wasOpen.current = true
    setStep(1)
    setDeviceId(devices.find((d) => d.status === 'connected')?.id ?? devices[0]?.id ?? '')
    setName('')
    setRecipientsRaw('')
    setCsv(null)
    setText('')
    setFile(null)
    setFileError(null)
  }, [open, devices])

  const recipients = useMemo(() => splitRecipients(recipientsRaw), [recipientsRaw])
  const selectedDevice = devices.find((d) => d.id === deviceId)
  const canStep1 = !!deviceId && (recipients.length > 0 || !!csv)
  const canStep2 = !!text.trim() || !!file
  const canSubmit = canStep1 && canStep2 && !loading

  const title =
    step === 1 ? 'Tambah Broadcast' : step === 2 ? 'Konten Broadcast' : 'Konfirmasi Data'

  function goNext(event: FormEvent) {
    event.preventDefault()
    if (step === 1 && canStep1) {
      setStep(2)
      return
    }
    if (step === 2 && canStep2) {
      setStep(3)
    }
  }

  function submit() {
    if (!canSubmit) {
      return
    }
    onSubmit({
      device_id: deviceId,
      name: name.trim(),
      text: text.trim(),
      recipients,
      file,
      csv,
    })
  }

  return (
    <Dialog open={open} title={title} onClose={onClose} className="max-w-lg">
      <StepIndicator step={step} />

      {step === 1 && (
        <form className="mt-4 space-y-4" onSubmit={goNext} noValidate>
          <Select
            label="Device"
            value={deviceId}
            onValueChange={setDeviceId}
            placeholder="Pilih device"
            options={devices.map((d) => ({
              value: d.id,
              label: `${d.name}${d.status === 'connected' ? '' : ` · ${d.status}`}`,
            }))}
            hint={
              selectedDevice && selectedDevice.status !== 'connected'
                ? 'Device harus terhubung saat broadcast dimulai.'
                : undefined
            }
          />

          <Input
            label="Nama (opsional)"
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="Promo Maret"
            autoComplete="off"
          />

          <label className="block space-y-1.5">
            <span className="block text-sm font-medium text-neutral-700">Penerima</span>
            <textarea
              value={recipientsRaw}
              onChange={(event) => setRecipientsRaw(event.target.value)}
              rows={5}
              placeholder={'Satu nomor per baris\n0812…\n62813…'}
              className={cn(fieldClass, 'font-mono')}
            />
            <p className="text-[13px] text-neutral-500">{recipients.length} nomor dari textarea</p>
          </label>

          <label className="block space-y-1.5">
            <span className="block text-sm font-medium text-neutral-700">CSV (opsional)</span>
            <input
              type="file"
              accept=".csv,text/csv"
              onChange={(event) => {
                const next = event.target.files?.[0] ?? null
                if (next && next.size > MAX_CSV_BYTES) {
                  setCsv(null)
                  setFileError('CSV maksimal 2 MB.')
                  event.target.value = ''
                  return
                }
                setFileError(null)
                setCsv(next)
              }}
              className={fileClass}
            />
            {csv && <p className="text-[13px] text-neutral-500">{csv.name}</p>}
          </label>

          <div className="flex justify-end gap-2 pt-1">
            <Button type="button" variant="outline" onClick={onClose}>
              Batal
            </Button>
            <Button type="submit" disabled={!canStep1}>
              Lanjut
            </Button>
          </div>
        </form>
      )}

      {step === 2 && (
        <form className="mt-4 space-y-4" onSubmit={goNext} noValidate>
          <label className="block space-y-1.5">
            <span className="block text-sm font-medium text-neutral-700">Teks / caption</span>
            <textarea
              value={text}
              onChange={(event) => setText(event.target.value)}
              rows={5}
              placeholder="Isi pesan (opsional jika ada file)"
              className={fieldClass}
            />
          </label>

          <label className="block space-y-1.5">
            <span className="block text-sm font-medium text-neutral-700">File lampiran (opsional)</span>
            <input
              type="file"
              onChange={(event) => {
                const next = event.target.files?.[0] ?? null
                if (next && next.size > MAX_MEDIA_BYTES) {
                  setFile(null)
                  setFileError('Lampiran maksimal 16 MB.')
                  event.target.value = ''
                  return
                }
                setFileError(null)
                setFile(next)
              }}
              className={fileClass}
            />
            {file && <p className="text-[13px] text-neutral-500">{file.name}</p>}
            <p className="text-[12px] text-neutral-500">Maksimal 16 MB per lampiran.</p>
            {fileError && <p className="text-[13px] text-danger">{fileError}</p>}
          </label>

          <div className="flex justify-end gap-2 pt-1">
            <Button type="button" variant="outline" onClick={() => setStep(1)}>
              Kembali
            </Button>
            <Button type="submit" disabled={!canStep2}>
              Lanjut
            </Button>
          </div>
        </form>
      )}

      {step === 3 && (
        <div className="mt-4 space-y-4">
          <dl className="space-y-3 text-sm">
            <div className="flex justify-between gap-4">
              <dt className="text-neutral-500">Device</dt>
              <dd className="text-right font-medium text-neutral-900">
                {selectedDevice?.name ?? '—'}
              </dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-neutral-500">Nama</dt>
              <dd className="text-right font-medium text-neutral-900">{name.trim() || '—'}</dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-neutral-500">Penerima</dt>
              <dd className="text-right font-medium text-neutral-900">
                {recipients.length > 0 ? `${recipients.length} nomor` : '—'}
                {csv ? `${recipients.length > 0 ? ' + ' : ''}${csv.name}` : ''}
              </dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-neutral-500">Konten</dt>
              <dd className="max-w-[60%] text-right font-medium text-neutral-900">
                {text.trim() ? (
                  <span className="line-clamp-3 whitespace-pre-wrap">{text.trim()}</span>
                ) : (
                  '—'
                )}
              </dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-neutral-500">Lampiran</dt>
              <dd className="text-right font-medium text-neutral-900">{file?.name ?? '—'}</dd>
            </div>
          </dl>

          {recipients.length > 0 && (
            <div className="max-h-28 overflow-y-auto rounded-md border border-neutral-200 bg-neutral-50 px-3 py-2 font-mono text-[12px] text-neutral-600 [scrollbar-width:thin]">
              {recipients.slice(0, 20).map((phone) => (
                <p key={phone}>{phone}</p>
              ))}
              {recipients.length > 20 && (
                <p className="mt-1 text-neutral-400">+{recipients.length - 20} nomor lainnya</p>
              )}
            </div>
          )}

          <div className="flex justify-end gap-2 pt-1">
            <Button type="button" variant="outline" onClick={() => setStep(2)} disabled={loading}>
              Kembali
            </Button>
            <Button type="button" loading={loading} disabled={!canSubmit} onClick={submit}>
              Mulai broadcast
            </Button>
          </div>
        </div>
      )}
    </Dialog>
  )
}

function StepIndicator({ step }: { step: Step }) {
  return (
    <ol className="flex items-center gap-2" aria-label="Langkah tambah broadcast">
      <StepItem index={1} label="Penerima" active={step === 1} done={step > 1} />
      <div className="h-px flex-1 bg-neutral-200" aria-hidden="true" />
      <StepItem index={2} label="Konten" active={step === 2} done={step > 2} />
      <div className="h-px flex-1 bg-neutral-200" aria-hidden="true" />
      <StepItem index={3} label="Konfirmasi" active={step === 3} done={false} />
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
