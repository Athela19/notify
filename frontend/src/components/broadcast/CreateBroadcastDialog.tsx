import {
  File,
  FileAudio,
  FileImage,
  FileText,
  FileVideo,
} from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import type { Device } from '../../types/device.ts'
import { cn } from '../../lib/cn.ts'
import Button from '../ui/Button.tsx'
import DetailRow from '../ui/DetailRow.tsx'
import DateTimePicker from '../ui/DateTimePicker.tsx'
import Dialog from '../ui/Dialog.tsx'
import FileInput from '../ui/FileInput.tsx'
import Input from '../ui/Input.tsx'
import Select from '../ui/Select.tsx'
import Textarea from '../ui/Textarea.tsx'
import { useFormatDateTime, useTenantTimezone } from '../../hooks/useMe.ts'
import { zonedInputToUTC } from '../../lib/scheduleTime.ts'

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
    scheduled_at?: string
  }) => void
}

const MAX_MEDIA_BYTES = 16 * 1024 * 1024
const MAX_CSV_BYTES = 2 * 1024 * 1024

function splitRecipients(raw: string): string[] {
  return raw
    .split(/\n+/)
    .map((s) => s.trim())
    .filter(Boolean)
}

function attachmentIcon(file: File): LucideIcon {
  const type = file.type
  if (type.startsWith('image/')) {
    return FileImage
  }
  if (type.startsWith('video/')) {
    return FileVideo
  }
  if (type.startsWith('audio/')) {
    return FileAudio
  }
  if (type) {
    return FileText
  }
  return File
}

function attachmentTypeLabel(file: File): string {
  const ext = file.name.includes('.') ? file.name.split('.').pop()?.toUpperCase() : undefined
  return ext || file.type || 'File'
}

export default function CreateBroadcastDialog({ open, devices, loading, onClose, onSubmit }: Props) {
  const timeZone = useTenantTimezone()
  const formatDateTime = useFormatDateTime()
  const [step, setStep] = useState<Step>(1)
  const [deviceId, setDeviceId] = useState('')
  const [name, setName] = useState('')
  const [recipientsRaw, setRecipientsRaw] = useState('')
  const [csv, setCsv] = useState<File | null>(null)
  const [text, setText] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [fileError, setFileError] = useState<string | null>(null)
  const [csvError, setCsvError] = useState<string | null>(null)
  const [sendMode, setSendMode] = useState<'now' | 'scheduled'>('now')
  const [scheduleRaw, setScheduleRaw] = useState('')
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
    setCsvError(null)
    setSendMode('now')
    setScheduleRaw('')
  }, [open, devices])

  const recipients = useMemo(() => splitRecipients(recipientsRaw), [recipientsRaw])
  const selectedDevice = devices.find((d) => d.id === deviceId)
  const canStep1 = !!deviceId && !!name.trim() && (recipients.length > 0 || !!csv)
  const scheduledISO = sendMode === 'scheduled' && scheduleRaw ? zonedInputToUTC(scheduleRaw, timeZone) : null
  const scheduleError = (() => {
    if (sendMode !== 'scheduled') {
      return undefined
    }
    if (!scheduledISO) {
      return 'Jadwal tidak valid.'
    }
    const at = new Date(scheduledISO).getTime()
    const now = Date.now()
    if (at <= now + 60_000) {
      return 'Jadwal minimal 1 menit dari sekarang.'
    }
    if (at > now + 366 * 24 * 60 * 60 * 1000) {
      return 'Jadwal maksimal 1 tahun ke depan.'
    }
    return undefined
  })()
  const canStep2 = !!text.trim() || !!file
  const AttachmentIcon = file ? attachmentIcon(file) : File
  const canSubmit = canStep1 && canStep2 && !scheduleError && !loading

  const title =
    step === 1 ? 'Tambah Siaran' : step === 2 ? 'Konten Siaran' : 'Konfirmasi Data'

  function goNext(event: FormEvent) {
    event.preventDefault()
    if (step === 1 && canStep1 && !scheduleError) {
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
      scheduled_at: sendMode === 'scheduled' && scheduledISO ? scheduledISO : undefined,
    })
  }

  return (
    <Dialog open={open} title={title} onClose={onClose} className="max-w-lg">
      <StepIndicator step={step} />

      {step === 1 && (
        <form className="mt-4 space-y-4" onSubmit={goNext} noValidate>
          <Select
            label="Perangkat"
            value={deviceId}
            onValueChange={setDeviceId}
            placeholder="Pilih perangkat"
            options={devices.map((d) => ({
              value: d.id,
              label: `${d.name}${d.status === 'connected' ? '' : ` · ${d.status}`}`,
            }))}
            hint={
              selectedDevice && selectedDevice.status !== 'connected'
                ? 'Perangkat harus terhubung saat siaran dimulai.'
                : undefined
            }
          />

          <Input
            label="Nama"
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="Nama Siaran"
            autoComplete="off"
            required
          />

          <Select
            label="Waktu kirim"
            value={sendMode}
            onValueChange={(value) => setSendMode(value as 'now' | 'scheduled')}
            options={[
              { value: 'now', label: 'Kirim sekarang' },
              { value: 'scheduled', label: 'Jadwalkan' },
            ]}
          />

          {sendMode === 'scheduled' && (
            <DateTimePicker
              label="Tanggal dan waktu"
              value={scheduleRaw}
              onChange={setScheduleRaw}
              timeZone={timeZone}
              error={scheduleError}
              hint={
                scheduledISO && !scheduleError
                  ? `Akan dikirim ${formatDateTime(scheduledISO)}${timeZone ? ` (${timeZone})` : ''}`
                  : timeZone
                    ? `Zona waktu: ${timeZone}`
                    : undefined
              }
            />
          )}

          <Textarea
            label="Penerima"
            value={recipientsRaw}
            onChange={(event) => setRecipientsRaw(event.target.value.replace(/[^\d\n]+/g, '\n'))}
            rows={5}
            placeholder="Satu nomor per baris"
            className="font-mono"
          />

          <FileInput
            label="Upload file penerima (opsional)"
            accept=".csv,text/csv"
            hint="CSV, maksimal 2 MB."
            error={csvError ?? undefined}
            onChange={(event) => {
              const next = event.target.files?.[0] ?? null
              if (next && next.size > MAX_CSV_BYTES) {
                setCsv(null)
                setCsvError('CSV maksimal 2 MB.')
                event.target.value = ''
                return
              }
              setCsvError(null)
              setCsv(next)
            }}
          />
          {csv && <p className="text-[0.8125rem] text-neutral-500">{csv.name}</p>}

          <div className="flex justify-end gap-2 pt-1">
            <Button type="button" variant="outline" onClick={onClose}>
              Batal
            </Button>
            <Button type="submit" disabled={!canStep1 || !!scheduleError}>
              Lanjut
            </Button>
          </div>
        </form>
      )}

      {step === 2 && (
        <form className="mt-4 space-y-4" onSubmit={goNext} noValidate>
          <Textarea
            label="Pesan"
            value={text}
            onChange={(event) => setText(event.target.value)}
            rows={5}
            placeholder="Isi pesan"
          />

          <FileInput
            label="File"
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
            hint={file ? file.name : 'Maksimal 16 MB per lampiran.'}
            error={fileError ?? undefined}
          />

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
          <dl className="space-y-4">
            <DetailRow label="Perangkat">{selectedDevice?.name ?? '—'}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Nama">{name.trim()}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Waktu kirim">
              {sendMode === 'scheduled' && scheduledISO
                ? formatDateTime(scheduledISO)
                : 'Kirim sekarang'}
            </DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Jumlah nomor">
              {recipients.length > 0 ? `${recipients.length} nomor` : '—'}
              {csv ? `${recipients.length > 0 ? ' + ' : ''}${csv.name}` : ''}
            </DetailRow>
            <hr className="border-neutral-200" />
            <div className="space-y-2">
              <dt className="text-[0.75rem] text-neutral-500">Pesan</dt>
              <dd className="break-words text-[0.8125rem] text-neutral-800 whitespace-pre-wrap">
                {text.trim() || '—'}
              </dd>
            </div>
            {file && (
              <>
                <hr className="border-neutral-200" />
                <div className="space-y-2">
                  <dt className="text-[0.75rem] text-neutral-500">File</dt>
                  <dd>
                    <div className="flex items-center gap-3 rounded-lg border border-neutral-200 p-2">
                      <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-neutral-100 text-neutral-500">
                        <AttachmentIcon className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
                      </span>
                      <span className="min-w-0 flex-1">
                        <span
                          className="block truncate text-[0.8125rem] font-medium text-neutral-800"
                          title={file.name}
                        >
                          {file.name}
                        </span>
                        <span className="block text-xs text-neutral-500">
                          {attachmentTypeLabel(file)}
                        </span>
                      </span>
                    </div>
                  </dd>
                </div>
              </>
            )}
          </dl>

          <div className="flex justify-end gap-2 pt-1">
            <Button type="button" variant="outline" onClick={() => setStep(2)} disabled={loading}>
              Kembali
            </Button>
            <Button type="button" loading={loading} disabled={!canSubmit} onClick={submit}>
              {sendMode === 'scheduled' ? 'Jadwalkan siaran' : 'Mulai siaran'}
            </Button>
          </div>
        </div>
      )}
    </Dialog>
  )
}

function StepIndicator({ step }: { step: Step }) {
  return (
    <ol className="flex items-center gap-2" aria-label="Langkah tambah siaran">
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
