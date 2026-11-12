import Button from './Button.tsx'
import Dialog from './Dialog.tsx'

type Tone = 'success' | 'error' | 'info'

type Props = {
  open: boolean
  title: string
  message: string
  tone?: Tone
  confirmLabel?: string
  onClose: () => void
}

export default function FeedbackDialog({
  open,
  title,
  message,
  tone = 'info',
  confirmLabel = 'Mengerti',
  onClose,
}: Props) {
  return (
    <Dialog open={open} title={title} description={message} onClose={onClose}>
      <div className="flex justify-end pt-1">
        <Button type="button" variant={tone === 'error' ? 'destructive' : 'primary'} onClick={onClose}>
          {confirmLabel}
        </Button>
      </div>
    </Dialog>
  )
}
