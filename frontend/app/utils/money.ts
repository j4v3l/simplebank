const formats = new Map<string, Intl.NumberFormat>()

export function money(cents: number, currency = 'USD'): string {
  if (!formats.has(currency)) formats.set(currency, new Intl.NumberFormat('en-US', { style: 'currency', currency }))
  return formats.get(currency)!.format(cents / 100)
}

export function cents(amount: string | number): number {
  const raw = String(amount).trim()
  if (!/^\d+(?:\.\d{1,2})?$/.test(raw)) return Number.NaN
  const [whole, fraction = ''] = raw.split('.')
  const value = Number(whole) * 100 + Number(fraction.padEnd(2, '0'))
  return Number.isSafeInteger(value) ? value : Number.NaN
}
