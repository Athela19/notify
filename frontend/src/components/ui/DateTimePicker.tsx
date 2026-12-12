import { Calendar, ChevronLeft, ChevronRight } from 'lucide-react'
import { useEffect, useId, useRef, useState } from 'react'
import { cn } from '../../lib/cn.ts'
import Button from './Button.tsx'
import IconButton from './IconButton.tsx'
import Select from './Select.tsx'

type Props = {
  label: string
  value: string
  onChange: (value: string) => void
  error?: string
  hint?: string
  timeZone?: string
  id?: string
}

const monthNames = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
]

const weekdayNames = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min']

function pad(n: number): string {
  return String(n).padStart(2, '0')
}

function partsOf(value: string): { y: number; m: number; d: number; hh: number; mm: number } | null {
  const match = value.match(/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})/)
  if (!match) {
    return null
  }
  return { y: Number(match[1]), m: Number(match[2]), d: Number(match[3]), hh: Number(match[4]), mm: Number(match[5]) }
}

function nowIn(timeZone?: string): { y: number; m: number; d: number } {
  const parts = new Intl.DateTimeFormat('en-CA', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(new Date())
  const get = (type: string) => Number(parts.find((part) => part.type === type)?.value ?? 0)
  return { y: get('year'), m: get('month'), d: get('day') }
}

function displayValue(value: string): string {
  const parsed = partsOf(value)
  if (!parsed) {
    return ''
  }
  const date = new Date(Date.UTC(parsed.y, parsed.m - 1, parsed.d, parsed.hh, parsed.mm))
  return new Intl.DateTimeFormat('id-ID', {
    timeZone: 'UTC',
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

export default function DateTimePicker({ label, value, onChange, error, hint, timeZone, id }: Props) {
  const autoId = useId()
  const inputId = id ?? autoId
  const messageId = `${inputId}-message`
  const message = error ?? hint
  const wrapRef = useRef<HTMLDivElement>(null)
  const today = nowIn(timeZone)
  const selected = partsOf(value)
  const [open, setOpen] = useState(false)
  const [view, setView] = useState(() => {
    const base = selected ?? { y: today.y, m: today.m, d: today.d, hh: 9, mm: 0 }
    return { y: base.y, m: base.m }
  })

  useEffect(() => {
    if (!open) {
      return
    }
    function onPointerDown(event: MouseEvent) {
      if (wrapRef.current && !wrapRef.current.contains(event.target as Node)) {
        setOpen(false)
      }
    }
    function onKey(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setOpen(false)
      }
    }
    document.addEventListener('mousedown', onPointerDown)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointerDown)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  const time = selected ?? { y: today.y, m: today.m, d: today.d, hh: 9, mm: 0 }

  function emit(y: number, m: number, d: number, hh: number, mm: number) {
    onChange(`${y}-${pad(m)}-${pad(d)}T${pad(hh)}:${pad(mm)}`)
  }

  function moveMonth(delta: number) {
    setView((prev) => {
      const date = new Date(Date.UTC(prev.y, prev.m - 1 + delta, 1))
      return { y: date.getUTCFullYear(), m: date.getUTCMonth() + 1 }
    })
  }

  const atCurrentMonth = view.y === today.y && view.m === today.m
  const firstWeekday = (new Date(Date.UTC(view.y, view.m - 1, 1)).getUTCDay() + 6) % 7
  const daysInMonth = new Date(Date.UTC(view.y, view.m, 0)).getUTCDate()
  const cells: (number | null)[] = [
    ...Array.from({ length: firstWeekday }, () => null),
    ...Array.from({ length: daysInMonth }, (_, i) => i + 1),
  ]

  return (
    <div className="space-y-1.5">
      <label htmlFor={inputId} className="block text-sm font-medium text-neutral-700">
        {label}
      </label>
      <div ref={wrapRef} className="relative">
        <button
          id={inputId}
          type="button"
          onClick={() => {
            const base = selected ?? today
            setView({ y: 'y' in base ? base.y : today.y, m: 'm' in base ? base.m : today.m })
            setOpen((prev) => !prev)
          }}
          aria-haspopup="dialog"
          aria-expanded={open}
          aria-invalid={error ? true : undefined}
          aria-describedby={message ? messageId : undefined}
          className={cn(
            'flex h-10 w-full items-center justify-between rounded-md border bg-white px-3 text-sm transition duration-hover focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100',
            error
              ? 'border-danger focus:border-danger focus:ring-danger-bg'
              : 'border-neutral-200 hover:border-neutral-300',
            open && !error && 'border-brand-500 ring-2 ring-brand-100',
            selected ? 'text-neutral-900' : 'text-neutral-400',
          )}
        >
          <span className="truncate">{selected ? displayValue(value) : 'Pilih tanggal dan waktu'}</span>
          <Calendar className="h-4 w-4 shrink-0 text-neutral-400" strokeWidth={1.75} aria-hidden="true" />
        </button>

        {open && (
          <div
            role="dialog"
            aria-label={label}
            className="absolute left-0 top-full z-30 mt-2 w-[19rem] max-w-[calc(100vw-2rem)] rounded-lg border border-neutral-200 bg-white p-4 shadow-dropdown"
          >
            <div className="mb-2 flex items-center justify-between">
              <IconButton
                label="Bulan sebelumnya"
                variant="ghost"
                size="sm"
                disabled={atCurrentMonth}
                onClick={() => moveMonth(-1)}
              >
                <ChevronLeft className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
              </IconButton>
              <p className="text-sm font-semibold text-neutral-900">
                {monthNames[view.m - 1]} {view.y}
              </p>
              <IconButton label="Bulan berikutnya" variant="ghost" size="sm" onClick={() => moveMonth(1)}>
                <ChevronRight className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
              </IconButton>
            </div>

            <div className="grid grid-cols-7 gap-1 text-center">
              {weekdayNames.map((name) => (
                <span key={name} className="py-2 text-xs font-semibold text-neutral-500">
                  {name}
                </span>
              ))}
              {cells.map((day, index) => {
                if (day == null) {
                  return <span key={index} />
                }
                const isPast =
                  view.y < today.y ||
                  (view.y === today.y && view.m < today.m) ||
                  (view.y === today.y && view.m === today.m && day < today.d)
                const isSelected =
                  selected != null && selected.y === view.y && selected.m === view.m && selected.d === day
                const isToday = view.y === today.y && view.m === today.m && day === today.d
                return (
                  <button
                    key={index}
                    type="button"
                    disabled={isPast}
                    onClick={() => emit(view.y, view.m, day, time.hh, time.mm)}
                    className={cn(
                      'flex h-9 items-center justify-center rounded-md text-sm tabular transition duration-hover',
                      isSelected
                        ? 'bg-brand-500 font-semibold text-white hover:bg-brand-600'
                        : 'text-neutral-700 hover:bg-neutral-100 disabled:cursor-not-allowed disabled:text-neutral-300 disabled:hover:bg-transparent',
                      isToday && !isSelected && 'ring-1 ring-inset ring-brand-500/50',
                    )}
                  >
                    {day}
                  </button>
                )
              })}
            </div>

            <div className="mt-4 grid grid-cols-2 gap-2 border-t border-neutral-100 pt-4">
              <Select
                label="Jam"
                value={pad(time.hh)}
                options={Array.from({ length: 24 }, (_, i) => ({ value: pad(i), label: pad(i) }))}
                onValueChange={(value) =>
                  emit(
                    selected?.y ?? today.y,
                    selected?.m ?? today.m,
                    selected?.d ?? today.d,
                    Number(value),
                    time.mm,
                  )
                }
              />
              <Select
                label="Menit"
                value={pad(time.mm)}
                options={Array.from({ length: 60 }, (_, i) => ({ value: pad(i), label: pad(i) }))}
                onValueChange={(value) =>
                  emit(
                    selected?.y ?? today.y,
                    selected?.m ?? today.m,
                    selected?.d ?? today.d,
                    time.hh,
                    Number(value),
                  )
                }
              />
            </div>

            <div className="mt-4 flex items-center justify-between border-t border-neutral-100 pt-4">
              {selected ? (
                <Button type="button" variant="ghost" size="sm" onClick={() => onChange('')}>
                  Hapus
                </Button>
              ) : (
                <span />
              )}
              <Button type="button" size="sm" onClick={() => setOpen(false)}>
                Selesai
              </Button>
            </div>
          </div>
        )}
      </div>
      {message && (
        <p id={messageId} className={cn('text-[0.8125rem]', error ? 'text-danger' : 'text-neutral-500')}>
          {message}
        </p>
      )}
    </div>
  )
}
