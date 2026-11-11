import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import Alert from '../ui/Alert.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import Input from '../ui/Input.tsx'
import { useCreateDevice } from '../../hooks/useDevices.ts'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'

type Props = {
  open: boolean
  onClose: () => void
}

export default function DeviceFormDialog({ open, onClose }: Props) {
  const [name, setName] = useState('')
  const create = useCreateDevice()
  const fields = fieldErrors(create.error)

  useEffect(() => {
    if (!open) {
      return
    }
    setName('')
    create.reset()
  }, [open]) // reset form state when dialog opens

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    create.mutate(
      { name },
      {
        onSuccess: () => onClose(),
      },
    )
  }

  return (
    <Dialog
      open={open}
      onClose={onClose}
      title="Tambah Device"
      description="Berikan nama yang mudah dikenali. Pairing WhatsApp tersedia pada tahap berikutnya."
    >
      <form onSubmit={submit} className="space-y-4" noValidate>
        {create.isError && !Object.keys(fields).length && (
          <Alert tone="error">{errorMessage(create.error)}</Alert>
        )}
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
          <Button type="submit" loading={create.isPending} disabled={!name.trim()}>
            Simpan
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
