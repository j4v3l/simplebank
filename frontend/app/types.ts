export interface User {
  username: string
  full_name: string
  email: string
  currency: string
  is_email_verified: boolean
  is_demo: boolean
  created_at: string
}
export interface Account { id: number, currency: string, balance: number }
export interface Card {
  id: number
  account_id: number
  last_four: string
  frozen: boolean
  limit: number
  spent: number
}
export interface Entry {
  id: number
  account_id: number
  amount: number
  category: string
  description: string
  kind: 'deposit' | 'transfer' | 'payment' | 'request' | 'invoice' | 'exchange'
  counterparty: string
  created_at: string
}
export interface Invoice {
  id: number
  kind: 'request' | 'invoice'
  sender: string
  recipient: string
  amount: number
  currency: string
  description: string
  status: 'pending' | 'paid'
  created_at: string
  due_date: string
}
interface Publication { source: string, date: string, cached: boolean }
export interface Rates extends Publication { rates: Record<string, number> }
export interface Quote extends Publication { rate: number, received: number }
export interface Bank {
  accounts: Account[]
  cards: Card[]
  entries: Entry[]
  invoices: Invoice[]
  rates: Rates | null
}
export interface Answer {
  available: boolean
  answer: string
  facts: string
  from: string
  to: string
}
export type Action = 'deposit' | 'transfer' | 'payment' | 'request' | 'invoice' | 'pay' | 'account' | 'card' | 'edit-card' | 'exchange'
