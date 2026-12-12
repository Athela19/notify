import { useState } from 'react'
import Button from '../ui/Button.tsx'
import Card from '../ui/Card.tsx'
import Input from '../ui/Input.tsx'
import SectionHeader from '../ui/SectionHeader.tsx'
import Textarea from '../ui/Textarea.tsx'
import { useToast } from '../ui/Toast.tsx'
import { errorMessage } from '../../lib/errors.ts'
import type { SettingsValues, SystemSettings } from '../../types/admin.ts'

export const settingsFields: { key: keyof SystemSettings; label: string }[] = [
  { key: 'price_per_message_idr', label: 'Harga per pesan' },
  { key: 'device_limit', label: 'Batas perangkat' },
  { key: 'apikey_active_limit', label: 'Batas API key aktif' },
  { key: 'webhook_endpoint_limit', label: 'Batas endpoint webhook' },
  { key: 'apikey_rate_limit_per_minute', label: 'Rate limit API key (/menit)' },
  { key: 'apikey_read_rate_limit_per_minute', label: 'Rate limit baca API key (/menit)' },
  { key: 'public_rate_limit_per_minute', label: 'Rate limit publik per IP (/menit)' },
]

type Props = {
  initial: SystemSettings
  title: string
  onSave: (values: SettingsValues, reason: string) => Promise<unknown>
  saving?: boolean
  bare?: boolean
}

export default function SettingsForm({ initial, title, onSave, saving = false, bare = false }: Props) {
  const toast = useToast()
  const [form, setForm] = useState<Record<keyof SystemSettings, string>>(() =>
    Object.fromEntries(settingsFields.map((f) => [f.key, String(initial[f.key])])) as Record<
      keyof SystemSettings,
      string
    >,
  )
  const [reason, setReason] = useState('')
  const [touched, setTouched] = useState(false)

  const reasonTrimmed = reason.trim()
  const reasonValid = reasonTrimmed.length >= 10 && reasonTrimmed.length <= 500

  function changedValues(): SettingsValues | null {
    const values: SettingsValues = {}
    for (const field of settingsFields) {
      const parsed = Number(form[field.key])
      if (!Number.isInteger(parsed)) {
        return null
      }
      if (parsed !== initial[field.key]) {
        values[field.key] = parsed
      }
    }
    return values
  }

  async function submit() {
    setTouched(true)
    const values = changedValues()
    if (values === null) {
      toast.push({ title: 'Nilai tidak valid', message: 'Semua nilai harus bilangan bulat.', tone: 'error' })
      return
    }
    if (Object.keys(values).length === 0) {
      toast.push({ title: 'Tidak ada perubahan', message: 'Ubah minimal satu nilai.', tone: 'warning' })
      return
    }
    if (!reasonValid) {
      return
    }
    try {
      await onSave(values, reasonTrimmed)
      setReason('')
      setTouched(false)
      toast.push({ title: 'Tersimpan', message: 'Langsung berlaku.', tone: 'success' })
    } catch (err) {
      toast.push({ title: 'Gagal menyimpan', message: errorMessage(err), tone: 'error' })
    }
  }

  const body = (
    <div className="space-y-4">
        <div className="space-y-4">
          {settingsFields.map((field) => (
            <Input
              key={field.key}
              label={field.label}
              type="number"
              min={field.key === 'price_per_message_idr' ? 0 : 1}
              step={1}
              value={form[field.key]}
              onChange={(event) =>
                setForm((prev) => ({ ...prev, [field.key]: event.target.value }))
              }
            />
          ))}
        </div>
        <Textarea
          label="Alasan"
          value={reason}
          onChange={(event) => setReason(event.target.value)}
          placeholder="Alasan (10–500 karakter)…"
          rows={3}
          error={touched && !reasonValid ? 'Alasan 10–500 karakter.' : undefined}
          hint="Wajib diisi. Dicatat di audit."
        />
        <div className="flex justify-end">
          <Button onClick={() => void submit()} loading={saving}>
            Simpan
          </Button>
        </div>
    </div>
  )

  if (bare) {
    return body
  }
  return (
    <Card padding="none" className="overflow-hidden">
      <SectionHeader title={title} className="border-b border-neutral-200 px-5 py-4" />
      <div className="px-5 py-4">{body}</div>
    </Card>
  )
}
