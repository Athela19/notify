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
