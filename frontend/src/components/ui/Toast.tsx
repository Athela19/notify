import { AlertCircle, CheckCircle2, Info, X } from 'lucide-react'
import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from 'react'
import { cn } from '../../lib/cn.ts'
import IconButton from './IconButton.tsx'

export type ToastTone = 'success' | 'error' | 'info' | 'warning'

type ToastItem = {
  id: number
  title: string
  message?: string
  tone: ToastTone
}

type ToastInput = {
  title: string
  message?: string
  tone?: ToastTone
  durationMs?: number
}

type ToastContextValue = {
  push: (toast: ToastInput) => void
}

const ToastContext = createContext<ToastContextValue | null>(null)

const icons = {
  success: CheckCircle2,
  error: AlertCircle,
  info: Info,
  warning: AlertCircle,
}

let nextId = 1

export function ToastProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<ToastItem[]>([])

  const dismiss = useCallback((id: number) => {
    setItems((prev) => prev.filter((item) => item.id !== id))
  }, [])

  const push = useCallback(
    (toast: ToastInput) => {
      const id = nextId++
      const item: ToastItem = {
        id,
        title: toast.title,
        message: toast.message,
        tone: toast.tone ?? 'info',
      }
      setItems((prev) => [...prev.slice(-4), item])
      const duration = toast.durationMs ?? (toast.tone === 'error' ? 6000 : 3500)
      window.setTimeout(() => dismiss(id), duration)
    },
    [dismiss],
  )

  const value = useMemo(() => ({ push }), [push])

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div
        className="pointer-events-none fixed right-4 top-4 z-[80] flex w-[calc(100%_-_2rem)] max-w-[22.5rem] flex-col gap-2 sm:bottom-4 sm:top-auto"
        aria-live="polite"
      >
        {items.map((item) => {
          const Icon = icons[item.tone]
          return (
            <div
              key={item.id}
              className={cn(
                'pointer-events-auto flex gap-3 rounded-[0.75rem] border bg-white p-3 shadow-md',
                item.tone === 'success' && 'border-success/20',
                item.tone === 'error' && 'border-danger/20',
                item.tone === 'warning' && 'border-warning/20',
                item.tone === 'info' && 'border-neutral-200',
              )}
              role="status"
            >
              <Icon
                className={cn(
                  'mt-0.5 h-5 w-5 shrink-0',
                  item.tone === 'success' && 'text-success',
                  item.tone === 'error' && 'text-danger',
                  item.tone === 'warning' && 'text-warning',
                  item.tone === 'info' && 'text-info',
                )}
                strokeWidth={1.75}
                aria-hidden="true"
              />
              <div className="min-w-0 flex-1">
                <p className="text-[0.8125rem] font-semibold text-neutral-900">{item.title}</p>
                {item.message ? (
                  <p className="mt-0.5 text-[0.75rem] leading-5 text-neutral-500">{item.message}</p>
                ) : null}
              </div>
              <IconButton
                label="Tutup notifikasi"
                variant="ghost"
                size="none"
                onClick={() => dismiss(item.id)}
                className="rounded p-0.5 text-neutral-400 hover:text-neutral-700"
              >
                <X className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
              </IconButton>
            </div>
          )
        })}
      </div>
    </ToastContext.Provider>
  )
}

export function useToast() {
  const ctx = useContext(ToastContext)
  if (!ctx) {
    throw new Error('useToast harus dipakai di dalam ToastProvider')
  }
  return ctx
}
