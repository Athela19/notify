import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, apiRequest } from './http'

function jsonResponse(status: number, body: unknown, headers: Record<string, string> = {}): Response {
  return new Response(body === null ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json', ...headers },
  })
}

function mockFetch(...responses: Array<Response | (() => Promise<Response>)>) {
  const fn = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => {
    const next = responses.shift()
    if (!next) throw new Error('fetch mock kehabisan respons')
    return typeof next === 'function' ? next() : next
  })
  vi.stubGlobal('fetch', fn)
  return fn
}

describe('apiRequest', () => {
  beforeEach(() => {
    document.cookie = 'notify_csrf=token-csrf-uji; path=/'
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('GET sukses mengembalikan data envelope', async () => {
    const fetchMock = mockFetch(jsonResponse(200, { data: { halo: 'dunia' }, meta: null }))
    const out = await apiRequest<{ halo: string }>('/devices')
    expect(out).toEqual({ halo: 'dunia' })
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(init?.method).toBe('GET')
    expect((init?.headers as Record<string, string>)['X-CSRF-Token']).toBeUndefined()
  })

  it('POST mengirim header X-CSRF-Token dari cookie notify_csrf', async () => {
    const fetchMock = mockFetch(jsonResponse(201, { data: { id: '1' } }))
    await apiRequest('/devices', { method: 'POST', body: { name: 'HP' } })
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect((init?.headers as Record<string, string>)['X-CSRF-Token']).toBe('token-csrf-uji')
    expect(init?.body).toBe(JSON.stringify({ name: 'HP' }))
  })

  it('204 menghasilkan undefined', async () => {
    mockFetch(new Response(null, { status: 204 }))
    await expect(apiRequest('/devices/1', { method: 'DELETE' })).resolves.toBeUndefined()
  })

  it('401 memicu satu refresh lalu mengulang request asli', async () => {
    const fetchMock = mockFetch(
      jsonResponse(401, { success: false, error: { code: 'UNAUTHORIZED', message: 'Sesi tidak valid.' } }),
      jsonResponse(200, { data: { user: { id: 'u1' } } }),
      jsonResponse(200, { data: { halo: 'setelah refresh' } }),
    )
    const out = await apiRequest<{ halo: string }>('/devices')
    expect(out).toEqual({ halo: 'setelah refresh' })
    const urls = fetchMock.mock.calls.map((c) => String(c[0]))
    expect(urls).toHaveLength(3)
    expect(urls[1]).toContain('/auth/refresh')
    expect(urls[2]).toContain('/devices')
  })

  it('401 dengan refresh gagal melempar ApiError asli tanpa retry', async () => {
    const fetchMock = mockFetch(
      jsonResponse(401, { success: false, error: { code: 'UNAUTHORIZED', message: 'Sesi tidak valid. Silakan masuk kembali.' } }),
      jsonResponse(401, { success: false, error: { code: 'UNAUTHORIZED', message: 'refresh kedaluwarsa' } }),
    )
    await expect(apiRequest('/devices')).rejects.toMatchObject({
      name: 'ApiError',
      status: 401,
      code: 'UNAUTHORIZED',
    })
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('refresh konkuren digabung menjadi satu panggilan', async () => {
    let releaseRefresh!: (v: Response) => void
    const refreshGate = new Promise<Response>((resolve) => {
      releaseRefresh = resolve
    })
    const fetchMock = mockFetch(
      jsonResponse(401, { error: { code: 'UNAUTHORIZED', message: 'habis' } }),
      jsonResponse(401, { error: { code: 'UNAUTHORIZED', message: 'habis' } }),
      () => refreshGate,
      jsonResponse(200, { data: { a: 1 } }),
      jsonResponse(200, { data: { a: 2 } }),
    )
    const p1 = apiRequest<{ a: number }>('/devices')
    const p2 = apiRequest<{ a: number }>('/devices')
    // Beri mikro-task kesempatan mencapai refresh bersama.
    await new Promise((r) => setTimeout(r, 10))
    releaseRefresh(jsonResponse(200, { data: { user: { id: 'u1' } } }))
    const results = await Promise.all([p1, p2])
    expect(results).toEqual([{ a: 1 }, { a: 2 }])
    const refreshCalls = fetchMock.mock.calls.filter((c) => String(c[0]).includes('/auth/refresh'))
    expect(refreshCalls).toHaveLength(1)
  })

  it('429 memetakan Retry-After dan pesan yang manusiawi', async () => {
    mockFetch(
      jsonResponse(
        429,
        { success: false, error: { code: 'RATE_LIMITED', message: 'Terlalu banyak percobaan.' } },
        { 'Retry-After': '120' },
      ),
    )
    const err = await apiRequest('/devices').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    const apiErr = err as ApiError
    expect(apiErr.status).toBe(429)
    expect(apiErr.retryAfter).toBe(120)
    expect(apiErr.message).toContain('2 menit')
  })

  it('error envelope memetakan details per field', async () => {
    mockFetch(
      jsonResponse(422, {
        success: false,
        error: {
          code: 'VALIDATION_ERROR',
          message: 'Periksa kembali data Anda.',
          details: [{ field: 'email', message: 'Format email tidak valid.' }],
        },
      }),
    )
    const err = await apiRequest('/auth/login', { method: 'POST', body: {} }).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).fields).toEqual({ email: 'Format email tidak valid.' })
    expect((err as ApiError).code).toBe('VALIDATION_ERROR')
  })
})
