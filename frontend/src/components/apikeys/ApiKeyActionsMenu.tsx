import { MoreVertical } from 'lucide-react'
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { cn } from '../../lib/cn.ts'
import type { ApiKey } from '../../types/apikey.ts'
import IconButton from '../ui/IconButton.tsx'
import MenuItem from '../ui/MenuItem.tsx'

type Props = {
  apiKey: ApiKey
  onRevoke: (apiKey: ApiKey) => void
  align?: 'left' | 'right'
}

type Coords = {
  top: number
  left?: number
  right?: number
}

export default function ApiKeyActionsMenu({ apiKey, onRevoke, align = 'right' }: Props) {
  const [open, setOpen] = useState(false)
  const [coords, setCoords] = useState<Coords | null>(null)
  const root = useRef<HTMLDivElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const menuId = useId()
  const revocable = apiKey.status === 'active'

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
        label={`Aksi untuk kunci API ${apiKey.name}`}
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
            aria-label={`Aksi untuk kunci API ${apiKey.name}`}
            style={{
              position: 'fixed',
              top: coords.top,
              left: coords.left,
              right: coords.right,
            }}
            className="z-[60] w-44 overflow-hidden rounded-lg border border-neutral-200 bg-white shadow-dropdown"
          >
            {revocable ? (
              <MenuItem
                role="menuitem"
                danger
                onClick={(event) => {
                  event.stopPropagation()
                  setOpen(false)
                  onRevoke(apiKey)
                }}
              >
                Cabut key
              </MenuItem>
            ) : (
              <span
                role="menuitem"
                aria-disabled="true"
                className="flex h-10 w-full cursor-default items-center px-3 text-left text-sm text-neutral-400"
              >
                Key sudah dicabut
              </span>
            )}
          </div>,
          document.body,
        )}
    </div>
  )
}
