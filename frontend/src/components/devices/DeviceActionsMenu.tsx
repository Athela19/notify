import { MoreVertical } from 'lucide-react'
import { useEffect, useId, useRef, useState } from 'react'
import { cn } from '../../lib/cn.ts'
import type { Device } from '../../types/device.ts'

type Props = {
  device: Device
  onConnect: (device: Device) => void
  onDelete: (device: Device) => void
  align?: 'left' | 'right'
}

function canConnect(status: Device['status']): boolean {
  return status !== 'connected' && status !== 'suspended'
}

export default function DeviceActionsMenu({ device, onConnect, onDelete, align = 'right' }: Props) {
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)
  const menuId = useId()
  const connectEnabled = canConnect(device.status)

  useEffect(() => {
    if (!open) {
      return
    }
    const onPointer = (event: MouseEvent) => {
      if (!root.current?.contains(event.target as Node)) {
        setOpen(false)
      }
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
    <div ref={root} className="relative inline-flex">
      <button
        type="button"
        aria-label={`Aksi untuk ${device.name}`}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        onClick={() => setOpen((value) => !value)}
        className={cn(
          'inline-flex h-8 w-8 items-center justify-center rounded-md text-neutral-500 transition duration-hover',
          'hover:bg-neutral-100 hover:text-neutral-800',
          'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500',
        )}
      >
        <MoreVertical className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
      </button>

      {open && (
        <div
          id={menuId}
          role="menu"
          className={cn(
            'absolute z-50 mt-1 w-44 overflow-hidden rounded-md border border-neutral-200 bg-white py-1 shadow-md',
            align === 'right' ? 'right-0' : 'left-0',
          )}
        >
          <button
            role="menuitem"
            type="button"
            disabled={!connectEnabled}
            aria-disabled={!connectEnabled}
            title={connectEnabled ? undefined : 'Device sudah terhubung atau ditangguhkan'}
            onClick={() => {
              if (!connectEnabled) {
                return
              }
              setOpen(false)
              onConnect(device)
            }}
            className={cn(
              'flex h-10 w-full items-center px-3 text-sm',
              connectEnabled
                ? 'text-neutral-800 hover:bg-neutral-50 focus-visible:bg-neutral-50 focus-visible:outline-none'
                : 'cursor-not-allowed text-neutral-400',
            )}
          >
            Connect
          </button>
          <button
            role="menuitem"
            type="button"
            onClick={() => {
              setOpen(false)
              onDelete(device)
            }}
            className="flex h-10 w-full items-center px-3 text-sm text-danger hover:bg-danger-bg focus-visible:bg-danger-bg focus-visible:outline-none"
          >
            Hapus
          </button>
        </div>
      )}
    </div>
  )
}
