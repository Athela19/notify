import { User } from 'lucide-react'
import { useEffect, useState } from 'react'
import { cn } from '../../lib/cn.ts'
import { initials } from '../../lib/initials.ts'

type Props = {
  name: string
  src?: string | null
  className?: string
}

const palette = [
  'bg-brand-100 text-brand-800',
  'bg-success-bg text-success',
  'bg-warning-bg text-warning',
  'bg-danger-bg text-danger',
  'bg-info-bg text-info',
  'bg-neutral-100 text-neutral-600',
  'bg-brand-50 text-brand-700',
  'bg-neutral-200 text-neutral-700',
]

function hash(value: string): number {
  let result = 0
  for (let i = 0; i < value.length; i += 1) {
    result = (result * 31 + value.charCodeAt(i)) | 0
  }
  return Math.abs(result)
}

export default function Avatar({ name, src, className }: Props) {
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    setFailed(false)
  }, [src])

  const base = cn(
    'flex h-10 w-10 shrink-0 items-center justify-center rounded-full text-xs font-semibold uppercase',
    className,
  )

  if (src && !failed) {
    return (
      <img
        src={src}
        alt=""
        loading="lazy"
        draggable={false}
        referrerPolicy="no-referrer"
        onError={() => setFailed(true)}
        className={cn(base, 'object-cover')}
      />
    )
  }

  const label = name.trim()
  const hasLetters = /[a-zA-Z]/.test(label)
  const color = palette[hash(label || '?') % palette.length]

  return (
    <span aria-hidden="true" className={cn(base, color)}>
      {hasLetters ? initials(label) : <User className="h-5 w-5" strokeWidth={1.75} />}
    </span>
  )
}
