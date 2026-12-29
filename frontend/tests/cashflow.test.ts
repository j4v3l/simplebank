import { describe, expect, it } from 'vitest'
import type { Entry } from '../app/types'
import { cashScore, flow, monthSeries } from '../app/utils/cashflow'

const row = (date: string, amount: number, kind: Entry['kind'] = 'transfer'): Entry => ({
  id: 1, account_id: 1, amount, category: 'Other', description: '', kind, counterparty: '', created_at: date + 'T00:00:00Z',
})
const today = new Date('2026-01-20T00:00:00Z')
describe('dashboard', () => {
  it('sums signed integer cents, excluding both legs of an exchange', () => {
    expect(flow([row('2026-01-01', 1205), row('2026-01-02', -1006), row('2026-01-03', -20, 'exchange'), row('2026-01-03', 14, 'exchange')]))
      .toEqual({ income: 1205, expense: 1006, savings: 199 })
  })
  it('preserves empty months and orders them across New Year', () => {
    const months = monthSeries([row('2025-12-31', 900), row('2025-01-31', 200)], today)
    expect(months).toHaveLength(12)
    expect(months[0]?.month).toBe('2025-02')
    expect(months.at(-2)?.income).toBe(900)
    expect(months.at(-1)?.income).toBe(0)
    expect(cashScore(months)).toBeNull()
  })
  it('needs at least three active months and income, then uses net cash flow', () => {
    const rows = [row('2025-11-02', 1000), row('2025-12-31', -400), row('2026-01-03', -350)]
    expect(cashScore(monthSeries(rows, today))).toBe(75)
    expect(cashScore(monthSeries([...rows, row('2026-01-01', -5000)], today))).toBe(0)
    expect(cashScore(monthSeries([...rows, row('2026-01-01', 5000)], today))).toBe(100)
    expect(cashScore(monthSeries(rows.map(r => ({ ...r, amount: -100 })), today))).toBeNull()
  })
})
