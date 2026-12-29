import { describe, expect, it } from 'vitest'
import { activityCsv, cashSeries, filterEntries, monthsAgo } from '../app/lib/finance'
import { flow } from '../app/utils/cashflow'
import type { Entry } from '../app/types'

const credit: Entry = { id: 1, kind: 'deposit', account_id: 1, created_at: '2024-02-29T23:59:00Z', amount: 10001,
  description: 'Deposit', category: 'Income', counterparty: '' }
const debit = { ...credit, id: 2, kind: 'payment' as const, category: 'Food', counterparty: 'bakery', amount: -353, description: ' =SUM(1,2),"pie"' }
const rows = [credit, debit, { ...debit, id: 3, kind: 'exchange' as const, amount: -100, created_at: '2024-03-01T00:00:00Z' }]

describe('Activity', () => {
  it('counts exchange legs toward the balance without counting them as expenses', () => {
    expect(flow(rows)).toEqual({ income: 10001, expense: 353, savings: 9648 })
    expect(cashSeries(rows, '2024-01-01', '2024-03-31', 9548)).toEqual([
      { label: 'Jan', balance: 0, income: 0, expense: 0 },
      { label: 'Feb', balance: 9648, income: 10001, expense: 353 },
      { label: 'Mar', balance: 9548, income: 0, expense: 0 }
    ])
    expect(monthsAgo(1, new Date('2024-01-31'))).toBe('2023-12-01')
  })
  it('filters by account, category, UTC date and counterparty before exporting', () => {
    const matches = filterEntries([...rows, { ...debit, account_id: 2 }], {
      q: 'BaKe', from: '2024-02-29', to: '2024-02-29', category: 'Food', account: 1
    })
    expect(matches).toEqual([debit])
    const csv = activityCsv(matches, [{ id: 1, currency: 'USD', balance: 0 }])
    expect(csv.split('\r\n')).toHaveLength(2)
    expect(csv).toContain('USD,-3.53,')
    expect(csv).toContain(`"' =SUM(1,2),""pie"""`)
  })
})
