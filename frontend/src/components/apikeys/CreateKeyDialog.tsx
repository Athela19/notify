import { useEffect, useState } from 'react'
import Alert from '../ui/Alert.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import Input from '../ui/Input.tsx'
import type { CreateApiKeyInput } from '../../types/apikey.ts'

type Props = {
  open: boolean
  loading?: boolean
  error?: string | null
  onClose: () => void
  onSubmit: (input: CreateApiKeyInput) => void
}

export default function CreateKeyDialog({
  open,
  loading = false,
  error,
  onClose,
  onSubmit,
}: Props) {
  const [name, setName] = useState('')
  const [expiresAt, setExpiresAt] = useState('')
  const [localError, setLocalError] = useState<string | null>(null)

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
      setLocalError('Nama key harus 1–64 karakter.')
      return
    }
    let expiry: string | null = null
    if (expiresAt) {
      const date = new Date(expiresAt)
      if (Number.isNaN(date.getTime()) || date.getTime() <= Date.now()) {
        setLocalError('Tanggal kedaluwarsa harus di masa depan.')
        return
      }
      expiry = date.toISOString()
    }
    setLocalError(null)
    onSubmit({ name: value, expires_at: expiry })
  }

  return (
    <Dialog
      open={open}
      title="Buat API key"
      description="Key ini memberi akses programatik ke endpoint yang diizinkan."
      onClose={onClose}
    >
      <div className="space-y-4">
        {(localError || error) && <Alert tone="error">{localError ?? error}</Alert>}

        <Input
          label="Nama key"
          value={name}
          onChange={(event) => setName(event.target.value)}
          placeholder="Contoh: Integrasi Kasir"
          maxLength={64}
          autoFocus
        />
        <Input
          label="Kedaluwarsa (opsional)"
          type="datetime-local"
          value={expiresAt}
          onChange={(event) => setExpiresAt(event.target.value)}
          hint="Kosongkan bila key tidak perlu kedaluwarsa."
        />

        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={onClose} disabled={loading}>
            Batal
          </Button>
          <Button onClick={submit} loading={loading}>
            Buat key
          </Button>
        </div>
      </div>
    </Dialog>
  )
}
