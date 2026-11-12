import { AlertCircle, CheckCircle2, Info, Loader2 } from 'lucide-react'
import Button from './Button.tsx'
import Dialog from './Dialog.tsx'
import { ModalMessage, ModalStage } from './ModalStage.tsx'

type Tone = 'success' | 'error' | 'info'

type Props = {
  open: boolean
  title: string
  message: string
  tone?: Tone
  confirmLabel?: string
  loading?: boolean
  onClose: () => void
}

const icons = {
  success: CheckCircle2,
  error: AlertCircle,
  info: Info,
}

export default function FeedbackDialog({
  open,
  title,
  message,
  tone = 'info',
  confirmLabel = 'Mengerti',
  loading = false,
  onClose,
}: Props) {
  const Icon = icons[tone]
  const header =
    tone === 'success' ? 'Berhasil' : tone === 'error' ? 'Gagal' : 'Informasi'

  return (
    <Dialog open={open} title={header} onClose={onClose}>
      <div className="space-y-4">
        <ModalStage>
          {loading ? (
            <Loader2 className="h-8 w-8 animate-spin text-brand-500" aria-hidden="true" />
          ) : (
            <Icon
              className={
                tone === 'success'
                  ? 'h-8 w-8 text-success'
                  : tone === 'error'
                    ? 'h-8 w-8 text-danger'
                    : 'h-8 w-8 text-info'
              }
              strokeWidth={1.75}
              aria-hidden="true"
            />
          )}
        </ModalStage>

        <ModalMessage
          title={title}
          detail={message}
          tone={tone === 'error' ? 'error' : tone === 'success' ? 'success' : 'neutral'}
        />

        {!loading && (
          <div className="flex justify-end">
            <Button
              type="button"
              variant={tone === 'error' ? 'destructive' : 'primary'}
              onClick={onClose}
            >
              {confirmLabel}
            </Button>
          </div>
        )}
      </div>
    </Dialog>
  )
}
