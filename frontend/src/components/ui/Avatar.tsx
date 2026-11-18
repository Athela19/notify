import { User } from 'lucide-react'
import { useEffect, useState } from 'react'
import { cn } from '../../lib/cn.ts'
import { initials } from '../../lib/initials.ts'

type Props = {
  name: string
  src?: string | null
  className?: string
}

const palette: Array<{ bg: string; fg: string }> = [
  { bg: '#DBEAFE', fg: '#1E40AF' },
  { bg: '#DCFCE7', fg: '#166534' },
  { bg: '#FEF3C7', fg: '#92400E' },
  { bg: '#FEE2E2', fg: '#991B1B' },
  { bg: '#EDE9FE', fg: '#5B21B6' },
  { bg: '#CFFAFE', fg: '#155E75' },
  { bg: '#FFE4E6', fg: '#9F1239' },
  { bg: '#ECFCCB', fg: '#3F6212' },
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
  const colors = palette[hash(label || '?') % palette.length]

  return (
    <span aria-hidden="true" className={base} style={{ backgroundColor: colors.bg, color: colors.fg }}>
      {hasLetters ? initials(label) : <User className="h-5 w-5" strokeWidth={1.75} />}
    </span>
  )
}
