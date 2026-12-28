import { describe, expect, it } from 'vitest'
import { formatRupiah, timeAgo } from './format.ts'

describe('formatRupiah', () => {
  it.each([
    [0, 'Rp 0'],
    [999, 'Rp 999'],
    [1234567, 'Rp 1.234.567'],
    [28719300000, 'Rp 28.719.300.000'],
  ])('%d → %s', (value, expected) => expect(formatRupiah(value)).toBe(expected))
})

describe('timeAgo', () => {
  const now = new Date('2026-12-29T12:00:00Z')
  it.each([
    [null, 'Never'],
    ['2026-12-29T11:59:31Z', 'just now'],
    ['2026-12-29T12:00:05Z', 'just now'], // server clock slightly ahead
    ['2026-12-29T11:59:00Z', '1m ago'],
    ['2026-12-29T11:00:01Z', '59m ago'],
    ['2026-12-29T10:00:00Z', '2h ago'],
    ['2026-12-28T12:00:00Z', '1d ago'],
    ['2026-11-29T12:00:00Z', '30d ago'],
    ['2026-10-05T12:00:00Z', '5 Oct 2026'],
  ])('%s → %s', (iso, expected) => expect(timeAgo(iso, now)).toBe(expected))
})
