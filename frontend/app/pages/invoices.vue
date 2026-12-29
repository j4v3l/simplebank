<script setup lang="ts">
import { ArrowDownLeft, ArrowUpRight, Check, FileText, Plus, Search } from '@lucide/vue'
import { today } from '~/lib/finance'
import type { Invoice } from '~/types'

const { bank, open, currency, user, walletOptions } = useBank()
const route = useRoute()
const kinds = [
  { value: '', label: 'All types' }, { value: 'invoice', label: 'Invoices' }, { value: 'request', label: 'Requests' },
]
const statuses = [
  { value: '', label: 'All statuses' }, { value: 'pending', label: 'Pending' },
  { value: 'overdue', label: 'Overdue' }, { value: 'paid', label: 'Paid' },
]
const kind = ref(route.query.kind === 'request' ? 'request' : '')
const side = ref('')
const status = ref('')
const query = ref('')
const incoming = (i: Invoice) => i.recipient === user.value?.username
const overdue = (i: Invoice) => i.status === 'pending' && i.due_date && i.due_date < today()
const rows = computed(() => bank.value.invoices.filter(i =>
  (!kind.value || i.kind === kind.value)
  && (!side.value || incoming(i) === (side.value === 'received'))
  && (!status.value || i.status === status.value || (status.value === 'overdue' && overdue(i)))
  && [i.description, i.sender, i.recipient, '#' + i.id].some(value => value.toLowerCase().includes(query.value.toLowerCase().trim()))
))
const amounts = computed(() => {
  const result = { payable: 0, receivable: 0, paid: 0 }
  for (const i of bank.value.invoices) {
    if (i.currency !== currency.value) continue
    if (i.status === 'paid') {
      if (!incoming(i)) result.paid += i.amount
    } else if (incoming(i)) result.payable += i.amount
    else result.receivable += i.amount
  }
  return result
})
</script>

<template>
  <div class="fin-stack fin-compact">
    <header class="fin-row">
      <div class="fin-actions">
        <h2>Overview</h2>
        <BankSelect v-model="currency" label="Invoice totals by wallet" :options="walletOptions" />
      </div>
      <div class="fin-actions">
        <button class="btn small outline" @click="open('request')">Request funds</button>
        <button class="btn small lime" @click="open('invoice')"><Plus :size="16" />New invoice</button>
      </div>
    </header>
    <div class="fin-metrics">
      <div class="panel">
        <span class="fin-icon"><ArrowDownLeft :size="18" /></span>
        <strong class="fin-amount">{{ money(amounts.receivable,currency) }}</strong>
        <span class="fin-quiet">Awaiting payment</span>
      </div>
      <div class="panel">
        <span class="fin-icon"><ArrowUpRight :size="18" /></span>
        <strong class="fin-amount">{{ money(amounts.payable,currency) }}</strong>
        <span class="fin-quiet">You owe</span>
      </div>
      <div class="panel">
        <span class="fin-icon"><Check :size="18" /></span>
        <strong class="fin-amount">{{ money(amounts.paid,currency) }}</strong>
        <span class="fin-quiet">Received</span>
      </div>
    </div>
    <section class="panel fin-stack">
      <header class="fin-row">
        <h2>Invoices &amp; requests</h2>
        <div class="fin-actions">
          <label>
            <Search :size="15" />
            <input v-model="query" placeholder="Search invoices" aria-label="Search invoices" type="search">
          </label>
          <BankSelect v-model="kind" label="Type" :options="kinds" />
          <BankSelect v-model="status" label="Status" :options="statuses" />
        </div>
      </header>
      <div class="tabs">
        <button v-for="item in ['', 'received', 'sent']" :key="item" :aria-pressed="item === side" @click="side = item">{{ item || 'All' }}</button>
      </div>
      <div v-if="rows.length">
        <article v-for="i in rows" :key="i.id">
          <span class="fin-icon"><FileText :size="16" /></span>
          <div>
            <strong>{{ i.description || i.kind }}</strong>
            <small>{{ i.kind === 'invoice' ? 'Invoice' : 'Request' }} #{{ i.id }} · {{ i.created_at.slice(0,10) }}</small>
          </div>
          <div>
            {{ incoming(i) ? 'From @' + i.sender : 'To @' + i.recipient }}
            <small>{{ i.due_date ? 'Due ' + i.due_date : 'No due date' }}</small>
          </div>
          <strong>{{ money(i.amount,i.currency) }} {{ i.currency }}</strong>
          <span class="fin-tag" :class="{ danger: overdue(i), warn: !overdue(i) && i.status === 'pending' }">
            {{ overdue(i) ? 'Overdue' : i.status }}
          </span>
          <button v-if="incoming(i) && i.status === 'pending'" class="btn small" @click="open('pay', i.id)">Pay now</button>
        </article>
      </div>
      <div v-else class="fin-empty">
        <span class="fin-icon"><FileText :size="18" /></span>
        <p>{{ bank.invoices.length ? 'No matching invoices or requests.' : 'Send an invoice to another SimpleBank user to get started.' }}</p>
      </div>
    </section>
  </div>
</template>

<style scoped>
.tabs { display: flex; gap: 18px; border-bottom: 1px solid var(--line); color: var(--muted); }
.tabs button { padding: 0 4px 9px; text-transform: capitalize; font-size: 13px; border-bottom: 3px solid transparent; }
.tabs button[aria-pressed=true] { border-color: var(--lime); font-weight: 650; color: var(--green); }
label { position: relative; display: flex; align-items: center; }
label svg { position: absolute; left: 9px; color: var(--muted); }
input { font-size: 12px; padding: 7px 8px 7px 30px; border-radius: 9px; }
article { display: grid; align-items: center; grid-template-columns: auto 2fr 1.2fr 1fr 85px 85px; gap: 12px; min-height: 74px; padding: 13px 0; color: var(--green); font-size: 13px; overflow-wrap: anywhere; }
article + article { border-top: 1px solid var(--line); }
article small { display: block; color: var(--muted); font-size: 11px; margin-top: 4px; }
.fin-tag { text-transform: capitalize; justify-self: start; }
@media(max-width:790px) {
  article { grid-template-columns: 1.5fr 1fr; gap: 9px; }
  article .fin-icon { display: none; }
  article > strong { grid-column: 2; grid-row: 1; justify-self: end; }
  .fin-tag { justify-self: end; }
  article button { grid-column: span 2; }
  label { width: 100%; }
}
</style>
