const formatters = new Map<string, Intl.DateTimeFormat>()

function formatter(timeZone?: string): Intl.DateTimeFormat {
  const key = timeZone ?? ''
  let value = formatters.get(key)
  if (!value) {
    try {
      value = new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'short',
        ...(timeZone ? { timeZone } : {}),
      })
    } catch {
      value = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' })
    }
    formatters.set(key, value)
  }
  return value
}

export function formatDateTime(value: string | null | undefined, timeZone?: string): string {
  if (!value) {
    return '—'
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return '—'
  }
  return formatter(timeZone).format(date)
}

const dayKeyFormatters = new Map<string, Intl.DateTimeFormat>()
const clockFormatters = new Map<string, Intl.DateTimeFormat>()

function partFormatter(map: Map<string, Intl.DateTimeFormat>, timeZone: string | undefined, options: Intl.DateTimeFormatOptions): Intl.DateTimeFormat {
  const key = timeZone ?? ''
  let value = map.get(key)
  if (!value) {
    try {
      value = new Intl.DateTimeFormat('id-ID', { ...options, ...(timeZone ? { timeZone } : {}) })
    } catch {
      value = new Intl.DateTimeFormat('id-ID', options)
    }
    map.set(key, value)
  }
  return value
}

function dayKey(date: Date, timeZone?: string): string {
  const parts = partFormatter(dayKeyFormatters, timeZone, {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(date)
  const get = (type: string) => parts.find((part) => part.type === type)?.value ?? '00'
  return `${get('year')}-${get('month')}-${get('day')}`
}

export function formatListTime(value: string | null | undefined, timeZone?: string): string {
  if (!value) {
    return ''
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  const today = dayKey(new Date(), timeZone)
  const target = dayKey(date, timeZone)
  if (today === target) {
    return partFormatter(clockFormatters, timeZone, {
      hour: '2-digit',
      minute: '2-digit',
      hour12: false,
    }).format(date)
  }
  const [ty, tm, td] = today.split('-').map(Number)
  const [yy, mm, dd] = target.split('-').map(Number)
  const diffDays = Math.round((Date.UTC(ty, tm - 1, td) - Date.UTC(yy, mm - 1, dd)) / 86_400_000)
  if (diffDays === 1) {
    return 'Kemarin'
  }
  if (diffDays < 7) {
    return `${diffDays} hari lalu`
  }
  if (diffDays < 30) {
    return `${Math.floor(diffDays / 7)} minggu lalu`
  }
  if (diffDays < 365) {
    return `${Math.floor(diffDays / 30)} bulan lalu`
  }
  return `${Math.floor(diffDays / 365)} tahun lalu`
}
