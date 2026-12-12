import { useEffect, useState } from 'react'
import Alert from '../ui/Alert.tsx'
import Button from '../ui/Button.tsx'
import DateTimePicker from '../ui/DateTimePicker.tsx'
import Dialog from '../ui/Dialog.tsx'
import Input from '../ui/Input.tsx'
import { useTenantTimezone } from '../../hooks/useMe.ts'
import { zonedInputToUTC } from '../../lib/scheduleTime.ts'
import type { CreateApiKeyInput } from '../../types/apikey.ts'

type Props = {
  open: boolean
  loading?: boolean
  fields?: Record<string, string>
  onClose: () => void
  onSubmit: (input: CreateApiKeyInput) => void
}

export default function CreateKeyDialog({
  open,
  loading = false,
  fields,
  onClose,
  onSubmit,
}: Props) {
  const timeZone = useTenantTimezone()
  const [name, setName] = useState('')
  const [expiresAt, setExpiresAt] = useState('')
  const [localError, setLocalError] = useState<string | null>(null)

  const unboundFieldError = fields
    ? Object.entries(fields)
        .filter(([key]) => key !== 'name' && key !== 'expires_at')
        .map(([, value]) => value)
        .join(' ')
    : ''

  useEffect(() => {
    if (open) {
      setName('')
      setExpiresAt('')
      setLocalError(null)
    }
  }, [open])

  function submit() {
    const value = name.trim()
    if (value.length === 0 || value.length > 64) {
      setLocalError('Nama kunci harus 1–64 karakter.')
      return
    }
    let expiry: string | null = null
    if (expiresAt) {
      const iso = zonedInputToUTC(expiresAt, timeZone)
      if (!iso || new Date(iso).getTime() <= Date.now()) {
        setLocalError('Tanggal kedaluwarsa harus di masa depan.')
        return
      }
      expiry = iso
    }
    setLocalError(null)
    onSubmit({ name: value, expires_at: expiry })
  }

  return (
    <Dialog
      open={open}
      title="Buat kunci API"
      onClose={onClose}
    >
      <div className="space-y-4">
        {(localError || unboundFieldError) && (
          <Alert tone="error">{localError ?? unboundFieldError}</Alert>
        )}

        <Input
          label="Nama kunci"
          value={name}
          onChange={(event) => setName(event.target.value)}
          placeholder="Masukkan nama"
          maxLength={64}
          autoFocus
          error={fields?.name}
        />
        <DateTimePicker
          label="Kedaluwarsa"
          value={expiresAt}
          onChange={setExpiresAt}
          timeZone={timeZone}
          error={fields?.expires_at}
        />

        <p className="text-xs leading-relaxed text-neutral-500">
          Kunci ini memberi akses programatik ke endpoint yang diizinkan. Kosongkan bila kunci
          tidak perlu kedaluwarsa.
        </p>

        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={onClose} disabled={loading}>
            Batal
          </Button>
          <Button onClick={submit} loading={loading}>
            Buat kunci
          </Button>
        </div>
      </div>
    </Dialog>
  )
}
