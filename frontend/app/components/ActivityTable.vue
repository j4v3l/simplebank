<script setup lang="ts">
import {
  ArrowDown, ArrowLeftRight, ArrowRightLeft, ArrowUp, ArrowUpDown, BriefcaseBusiness, ChevronLeft, ChevronRight, CircleDollarSign,
  Clapperboard, CreditCard, House, Monitor, Plane, ShoppingBag, Utensils, Wallet
} from '@lucide/vue'
import type { Entry } from '~/types'

const props = defineProps<{ rows: Entry[], compact?: boolean }>()
const selected = defineModel<number[]>('selected', { default: () => [] })
const { bank, open } = useBank()
const icons = new Map(Object.entries({ Income: CircleDollarSign, Housing: House, Shopping: ShoppingBag, Food: Utensils, Travel: Plane, Software: Monitor,
  Entertainment: Clapperboard, Payment: CreditCard, Exchange: ArrowLeftRight, Transfer: ArrowRightLeft, Invoice: BriefcaseBusiness }))
const headers = {
  description: 'Transaction name', account_id: 'Account', id: 'ID', created_at: 'Date & time', amount: 'Amount', counterparty: 'Contact'
}
type Column = keyof typeof headers
const order = ref<Column>('created_at')
const reverse = ref(true)
const page = ref(0)
const size = 10
const accounts = computed(() => new Map(bank.value.accounts.map(a => [a.id, a.currency])))
const pages = computed(() => Math.ceil(props.rows.length / size))
const checkAll = computed({
  get: () => selected.value.length === props.rows.length,
  set: (checked: boolean) => { selected.value = checked ? props.rows.map(e => e.id) : [] }
})
const sorted = computed(() => {
  const key = order.value
  const direction = reverse.value ? -1 : 1
  return [...props.rows].sort((a, b) => {
    if (key === 'created_at') return direction * (Date.parse(a.created_at) - Date.parse(b.created_at))
    const x = a[key]
    const y = b[key]
    return direction * (typeof x === 'number' && typeof y === 'number' ? x - y : String(x).localeCompare(String(y)))
  })
})
const visible = computed(() => props.compact ? sorted.value.slice(0, 6) : sorted.value.slice(page.value * size, (page.value + 1) * size))
watch(() => props.rows, () => {
  page.value = 0
  selected.value = []
})

function sort(key: Column) {
  reverse.value = key === order.value ? !reverse.value : false
  order.value = key
  page.value = 0
}
</script>

<template>
  <div v-if="rows.length" class="activity" :class="{ compact }">
    <table :class="{ full: !compact }">
      <thead>
        <tr>
          <th v-if="!compact" class="check">
            <input v-model="checkAll" type="checkbox" aria-label="Select all filtered transactions" :indeterminate="!!selected.length && !checkAll">
          </th>
          <th v-for="(title, key) in headers" :key="key" :class="key" :aria-sort="key === order ? reverse ? 'descending' : 'ascending' : undefined">
            <button @click="sort(key)">
              {{ title }}
              <component :is="key !== order ? ArrowUpDown : reverse ? ArrowDown : ArrowUp" :size="12" />
            </button>
          </th>
          <th class="status">Status</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="e in visible" :key="e.id">
          <td v-if="!compact" class="check">
            <input v-model="selected" :value="e.id" type="checkbox" :aria-label="'Select transaction ' + e.id">
          </td>
          <td class="description">
            <div>
              <span class="fin-icon"><component :is="icons.get(e.category) || Wallet" :size="compact ? 14 : 16" /></span>
              <div>
                <strong>{{ e.description || e.kind }}</strong>
                <small>{{ e.category }} <span class="mobile">{{ e.counterparty ? '· @' + e.counterparty : '' }} · #{{ e.id }}</span></small>
              </div>
            </div>
          </td>
          <td class="account_id">{{ accounts.get(e.account_id) }} wallet</td>
          <td class="id">#{{ e.id }}</td>
          <td class="created_at">{{ e.created_at.slice(0, 10) }}<small>{{ e.created_at.slice(11, 16) }} UTC</small></td>
          <td class="amount" :class="{ debit: e.amount < 0 }">
            {{ e.amount >= 0 ? '+' : '' }}{{ money(e.amount, accounts.get(e.account_id)) }}
            <small class="mobile">{{ accounts.get(e.account_id) }} · {{ e.created_at.slice(0, 10) }}</small>
          </td>
          <td class="counterparty">{{ e.counterparty ? '@' + e.counterparty : '—' }}</td>
          <td class="status"><span class="fin-tag">Completed</span></td>
        </tr>
      </tbody>
    </table>
    <footer v-if="!compact" class="fin-row fin-quiet">
      {{ rows.length }} {{ rows.length === 1 ? 'transaction' : 'transactions' }}
      <span v-if="pages > 1" class="fin-actions">
        <button aria-label="Previous page" class="icon-btn" :disabled="!page" @click="page--"><ChevronLeft /></button>
        {{ page + 1 }} / {{ pages }}
        <button aria-label="Next page" class="icon-btn" :disabled="page >= pages - 1" @click="page++"><ChevronRight /></button>
      </span>
    </footer>
  </div>
  <div v-else class="fin-empty">
    <span class="fin-icon"><Wallet :size="17" /></span>
    <p>{{ bank.entries.length ? 'No activity matches this view.' : 'Your first deposit will appear here.' }}</p>
    <button v-if="!bank.entries.length" class="btn small lime" @click="open('deposit')">Deposit funds</button>
  </div>
</template>

<style scoped>
.activity { container-type: inline-size; min-width: 0; }
table { width: 100%; border-collapse: collapse; font-size: 12px; text-align: left; color: var(--green); }
td, th { padding: 13px 9px; border-bottom: 1px solid var(--line); overflow-wrap: anywhere; }
th { color: var(--muted); font-weight: 500; padding-block: 10px; font-size: 11px; white-space: nowrap; }
th button { display: inline-flex; gap: 4px; align-items: center; }
th[aria-sort] button, th button:hover { color: var(--green); }
.check { width: 24px; padding-inline: 5px; }
.check input {
  appearance: none; display: grid; place-items: center; width: 17px; height: 17px;
  padding: 0; margin: 0; border: 1.5px solid #bdc9c3; border-radius: 5px; cursor: pointer;
}
.check input:hover { border-color: #487763; box-shadow: 0 0 0 3px #eff7ed; }
.check input:is(:checked, :indeterminate) { background: var(--green); border-color: var(--green); }
.check input:checked::after { content: ''; width: 8px; height: 4px; margin-bottom: 2px; transform: rotate(-45deg); border: solid white; border-width: 0 0 2px 2px; }
.check input:indeterminate::after { content: ''; width: 9px; height: 2px; border-radius: 1px; background: white; }
@media (forced-colors: active) { .check input { appearance: auto; } }
@media (pointer: coarse) { .check input { width: 21px; height: 21px; } }
.description { width: 28%; }
.description > div { display: flex; align-items: center; gap: 10px; }
.description strong { display: block; font-weight: 650; }
.counterparty { width: 16%; }
.amount { font-weight: 600; }
.debit { color: #bd3242; }
small { color: var(--muted); display: block; font-size: 11px; margin-top: 2px; font-weight: 500; }
tbody tr { transition: background .15s; }
tbody tr:hover { background: #f7faf8; }
tbody tr:has(input:checked) { background: #f3fbef; }
thead tr { background: #f6f8f7; }
th:first-child { border-radius: 8px 0 0 8px; }
th:last-child { border-radius: 0 8px 8px 0; }
footer { padding-top: 14px; }
.mobile, .compact .id, .compact .counterparty { display: none; }
.compact table { font-size: 11px; }
.compact .fin-icon { width: 26px; height: 26px; }
.compact .description > div { gap: 6px; }
.compact .description { width: 34%; }
.compact th { background: #f6f8f7; font-size: 10px; }
.compact td, .compact th { padding: 10px 5px; border-color: #f3f4f3; }
.compact small, .compact .fin-tag { font-size: 10px; }
@container(max-width:830px) {
  .id, .counterparty { display: none; }
  .full .description .mobile { display: inline; }
}
@container(max-width:560px) {
  .account_id { display: none; }
  td, th { padding: 9px 4px; font-size: 11px; }
  .description { width: 36%; }
}
@container(max-width:410px) {
  .status, .created_at { display: none; }
  .mobile { display: block; font-size: 10px; }
  .description .mobile { display: inline; }
  .amount { text-align: right; }
  .description { width: 56%; }
  .compact .description { width: 55%; }
  .description strong { font-size: 12px; }
}
@container(max-width:345px) { .fin-icon { display: none; } }
</style>
