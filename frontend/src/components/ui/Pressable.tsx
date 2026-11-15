import type { HTMLAttributes, KeyboardEvent, MouseEvent } from 'react'
import { cn } from '../../lib/cn.ts'

type Props = Omit<HTMLAttributes<HTMLDivElement>, 'onClick' | 'onKeyDown' | 'role' | 'tabIndex'> & {
  onPress: () => void
  ignoreSelector?: string
  disabled?: boolean
}

export default function Pressable({
  onPress,
  ignoreSelector = 'audio, video, a, button',
  disabled = false,
  className,
  children,
  ...rest
}: Props) {
  const handleClick = (event: MouseEvent<HTMLDivElement>) => {
    if (disabled) {
      return
    }
    const target = event.target as HTMLElement
    if (ignoreSelector && target.closest(ignoreSelector)) {
      return
    }
    onPress()
  }

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (disabled) {
      return
    }
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault()
      onPress()
    }
  }

  return (
    <div
      role="button"
      tabIndex={disabled ? -1 : 0}
      aria-disabled={disabled || undefined}
      onClick={handleClick}
      onKeyDown={handleKeyDown}
      className={cn(
        'cursor-pointer transition duration-hover',
        'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500',
        disabled && 'cursor-not-allowed opacity-60',
        className,
      )}
      {...rest}
    >
      {children}
    </div>
  )
}
