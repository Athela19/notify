import { describe, expect, it } from 'vitest'
import { utcToZonedInput, zonedInputToUTC } from './scheduleTime'

describe('zonedInputToUTC', () => {
  it('mengonversi jam dinding Asia/Jakarta (UTC+7) ke UTC', () => {
    expect(zonedInputToUTC('2026-12-12T10:00', 'Asia/Jakarta')).toBe('2026-12-12T03:00:00.000Z')
  })

  it('menangani jam 00.x yang melintasi hari sebelumnya di UTC', () => {
    expect(zonedInputToUTC('2026-01-15T00:30', 'Asia/Jakarta')).toBe('2026-01-14T17:30:00.000Z')
  })

  it('menghormati DST Amerika: EST di Januari, EDT di Juli', () => {
    expect(zonedInputToUTC('2026-01-15T10:00', 'America/New_York')).toBe('2026-01-15T15:00:00.000Z')
    expect(zonedInputToUTC('2026-07-15T10:00', 'America/New_York')).toBe('2026-07-15T14:00:00.000Z')
  })

  it('tanpa timezone memakai parsing Date bawaan', () => {
    expect(zonedInputToUTC('2026-12-12T03:00:00.000Z', undefined)).toBe('2026-12-12T03:00:00.000Z')
  })

  it('input tidak valid menghasilkan null', () => {
    expect(zonedInputToUTC('bukan-tanggal', 'Asia/Jakarta')).toBeNull()
    expect(zonedInputToUTC('bukan-tanggal', undefined)).toBeNull()
  })
})

describe('utcToZonedInput', () => {
  it('mengubah waktu UTC ke jam dinding timezone tujuan', () => {
    expect(utcToZonedInput('2026-12-12T03:00:00.000Z', 'Asia/Jakarta')).toBe('2026-12-12T10:00')
    expect(utcToZonedInput('2026-01-15T15:00:00.000Z', 'America/New_York')).toBe('2026-01-15T10:00')
  })

  it('input tidak valid menghasilkan string kosong', () => {
    expect(utcToZonedInput('bukan-tanggal', 'Asia/Jakarta')).toBe('')
  })

  it('round-trip zoned -> UTC -> zoned stabil di berbagai zona', () => {
    const cases: Array<[string, string]> = [
      ['2026-12-12T10:00', 'Asia/Jakarta'],
      ['2026-03-29T09:15', 'Europe/Berlin'],
      ['2026-11-01T01:30', 'America/New_York'],
      ['2026-06-30T23:45', 'Asia/Makassar'],
      ['2026-01-01T00:05', 'Pacific/Auckland'],
    ]
    for (const [input, tz] of cases) {
      const utc = zonedInputToUTC(input, tz)
      expect(utc, `${input} @ ${tz}`).not.toBeNull()
      expect(utcToZonedInput(utc as string, tz)).toBe(input)
    }
  })
})
