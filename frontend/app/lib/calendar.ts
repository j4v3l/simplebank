// Bank dates are calendar days in UTC, including when the device crosses a DST boundary.
export function isBankDate(value = '') {
  return /^\d{4}-\d{2}-\d{2}$/.test(value) && value >= '0001-01-01'
    && Number.isFinite(Date.parse(value)) && new Date(value).toISOString().startsWith(value)
}

function iso(date: Date) {
  if (date.getUTCFullYear() < 1) return '0001-01-01'
  if (date.getUTCFullYear() > 9999) return '9999-12-31'
  return date.toISOString().slice(0, 10)
}

function addDays(value: string, days: number) {
  const date = new Date(value)
  date.setUTCDate(date.getUTCDate() + days)
  return iso(date)
}

export function shiftMonth(value: string, months: number) {
  const date = new Date(value)
  const day = date.getUTCDate()
  date.setUTCMonth(date.getUTCMonth() + months + 1, 0)
  date.setUTCDate(Math.min(day, date.getUTCDate()))
  return iso(date)
}

function weekday(value: string) {
  return (new Date(value).getUTCDay() + 6) % 7
}

export function calendarWeeks(value: string) {
  const first = value.slice(0, 7) + '-01'
  const offset = weekday(first)
  return Array.from({ length: 6 }, (_, week) =>
    Array.from({ length: 7 }, (_, i) => addDays(first, week * 7 + i - offset))
  )
}

export function stepDate(value: string, key: string, shift: boolean) {
  switch (key) {
    case 'ArrowLeft': return addDays(value, -1)
    case 'ArrowRight': return addDays(value, 1)
    case 'ArrowDown': return addDays(value, 7)
    case 'ArrowUp': return addDays(value, -7)
    case 'Home': return addDays(value, -weekday(value))
    case 'End': return addDays(value, 6 - weekday(value))
    case 'PageUp': return shiftMonth(value, shift ? -12 : -1)
    case 'PageDown': return shiftMonth(value, shift ? 12 : 1)
  }
}
