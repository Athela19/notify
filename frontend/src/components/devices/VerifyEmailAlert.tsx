import { MailWarning } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import { ModalMessage, ModalStage } from '../ui/ModalStage.tsx'

type Props = {
  open: boolean
  email?: string
  message?: string
  onClose: () => void
}

export default function VerifyEmailAlert({
  open,
  email,
  message = 'Verifikasi email dulu ya sebelum menambah perangkat.',
  onClose,
}: Props) {
  const navigate = useNavigate()

  function goVerify() {
    onClose()
    navigate(email ? `/verify-email?email=${encodeURIComponent(email)}` : '/verify-email')
  }

  return (
    <Dialog open={open} onClose={onClose} title="Email belum diverifikasi">
      <div className="space-y-4">
        <ModalStage>
          <MailWarning className="h-8 w-8 text-warning" strokeWidth={1.75} aria-hidden="true" />
        </ModalStage>

        <ModalMessage detail={message} />

        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" onClick={onClose}>
            Nanti saja
          </Button>
          <Button type="button" onClick={goVerify}>
            Verifikasi sekarang
          </Button>
        </div>
      </div>
    </Dialog>
  )
}
