import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
import type { KeyboardEvent as ReactKeyboardEvent, MouseEventHandler, ReactNode, Ref } from 'react'
import { createPortal } from 'react-dom'
import { cn } from '../../lib/cn.ts'

export type DropdownTriggerProps = {
  ref: Ref<HTMLButtonElement>
  'aria-haspopup': 'menu'
  'aria-expanded': boolean
  'aria-controls': string
  onClick: MouseEventHandler<HTMLButtonElement>
  open: boolean
}

type Props = {
  trigger: (props: DropdownTriggerProps) => ReactNode
  children: ReactNode | ((close: () => void) => ReactNode)
  align?: 'left' | 'right'
  label?: string
  menuClassName?: string
}

type Coords = {
  top: number
  left?: number
  right?: number
}

export default function DropdownMenu({
  trigger,
  children,
  align = 'right',
  label,
  menuClassName,
}: Props) {
  const [open, setOpen] = useState(false)
  const [coords, setCoords] = useState<Coords | null>(null)
  const root = useRef<HTMLDivElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const menuId = useId()
  const focusedOpen = useRef(false)

  const getItems = () =>
    Array.from(menuRef.current?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? []).filter(
      (item) => !item.hasAttribute('disabled') && item.getAttribute('aria-disabled') !== 'true',
    )

  const close = () => {
    const restoreFocus = menuRef.current?.contains(document.activeElement) ?? false
    setOpen(false)
    if (restoreFocus) {
      buttonRef.current?.focus()
    }
  }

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
      focusedOpen.current = false
      return
    }
    if (!coords || focusedOpen.current) {
      return
    }
    getItems()[0]?.focus()
    focusedOpen.current = true
  }, [open, coords])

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
        close()
      }
    }
    document.addEventListener('mousedown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  const onMenuKeyDown = (event: ReactKeyboardEvent<HTMLDivElement>) => {
    const items = getItems()
    if (items.length === 0) {
      return
    }
    const currentIndex = items.indexOf(document.activeElement as HTMLElement)
    let next: HTMLElement | undefined
    if (event.key === 'ArrowDown') {
      next = items[currentIndex < 0 ? 0 : (currentIndex + 1) % items.length]
    } else if (event.key === 'ArrowUp') {
      next = items[currentIndex <= 0 ? items.length - 1 : currentIndex - 1]
    } else if (event.key === 'Home') {
      next = items[0]
    } else if (event.key === 'End') {
      next = items[items.length - 1]
    } else {
      return
    }
    event.preventDefault()
    next?.focus()
  }

  return (
    <div ref={root} className={cn('relative inline-flex', open && 'z-50')}>
      {trigger({
        ref: buttonRef,
        'aria-haspopup': 'menu',
        'aria-expanded': open,
        'aria-controls': menuId,
        onClick: (event) => {
          event.stopPropagation()
          setOpen((value) => !value)
        },
        open,
      })}

      {open &&
        coords &&
        createPortal(
          <div
            ref={menuRef}
            id={menuId}
            role="menu"
            aria-label={label}
            style={{
              position: 'fixed',
              top: coords.top,
              left: coords.left,
              right: coords.right,
            }}
            onClick={close}
            onKeyDown={onMenuKeyDown}
            className={cn(
              'z-[60] w-44 overflow-hidden rounded-lg border border-neutral-200 bg-white shadow-dropdown',
              menuClassName,
            )}
          >
            {typeof children === 'function' ? children(close) : children}
          </div>,
          document.body,
        )}
    </div>
  )
}
