import type { Entry } from '../types'

export function flow(rows: Entry[]) {
  let income = 0
  let expense = 0
  for (const row of rows) {
    if (row.kind === 'exchange') continue
    if (row.amount < 0) expense -= row.amount
    else income += row.amount
  }
  return { income, expense, savings: income - expense }
}

// UTC calendar months, oldest first. An empty month still has a place on the chart.
export function monthSeries(rows: Entry[], endDate: Date, count = 12) {
  return Array.from({ length: count }, (_, i) => {
    const date = new Date(Date.UTC(endDate.getUTCFullYear(), endDate.getUTCMonth() - count + i + 1, 1))
    const month = date.toISOString().slice(0, 7)
    const activity = rows.filter(e => e.created_at.startsWith(month))
    return { month, activity, ...flow(activity) }
  })
}

export function cashScore(months: ReturnType<typeof monthSeries>) {
  const active = months.filter(m => m.income || m.expense)
  const income = active.reduce((sum, m) => sum + m.income, 0)
  if (active.length < 3 || !income) return null
  const saved = active.reduce((sum, m) => sum + m.savings, 0)
  return Math.min(100, Math.max(0, Math.round(50 + saved / income * 100)))
}
