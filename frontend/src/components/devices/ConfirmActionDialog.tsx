import { Loader2 } from 'lucide-react'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import { ModalMessage, ModalStage } from '../ui/ModalStage.tsx'

type Props = {
  open: boolean
  title: string
  description: string
  confirmLabel: string
  loading?: boolean
  error?: string | null
  destructive?: boolean
  onConfirm: () => void
  onClose: () => void
}

export default function ConfirmActionDialog({
  open,
  title,
  description,
  confirmLabel,
  loading = false,
  error = null,
  destructive = false,
  onConfirm,
  onClose,
}: Props) {
  return (
    <Dialog open={open} title={title} onClose={onClose}>
      <div className="space-y-4">
        {loading && (
          <ModalStage>
            <Loader2 className="h-8 w-8 animate-spin text-brand-500" aria-hidden="true" />
            <span className="sr-only">Memproses</span>
          </ModalStage>
        )}

        <ModalMessage
          title={error ? 'Gagal memproses.' : undefined}
          detail={error ?? description}
          tone={error ? 'error' : 'neutral'}
        />

        {!loading && (
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={onClose}>
              Batal
            </Button>
            <Button
              type="button"
              variant={destructive ? 'destructive' : 'primary'}
              onClick={onConfirm}
            >
              {error ? 'Coba lagi' : confirmLabel}
            </Button>
          </div>
        )}
      </div>
    </Dialog>
  )
}
