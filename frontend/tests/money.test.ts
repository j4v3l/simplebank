import { describe, expect, it } from 'vitest'
import { cents, money } from '../app/utils/money'

describe('wallet amounts', () => {
  it('converts decimal input to integer cents without floating-point multiplication', () => {
    expect(cents('0.29')).toBe(29)
    expect(cents(' 12.5 ')).toBe(1250)
    expect(cents('10000000.00')).toBe(1000000000)
    expect(cents(123)).toBe(12300)
  })

  it('rejects fractional cents, unsafe values and nondecimal input', () => {
    for (const amount of ['', '1e3', '3.011', '1,250', '-12', '9007199254740992']) {
      expect(cents(amount)).toBeNaN()
    }
  })

  it('displays signed amounts in the selected currency', () => {
    expect(money(-1234, 'USD')).toBe('-$12.34')
    expect(money(12, 'GBP')).toBe('£0.12')
    expect(money(1, 'EUR')).toBe('€0.01')
    expect(money(0, 'CAD')).toBe('CA$0.00')
  })
})
