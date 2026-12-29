<script setup lang="ts">
import { ArrowLeft, Check, LockKeyhole, UnlockKeyhole, X } from '@lucide/vue'
import { currencies, today } from '~/lib/finance'
import type { Action } from '~/types'

const { bank, action, account, currency, close, open, notify, user } = useBank()
const { failure, pending, post, reset } = usePosting()
const titles: Record<Action, string> = {
  account: 'Open a wallet', transfer: 'Transfer funds', deposit: 'Deposit funds', payment: 'Card payment',
  card: 'Issue a virtual card', 'edit-card': 'Manage card', request: 'Request funds', invoice: 'Send invoice',
  pay: 'Pay outstanding balance', exchange: 'Exchange'
}
const dialog = ref<HTMLDialogElement>()
const walletId = ref(0)
const cardId = ref(0)
const target = ref('')
const recipient = ref('')
const description = ref('')
const category = ref('')
const dueDate = ref('')
const amount = ref('')
const frozen = ref(false)
const review = ref(false)
const type = computed(() => action.value?.type ?? 'deposit')
const available = computed(() => currencies.filter(c => !bank.value.accounts.some(a => a.currency === c)))
const invoice = computed(() => bank.value.invoices.find(i => i.id === action.value?.id))
const card = computed(() => bank.value.cards.find(c => c.id === cardId.value))
const usesCard = computed(() => ['payment', 'edit-card'].includes(type.value))
const wallet = computed(() => bank.value.accounts.find(a => type.value === 'pay'
  ? a.currency === invoice.value?.currency
  : a.id === (usesCard.value ? card.value?.account_id : walletId.value)))
const code = computed(() => wallet.value?.currency ?? currency.value)
const setLimit = computed(() => ['card', 'edit-card'].includes(type.value))
const sendBill = computed(() => ['request', 'invoice'].includes(type.value))
const contact = computed(() => sendBill.value || ['payment', 'transfer'].includes(type.value))
const value = computed(() => type.value === 'pay' ? invoice.value?.amount ?? 0 : cents(amount.value))
const lackFunds = computed(() => type.value === 'pay' && wallet.value && wallet.value.balance < value.value)
const cardCurrency = (id: number) => bank.value.accounts.find(a => a.id === id)?.currency
const walletOptions = computed(() => bank.value.accounts.map(a => ({
  value: a.id, label: a.currency + ' · ' + money(a.balance, a.currency), currency: a.currency,
})))
const cardOptions = computed(() => bank.value.cards.map(item => ({
  value: item.id, label: cardCurrency(item.account_id) + ' •••• ' + item.last_four + (item.frozen ? ' · Frozen' : ''),
  currency: cardCurrency(item.account_id),
})))
const newCurrencies = computed(() => available.value.map(code => ({ value: code, label: code, currency: code })))
const categories = ['Transfer', 'Payment', 'Housing', 'Shopping', 'Food', 'Travel', 'Software', 'Entertainment', 'Other']
  .map(label => ({ value: label, label }))

watch(action, async (next) => {
  reset()
  if (!next) return dialog.value?.close()
  review.value = false
  target.value = available.value[0] ?? ''
  recipient.value = description.value = dueDate.value = ''
  category.value = next.type === 'payment' ? 'Payment' : 'Transfer'
  walletId.value = next.id ?? account.value?.id ?? 0
  cardId.value = next.id ?? bank.value.cards.find(c => c.account_id === walletId.value)?.id ?? bank.value.cards[0]?.id ?? 0
  frozen.value = card.value?.frozen ?? false
  amount.value = next.type === 'edit-card' && card.value ? (card.value.limit / 100).toFixed(2) : ''
  await nextTick()
  if (!dialog.value?.open) dialog.value?.showModal()
  dialog.value?.querySelector<HTMLElement>('input:not([type=hidden]),button[role=combobox]:not(:disabled)')?.focus()
}, { immediate: true })

function dismiss() {
  if (!pending.value) close()
}

function prepare(): [string, object] {
  const origin = { account_id: walletId.value }
  const recipientInfo = { recipient: recipient.value, amount: value.value, description: description.value }
  switch (type.value) {
    case 'transfer': return ['transfer', { ...origin, ...recipientInfo, category: category.value }]
    case 'payment': return ['payment', { card_id: cardId.value, ...recipientInfo, category: category.value }]
    case 'deposit': return ['deposit', { ...origin, amount: value.value }]
    case 'card': return ['card', { ...origin, limit: value.value }]
    case 'edit-card': return ['card/update', { card_id: cardId.value, limit: value.value, frozen: frozen.value }]
    case 'invoice':
    case 'request': return ['invoice', { ...recipientInfo, kind: type.value, currency: code.value, due_date: dueDate.value }]
    case 'pay': return ['pay', { invoice_id: invoice.value?.id }]
    case 'account': return ['account', { currency: target.value }]
    default: throw new Error('Unknown action')
  }
}

async function submit() {
  if (type.value !== 'account' && (!Number.isSafeInteger(value.value) || value.value < 1 || value.value > 1_000_000_000)) {
    failure.value = 'Enter an amount from 0.01 to 10,000,000.00 with up to two decimal places.'
    return
  }
  if (contact.value && !review.value) {
    failure.value = ''
    review.value = true
    return
  }
  const result = await post(...prepare())
  if (!result) return
  if (type.value === 'account') currency.value = target.value
  else if (type.value !== 'pay') currency.value = code.value
  notify(result.message)
  close()
}
</script>

<template>
  <dialog ref="dialog" aria-labelledby="bank-title" class="bank-modal" @cancel.prevent="dismiss" @click.self="dismiss">
    <div data-bank-overlays />
    <div v-if="action" class="bank-content">
      <header class="fin-row">
        <h2 id="bank-title">{{ titles[type] }}</h2>
        <button class="icon-btn" aria-label="Close" :disabled="pending" @click="dismiss"><X :size="17" /></button>
      </header>
      <ExchangePanel v-if="type === 'exchange'" embedded />
      <div v-else-if="type === 'pay' && (!wallet || lackFunds)" class="fin-stack">
        <p v-if="!wallet">You need a {{ invoice?.currency }} wallet to make this payment.</p>
        <p v-else>Deposit funds into your {{ code }} wallet before paying {{ money(value, code) }}.</p>
        <button v-if="wallet" class="btn" @click="open('deposit', wallet.id)">Deposit funds</button>
        <button v-else class="btn" @click="open('account')">Open a wallet</button>
      </div>
      <div v-else-if="type === 'payment' && !bank.cards.length" class="fin-stack">
        <p>Issue your first virtual card to make payments.</p>
        <button class="btn" @click="open('card')">Issue a virtual card</button>
      </div>
      <form v-else class="fin-stack" @submit.prevent="submit">
        <p v-if="type === 'account' && !available.length">You already have a wallet for every supported currency.</p>
        <template v-else>
          <div v-if="type === 'pay' || review" class="fin-stack summary">
            <h3 v-if="type === 'pay'">{{ invoice?.description || 'Payment' }}</h3>
            <p>{{ type === 'pay' ? 'Pay' : sendBill ? 'Request from' : 'Send to' }}
              <strong>@{{ type === 'pay' ? invoice?.sender : recipient }}</strong></p>
            <strong class="fin-amount">{{ money(value, code) }} {{ code }}</strong>
            <span v-if="type === 'payment'">Virtual card •••• {{ card?.last_four }}</span>
            <span v-if="description">{{ description }}</span>
            <span v-if="dueDate">Due {{ dueDate }}</span>
          </div>
          <fieldset v-else class="fin-stack" :disabled="pending">
            <div v-if="type === 'account'" class="field">Wallet currency
              <BankSelect v-model="target" variant="field" label="Wallet currency" :options="newCurrencies" />
            </div>
            <div v-else-if="usesCard" class="field">Virtual card
              <BankSelect v-model="cardId" variant="field" label="Virtual card" :options="cardOptions" :disabled="type === 'edit-card'" />
              <small v-if="card">Spent {{ money(card.spent, code) }} of {{ money(card.limit, code) }} this month</small>
            </div>
            <div v-else class="field">Wallet
              <BankSelect v-model="walletId" variant="field" label="Wallet" :options="walletOptions" />
            </div>
            <label v-if="contact" class="field">Recipient username
              <input v-model.trim="recipient" type="text" required minlength="3" maxlength="100" autocapitalize="none" placeholder="SimpleBank username">
              <span v-if="user?.is_demo" class="demo-people">
                <button v-for="name in ['jordan', 'taylor', 'studio']" :key="name" type="button" @click="recipient = name">@{{ name }}</button>
              </span>
            </label>
            <label v-if="type !== 'account'" class="field">{{ setLimit ? 'Monthly spending limit' : 'Amount' }} ({{ code }})
              <input v-model.trim="amount" type="text" inputmode="decimal" required placeholder="0.00">
              <small v-if="type === 'deposit'">Internal funds only. Your real bank account is never charged.</small>
            </label>
            <button v-if="type === 'edit-card'" type="button" class="btn outline" :aria-pressed="frozen" @click="frozen = !frozen">
              <LockKeyhole v-if="frozen" :size="16" /><UnlockKeyhole v-else :size="16" />
              {{ frozen ? 'Frozen · Unfreeze card' : 'Active · Freeze card' }}
            </button>
            <div v-if="contact && !sendBill" class="field">Category
              <BankSelect v-model="category" variant="field" label="Category" :options="categories" />
            </div>
            <label v-if="contact" class="field">{{ sendBill ? 'Description' : 'Note (optional)' }}
              <input v-model.trim="description" type="text" maxlength="160" :required="sendBill" placeholder="What’s this for?">
            </label>
            <div v-if="sendBill" class="field">Due date (optional)
              <BankDate v-model="dueDate" label="Due date" :min="today()" />
            </div>
          </fieldset>
          <p v-if="failure" class="fin-error" role="alert">{{ failure }}</p>
          <p v-if="type === 'payment' && card?.frozen" class="fin-error">Unfreeze your card before using it.</p>
          <div class="fin-row">
            <button v-if="review" type="button" class="btn outline" :disabled="pending" @click="review = false; failure = ''">
              <ArrowLeft :size="15" /> Edit
            </button>
            <button class="btn" type="submit" :disabled="pending || (type === 'payment' && card?.frozen)">
              <Check v-if="review" :size="17" />
              {{ pending ? 'Saving…' : contact && !review ? 'Review' : type === 'edit-card' ? 'Save changes' : titles[type] }}
            </button>
          </div>
        </template>
      </form>
    </div>
  </dialog>
</template>

<style scoped>
.bank-modal { margin: auto; padding: 0; width: min(430px, 94vw); max-width: none; max-height: 92dvh; border: none; border-radius: 22px; background: white; color: var(--ink); }
.bank-modal::backdrop { background: rgb(4 29 24 / 42%); backdrop-filter: blur(4px); }
.bank-content { padding: 24px; }
header { margin-bottom: 18px; }
fieldset { min-width: 0; margin: 0; border: 0; padding: 0; }
fieldset input { width: 100%; min-height: 42px; }
small { color: var(--muted); font-weight: 400; }
.demo-people { display: flex; gap: 6px; }
.demo-people button { padding: 5px 10px; border-radius: 22px; background: #effbe9; color: var(--green); font-size: 12px; }
.summary { background: #f5f9f5; border-radius: 16px; text-align: center; padding: 24px 12px; overflow-wrap: anywhere; }
.btn[type="submit"] { flex: 1; }
</style>
