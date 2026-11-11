import { Loader2 } from 'lucide-react'

type Props = {
  label?: string
}

export default function PageLoader({ label = 'Memuat' }: Props) {
  return (
    <div role="status" aria-live="polite" className="flex min-h-[240px] items-center justify-center">
      <Loader2 className="h-6 w-6 animate-spin text-brand-500" aria-hidden="true" />
      <span className="sr-only">{label}</span>
    </div>
  )
}
