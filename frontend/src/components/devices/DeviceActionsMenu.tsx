import { MoreVertical } from 'lucide-react'
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { cn } from '../../lib/cn.ts'
import type { Device } from '../../types/device.ts'
import IconButton from '../ui/IconButton.tsx'
import MenuItem from '../ui/MenuItem.tsx'

type Props = {
  device: Device
  onConnect: (device: Device) => void
  onDisconnect: (device: Device) => void
  onLogout: (device: Device) => void
  onDeactivate: (device: Device) => void
  onActivate: (device: Device) => void
  onDelete: (device: Device) => void
  align?: 'left' | 'right'
}

type MenuItem = {
  label: string
  onClick: () => void
  danger?: boolean
}

type MenuCoords = {
  top: number
  left?: number
  right?: number
}

export default function DeviceActionsMenu({
  device,
  onConnect,
  onDisconnect,
  onLogout,
  onDeactivate,
  onActivate,
  onDelete,
  align = 'right',
}: Props) {
  const [open, setOpen] = useState(false)
  const [coords, setCoords] = useState<MenuCoords | null>(null)
  const root = useRef<HTMLDivElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const menuId = useId()
  const status = device.status

  const items: MenuItem[] = []
  if (status !== 'connected' && status !== 'suspended') {
    items.push({ label: 'Connect', onClick: () => onConnect(device) })
  }
  if (status === 'connected') {
    items.push({ label: 'Disconnect', onClick: () => onDisconnect(device) })
  }
  if (status === 'connected' || status === 'disconnected') {
    items.push({ label: 'Nonaktifkan', onClick: () => onDeactivate(device) })
    items.push({ label: 'Logout', onClick: () => onLogout(device) })
  }
  if (status === 'suspended') {
    items.push({ label: 'Aktifkan', onClick: () => onActivate(device) })
  }
  items.push({ label: 'Hapus', onClick: () => onDelete(device), danger: true })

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
      const next: MenuCoords = { top: rect.bottom + 4 }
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
        label={`Aksi untuk ${device.name}`}
        variant="ghost"
        size="sm"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        onClick={() => setOpen((value) => !value)}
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
            className="z-[60] w-44 overflow-hidden rounded-lg border border-neutral-200 bg-white py-1 shadow-dropdown"
          >
            {items.map((entry) => (
              <MenuItem
                key={entry.label}
                role="menuitem"
                onClick={() => {
                  setOpen(false)
                  entry.onClick()
                }}
                danger={entry.danger}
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
