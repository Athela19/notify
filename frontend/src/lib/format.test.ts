import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { formatDateTime, formatListTime } from './format'

describe('formatDateTime', () => {
  it('null/kosong/tidak valid menghasilkan em dash', () => {
    expect(formatDateTime(null)).toBe('—')
    expect(formatDateTime(undefined)).toBe('—')
    expect(formatDateTime('')).toBe('—')
    expect(formatDateTime('bukan-tanggal')).toBe('—')
  })

  it('memformat di timezone tenant (Asia/Jakarta)', () => {
    const out = formatDateTime('2026-12-12T03:00:00.000Z', 'Asia/Jakarta')
    expect(out).toContain('12 Des 2026')
    expect(out).toContain('10.00')
  })

  it('timezone tidak dikenal jatuh ke format default tanpa melempar', () => {
    expect(() => formatDateTime('2026-12-12T03:00:00.000Z', 'Planet/Mars')).not.toThrow()
    expect(formatDateTime('2026-12-12T03:00:00.000Z', 'Planet/Mars')).toContain('2026')
  })
})

describe('formatListTime', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    // 12 Des 2026 15:00 WIB = 08:00 UTC
    vi.setSystemTime(new Date('2026-12-12T08:00:00.000Z'))
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  const daysAgoISO = (days: number) =>
    new Date(Date.UTC(2026, 11, 12 - days, 3, 0, 0)).toISOString()

  it('hari ini menampilkan jam saja', () => {
    const out = formatListTime(new Date('2026-12-12T07:30:00.000Z').toISOString(), 'Asia/Jakarta')
    expect(out).toContain('14.30')
  })

  it('kemarin, rentang hari, minggu, bulan, tahun', () => {
    expect(formatListTime(daysAgoISO(1), 'Asia/Jakarta')).toBe('Kemarin')
    expect(formatListTime(daysAgoISO(3), 'Asia/Jakarta')).toBe('3 hari lalu')
    expect(formatListTime(daysAgoISO(10), 'Asia/Jakarta')).toBe('1 minggu lalu')
    expect(formatListTime(daysAgoISO(40), 'Asia/Jakarta')).toBe('1 bulan lalu')
    expect(formatListTime(daysAgoISO(400), 'Asia/Jakarta')).toBe('1 tahun lalu')
  })

  it('null/tidak valid menghasilkan string kosong', () => {
    expect(formatListTime(null)).toBe('')
    expect(formatListTime('bukan-tanggal')).toBe('')
  })
})
