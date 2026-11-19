import { MoreVertical } from 'lucide-react'
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { cn } from '../../lib/cn.ts'
import type { Message } from '../../types/message.ts'
import IconButton from '../ui/IconButton.tsx'
import MenuItem from '../ui/MenuItem.tsx'

type Props = {
  message: Message
  onDetail: (message: Message) => void
  onResend: (message: Message) => void
  onHide: (message: Message) => void
  align?: 'left' | 'right'
}

type Item = {
  label: string
  onClick: () => void
  danger?: boolean
}

type Coords = {
  top: number
  left?: number
  right?: number
}

export default function MessageActionsMenu({
  message,
  onDetail,
  onResend,
  onHide,
  align = 'right',
}: Props) {
  const [open, setOpen] = useState(false)
  const [coords, setCoords] = useState<Coords | null>(null)
  const root = useRef<HTMLDivElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const menuId = useId()

  const items: Item[] = [{ label: 'Lihat detail', onClick: () => onDetail(message) }]
  if (message.direction === 'outbound' && message.status === 'failed') {
    items.push({ label: 'Kirim ulang', onClick: () => onResend(message) })
  }
  items.push({ label: 'Hapus', onClick: () => onHide(message), danger: true })

  useLayoutEffect(() => {
    if (!open || !buttonRef.current) {
      setCoords(null)
      return
    }

    const update = () => {
      const rect = buttonRef.current?.getBoundingClientRect()
      if (!rect) {
        return
      }
      const next: Coords = { top: rect.bottom + 4 }
      if (align === 'right') {
        next.right = window.innerWidth - rect.right
      } else {
        next.left = rect.left
      }
      setCoords(next)
    }

    update()
    window.addEventListener('resize', update)
    window.addEventListener('scroll', update, true)
    return () => {
      window.removeEventListener('resize', update)
      window.removeEventListener('scroll', update, true)
    }
  }, [open, align])

  useEffect(() => {
    if (!open) {
      return
    }
    const onPointer = (event: MouseEvent) => {
      const target = event.target as Node
      if (root.current?.contains(target) || menuRef.current?.contains(target)) {
        return
      }
      setOpen(false)
    }
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setOpen(false)
      }
    }
    document.addEventListener('mousedown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  return (
    <div ref={root} className={cn('relative inline-flex', open && 'z-50')}>
      <IconButton
        ref={buttonRef}
        label={`Aksi untuk pesan ${message.to ?? ''}`}
        variant="ghost"
        size="sm"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        onClick={(event) => {
          event.stopPropagation()
          setOpen((value) => !value)
        }}
        className={cn(open && 'bg-neutral-100 text-neutral-800')}
      >
        <MoreVertical className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
      </IconButton>

      {open &&
        coords &&
        createPortal(
          <div
            ref={menuRef}
            id={menuId}
            role="menu"
            style={{
              position: 'fixed',
              top: coords.top,
              left: coords.left,
              right: coords.right,
            }}
            className="z-[60] w-44 overflow-hidden rounded-lg border border-neutral-200 bg-white shadow-dropdown"
          >
            {items.map((entry) => (
              <MenuItem
                key={entry.label}
                role="menuitem"
                danger={entry.danger}
                onClick={(event) => {
                  event.stopPropagation()
                  setOpen(false)
                  entry.onClick()
                }}
              >
                {entry.label}
              </MenuItem>
            ))}
          </div>,
          document.body,
        )}
    </div>
  )
}
