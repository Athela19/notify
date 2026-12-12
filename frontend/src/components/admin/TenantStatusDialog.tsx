import { useState } from 'react'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import { ModalMessage } from '../ui/ModalStage.tsx'
import Textarea from '../ui/Textarea.tsx'
import { useToast } from '../ui/Toast.tsx'
import { useSetTenantStatus } from '../../hooks/useAdmin.ts'
import { errorMessage } from '../../lib/errors.ts'
import type { AdminTenant } from '../../types/admin.ts'

type Props = {
  tenant: AdminTenant | null
  onClose: () => void
}

export default function TenantStatusDialog({ tenant, onClose }: Props) {
  const toast = useToast()
  const mutation = useSetTenantStatus()
  const [reason, setReason] = useState('')
  const [touched, setTouched] = useState(false)

  if (!tenant) {
    return null
  }
  const suspend = tenant.status === 'active'
  const reasonTrimmed = reason.trim()
  const reasonValid = reasonTrimmed.length >= 10 && reasonTrimmed.length <= 500

  function submit() {
    setTouched(true)
    if (!reasonValid || !tenant) {
      return
    }
    mutation.mutate(
      { id: tenant.id, status: suspend ? 'suspended' : 'active', reason: reasonTrimmed },
      {
        onSuccess: () => {
          toast.push({
            title: suspend ? 'Ditangguhkan' : 'Diaktifkan',
            message: `Tenant “${tenant.name}” ${suspend ? 'ditangguhkan' : 'diaktifkan'}.`,
            tone: 'success',
          })
          setReason('')
          setTouched(false)
          onClose()
        },
        onError: (err) =>
          toast.push({ title: 'Gagal', message: errorMessage(err), tone: 'error' }),
      },
    )
  }

  return (
    <Dialog open title={suspend ? 'Tangguhkan?' : 'Aktifkan?'} onClose={onClose}>
      <div className="space-y-4">
        <ModalMessage
          detail={
            suspend
              ? `Tenant “${tenant.name}” berhenti mengirim dan sesinya ditolak.`
              : `Tenant “${tenant.name}” aktif lagi.`
          }
        />
        <Textarea
          label="Alasan"
          value={reason}
          onChange={(event) => setReason(event.target.value)}
          placeholder="Alasan (10–500 karakter)…"
          rows={4}
          error={touched && !reasonValid ? 'Alasan 10–500 karakter.' : undefined}
          hint="Wajib diisi. Dicatat di audit."
        />
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose} disabled={mutation.isPending}>
            Batal
          </Button>
          <Button
            variant={suspend ? 'destructive' : 'primary'}
            onClick={submit}
            loading={mutation.isPending}
          >
            {suspend ? 'Tangguhkan' : 'Aktifkan'}
          </Button>
        </div>
      </div>
    </Dialog>
  )
}
