import type { Account, Entry } from '../types'
import { flow } from '../utils/cashflow'

export const currencies = ['USD', 'EUR', 'CAD', 'GBP']
export const flag: Record<string, string> = { USD: '🇺🇸', EUR: '🇪🇺', GBP: '🇬🇧', CAD: '🇨🇦' }
export const today = () => new Date().toISOString().slice(0, 10)

export type Filters = { from: string, to: string, category: string, q: string, account: number }
export function filterEntries(rows: Entry[], filters: Filters) {
  const query = filters.q.trim().toLowerCase()
  return rows.filter((row) => {
    const day = row.created_at.slice(0, 10)
    return (!filters.account || row.account_id === filters.account)
      && (!filters.category || row.category === filters.category)
      && (!filters.from || day >= filters.from)
      && (!filters.to || day <= filters.to)
      && (!query || [row.description, row.category, row.counterparty, row.kind, '#' + row.id]
        .some(value => value.toLowerCase().includes(query)))
  })
}

export type Point = { label: string, income: number, expense: number, balance: number }
export function cashSeries(rows: Entry[], from: string, to: string, endingBalance = 0): Point[] {
  const start = new Date(from)
  const end = new Date(to)
  if (!(start <= end)) return []
  const buckets = new Map<string, Entry[]>()
  const days = (end.getTime() - start.getTime()) / 86400000
  const length = days < 32 ? 10 : days < 730 ? 7 : 4
  const format: Intl.DateTimeFormatOptions = length === 10 ? { day: 'numeric', month: 'short' }
    : length === 7 ? { month: 'short', year: days > 366 ? '2-digit' : undefined } : { year: 'numeric' }
  for (const row of rows) {
    const day = row.created_at.slice(0, 10)
    if (day < from || day > to) continue
    const key = day.slice(0, length)
    if (!buckets.has(key)) buckets.set(key, [])
    buckets.get(key)!.push(row)
  }
  // Walk backwards so each value represents the balance at the end of its bucket.
  const cursor = new Date(to)
  if (length < 10) cursor.setUTCDate(1)
  if (length === 4) cursor.setUTCMonth(0)
  const points: Point[] = []
  let balance = endingBalance
  while (cursor.toISOString().slice(0, length) >= from.slice(0, length) && points.length < 120) {
    const key = cursor.toISOString().slice(0, length)
    const entries = buckets.get(key) || []
    const { income, expense } = flow(entries)
    const label = cursor.toLocaleDateString('en-US', { ...format, timeZone: 'UTC' })
    points.push({ label, income, expense, balance })
    balance -= entries.reduce((n, e) => n + e.amount, 0)
    if (length === 10) cursor.setUTCDate(cursor.getUTCDate() - 1)
    else if (length === 7) cursor.setUTCMonth(cursor.getUTCMonth() - 1)
    else cursor.setUTCFullYear(cursor.getUTCFullYear() - 1)
  }
  return points.reverse()
}

export function monthsAgo(months: number, date = new Date()) {
  return new Date(Date.UTC(date.getUTCFullYear(), date.getUTCMonth() - months, 1)).toISOString().slice(0, 10)
}

function csvText(value: string) {
  // Quotes protect delimiters, a leading apostrophe prevents spreadsheet formulas.
  const safe = /^[\s]*[=+@-]/.test(value) ? "'" + value : value
  return '"' + safe.replaceAll('"', '""') + '"'
}

export function activityCsv(rows: Entry[], accounts: Account[]) {
  const currencies = new Map(accounts.map(a => [a.id, a.currency]))
  return ['ID,Date (UTC),Account,Currency,Amount,Type,Category,Counterparty,Description',
    ...rows.map(e => [e.id, e.created_at, e.account_id, currencies.get(e.account_id), (e.amount / 100).toFixed(2),
      csvText(e.kind), csvText(e.category), csvText(e.counterparty), csvText(e.description)].join(','))
  ].join('\r\n')
}

export function exportActivity(rows: Entry[], accounts: Account[]) {
  const url = URL.createObjectURL(new Blob([activityCsv(rows, accounts)], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = 'simplebank-' + today() + '.csv'
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
