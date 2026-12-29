import { describe, expect, it } from 'vitest'
import { calendarWeeks, isBankDate, shiftMonth, stepDate } from '../app/lib/calendar'

describe('Calendar', () => {
  it('only treats complete and valid ISO days as selections', () => {
    expect(isBankDate('2024-02-29')).toBe(true)
    for (const value of ['2023-02-29', '2024-13-01', '2023-99-85', '2024-1-01', '']) {
      expect(isBankDate(value)).toBe(false)
    }
  })
  it('keeps month navigation in the requested month across leap days', () => {
    expect(shiftMonth('2024-01-31', 1)).toBe('2024-02-29')
    expect(shiftMonth('2024-03-31', -1)).toBe('2024-02-29')
    expect(stepDate('2024-02-29', 'PageUp', true)).toBe('2023-02-28')
    expect(stepDate('2024-12-31', 'PageDown', false)).toBe('2025-01-31')
  })
  it('maps the Monday-first grid to arrow, home and end keys', () => {
    const grid = calendarWeeks('2024-09-15').flat()
    expect(grid).toHaveLength(42)
    expect(grid[0]).toBe('2024-08-26')
    expect(grid[35]).toBe('2024-09-30')
    expect(stepDate('2024-09-01', 'ArrowLeft', false)).toBe('2024-08-31')
    expect(stepDate('2024-09-01', 'ArrowDown', false)).toBe('2024-09-08')
    expect(stepDate('2024-09-01', 'Home', false)).toBe(grid[0])
    expect(stepDate('2024-09-30', 'End', false)).toBe('2024-10-06')
  })
})
