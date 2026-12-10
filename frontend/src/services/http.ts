export const API_BASE = (import.meta.env.VITE_API_URL ?? '/api/v1').replace(/\/$/, '')

type FieldDetail = { field?: string; message?: string }

type ErrorEnvelope = {
  error?: {
    code?: string
    message?: string
    details?: FieldDetail[]
  }
}

type SuccessEnvelope<T, M = unknown> = {
  data: T
  meta?: M
}

export class ApiError extends Error {
  code: string
  status: number
  fields: Record<string, string>
  retryAfter?: number

  constructor(
    message: string,
    code: string,
    status: number,
    fields: Record<string, string> = {},
    retryAfter?: number,
  ) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
    this.fields = fields
    this.retryAfter = retryAfter
  }
}

function formatRetryAfter(seconds: number): string {
  if (seconds < 60) return `${seconds} detik`
  return `${Math.ceil(seconds / 60)} menit`
}

type Options = {
  method?: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE'
  body?: unknown
  formData?: FormData
  headers?: Record<string, string>
  retry?: boolean
}

let refreshing: Promise<boolean> | null = null

function csrfToken(): string {
  const match = document.cookie.match(/(?:^|;\s*)notify_csrf=([^;]*)/)
  return match ? decodeURIComponent(match[1]) : ''
}

async function refreshSession(): Promise<boolean> {
  if (!refreshing) {
    refreshing = fetch(`${API_BASE}/auth/refresh`, {
      method: 'POST',
      credentials: 'include',
      headers: { Accept: 'application/json' },
    })
      .then((res) => res.ok)
      .catch(() => false)
      .finally(() => {
        refreshing = null
      })
  }
  return refreshing
}

function toApiError(status: number, payload: unknown, headers?: Headers): ApiError {
  const envelope = payload as ErrorEnvelope | null
  const fields: Record<string, string> = {}
  for (const detail of envelope?.error?.details ?? []) {
    if (detail.field && detail.message) {
      fields[detail.field] = detail.message
    }
  }
  if (status === 413) {
    return new ApiError(
      'File terlalu besar. Maksimal total unggahan sekitar 20 MB.',
      'PAYLOAD_TOO_LARGE',
      status,
      fields,
    )
  }
  const retryRaw = Number(headers?.get('Retry-After'))
  const retryAfter = status === 429 && Number.isFinite(retryRaw) && retryRaw > 0 ? retryRaw : undefined
  let message = envelope?.error?.message ?? `Permintaan gagal (${status}).`
  if (retryAfter) {
    message = `${message} Coba lagi dalam ${formatRetryAfter(retryAfter)}.`
  }
  return new ApiError(message, envelope?.error?.code ?? 'UNKNOWN', status, fields, retryAfter)
}

export async function apiRequest<T>(path: string, options: Options = {}): Promise<T> {
  const method = options.method ?? 'GET'
  const headers: Record<string, string> = { Accept: 'application/json', ...options.headers }
  if (options.body !== undefined && !options.formData) {
    headers['Content-Type'] = 'application/json'
  }
  if (method !== 'GET') {
    const token = csrfToken()
    if (token) {
      headers['X-CSRF-Token'] = token
    }
  }

  let body: BodyInit | undefined
  if (options.formData) {
    body = options.formData
  } else if (options.body !== undefined) {
    body = JSON.stringify(options.body)
  }

  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers,
    credentials: 'include',
    body,
  })

  if (res.status === 401 && options.retry !== false && !path.startsWith('/auth/refresh')) {
    if (await refreshSession()) {
      return apiRequest<T>(path, { ...options, retry: false })
    }
  }

  if (res.status === 204) {
    return undefined as T
  }

  const payload = await res.json().catch(() => null)
  if (!res.ok) {
    throw toApiError(res.status, payload, res.headers)
  }
  return (payload as SuccessEnvelope<T>).data
}

export async function apiRequestWithMeta<T, M = unknown>(
  path: string,
  options: Options = {},
): Promise<{ data: T; meta: M | null }> {
  const method = options.method ?? 'GET'
  const headers: Record<string, string> = { Accept: 'application/json', ...options.headers }
  if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json'
  }
  if (method !== 'GET') {
    const token = csrfToken()
    if (token) {
      headers['X-CSRF-Token'] = token
    }
  }

  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers,
    credentials: 'include',
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  })

  if (res.status === 401 && options.retry !== false && !path.startsWith('/auth/refresh')) {
    if (await refreshSession()) {
      return apiRequestWithMeta<T, M>(path, { ...options, retry: false })
    }
  }

  if (res.status === 204) {
    return { data: undefined as T, meta: null }
  }

  const payload = await res.json().catch(() => null)
  if (!res.ok) {
    throw toApiError(res.status, payload, res.headers)
  }
  const envelope = payload as SuccessEnvelope<T, M>
  return { data: envelope.data, meta: envelope.meta ?? null }
}
