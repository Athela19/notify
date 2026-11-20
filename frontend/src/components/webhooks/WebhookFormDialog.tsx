import { Info } from 'lucide-react'
import { useEffect, useState } from 'react'
import Alert from '../ui/Alert.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import Input from '../ui/Input.tsx'
import Select from '../ui/Select.tsx'
import { cn } from '../../lib/cn.ts'
import { webhookEvents, webhookStatusLabels } from '../../lib/webhooks.ts'
import type { WebhookEndpoint, WebhookInput, WebhookStatus } from '../../types/webhook.ts'

type Props = {
  open: boolean
  endpoint: WebhookEndpoint | null
  loading?: boolean
  fields?: Record<string, string>
  onClose: () => void
  onSubmit: (input: WebhookInput) => void
}

export default function WebhookFormDialog({
  open,
  endpoint,
  loading = false,
  fields,
  onClose,
  onSubmit,
}: Props) {
  const [url, setUrl] = useState('')
  const [events, setEvents] = useState<string[]>([])
  const [status, setStatus] = useState<WebhookStatus>('active')
  const [localError, setLocalError] = useState<string | null>(null)

  useEffect(() => {
    if (!open) {
      return
    }
    setUrl(endpoint?.url ?? '')
    setEvents(endpoint?.events ? [...endpoint.events] : [])
    setStatus(endpoint?.status ?? 'active')
    setLocalError(null)
  }, [open, endpoint])

  const unboundFieldError = fields
    ? Object.entries(fields)
        .filter(([key]) => key !== 'url' && key !== 'status')
        .map(([, value]) => value)
        .join(' ')
    : ''

  function toggleEvent(value: string) {
    setEvents((current) =>
      current.includes(value)
        ? current.filter((event) => event !== value)
        : [...current, value],
    )
  }

  function submit() {
    const value = url.trim()
    if (!value || value.length > 2048) {
      setLocalError('URL endpoint harus 1–2048 karakter.')
      return
    }
    try {
      const parsed = new URL(value)
      if (parsed.protocol !== 'https:' && parsed.protocol !== 'http:') {
        setLocalError('URL endpoint harus menggunakan http atau https.')
        return
      }
    } catch {
      setLocalError('URL endpoint tidak valid.')
      return
    }
    if (events.length === 0) {
      setLocalError('Pilih minimal satu event.')
      return
    }
    setLocalError(null)
    onSubmit({ url: value, events, ...(endpoint ? { status } : {}) })
  }

  return (
    <Dialog
      open={open}
      title={endpoint ? 'Edit endpoint' : 'Tambah endpoint'}
      onClose={onClose}
      className="max-w-lg"
    >
      <div className="space-y-4">
        {(localError || unboundFieldError) && (
          <Alert tone="error">{localError ?? unboundFieldError}</Alert>
        )}

        <Input
          label="URL endpoint"
          value={url}
          onChange={(event) => setUrl(event.target.value)}
          placeholder="https://example.com/webhooks/notify"
          maxLength={2048}
          autoFocus
          error={fields?.url}
          hint="Gunakan HTTPS di production. Endpoint harus dapat diakses publik."
        />

        {endpoint && (
          <Select
            label="Status"
            value={status}
            onValueChange={(value) => setStatus(value as WebhookStatus)}
            error={fields?.status}
            options={[
              { value: 'active', label: webhookStatusLabels.active },
              { value: 'paused', label: webhookStatusLabels.paused },
              { value: 'disabled', label: webhookStatusLabels.disabled },
            ]}
            hint="Mengaktifkan kembali akan mereset hitungan kegagalan."
          />
        )}

        <fieldset className="space-y-2">
          <legend className="text-sm font-medium text-neutral-700">Event</legend>
          <div className="grid gap-2 sm:grid-cols-2">
            {webhookEvents.map((event) => {
              const checked = events.includes(event.value)
              return (
                <label
                  key={event.value}
                  className={cn(
                    'flex cursor-pointer items-start gap-2 rounded-md border px-3 py-2 text-sm transition',
                    checked
                      ? 'border-brand-500 bg-brand-50 text-neutral-900'
                      : 'border-neutral-200 text-neutral-700 hover:border-neutral-300',
                  )}
                >
                  <input
                    type="checkbox"
                    className="mt-0.5 h-4 w-4 accent-brand-600"
                    checked={checked}
                    onChange={() => toggleEvent(event.value)}
                  />
                  <span>
                    <span className="block font-medium">{event.label}</span>
                    <span className="block font-mono text-[11px] text-neutral-500">{event.value}</span>
                  </span>
                </label>
              )
            })}
          </div>
        </fieldset>

        <p className="flex items-start gap-2 text-xs leading-relaxed text-neutral-500">
          <Info className="mt-0.5 h-4 w-4 shrink-0" strokeWidth={1.75} aria-hidden="true" />
          <span>
            {endpoint
              ? 'Perubahan event berlaku untuk pengiriman berikutnya. Secret endpoint tidak berubah.'
              : 'Secret dibuat otomatis dan hanya ditampilkan sekali setelah endpoint disimpan.'}
          </span>
        </p>

        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={onClose} disabled={loading}>
            Batal
          </Button>
          <Button onClick={submit} loading={loading}>
            {endpoint ? 'Simpan' : 'Tambah endpoint'}
          </Button>
        </div>
      </div>
    </Dialog>
  )
}
