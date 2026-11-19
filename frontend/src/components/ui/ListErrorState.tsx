import { AlertCircle } from 'lucide-react'
import Button from './Button.tsx'
import EmptyState from './EmptyState.tsx'

type Props = {
  message?: string
  onRetry?: () => void
  className?: string
}

export default function ListErrorState({
  message = 'Data gagal dimuat. Periksa koneksi Anda, lalu coba lagi.',
  onRetry,
  className = 'h-full',
}: Props) {
  return (
    <EmptyState
      icon={AlertCircle}
      title="Gagal memuat data"
      description={message}
      action={
        onRetry ? (
          <Button size="sm" variant="outline" onClick={onRetry}>
            Coba lagi
          </Button>
        ) : undefined
      }
      className={className}
    />
  )
}
