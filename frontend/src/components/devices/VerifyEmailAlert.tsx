import { useNavigate } from 'react-router-dom'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'

type Props = {
  open: boolean
  email?: string
  onClose: () => void
}

export default function VerifyEmailAlert({ open, email, onClose }: Props) {
  const navigate = useNavigate()

  function goVerify() {
    onClose()
    navigate(email ? `/verify-email?email=${encodeURIComponent(email)}` : '/verify-email')
  }

  return (
    <Dialog
      open={open}
      onClose={onClose}
      title="Email belum diverifikasi"
      description="Verifikasi email terlebih dahulu sebelum menambah device."
    >
      <div className="flex justify-end gap-2">
        <Button type="button" variant="outline" onClick={onClose}>
          Tutup
        </Button>
        <Button type="button" onClick={goVerify}>
          Verifikasi email
        </Button>
      </div>
    </Dialog>
  )
}
