<script setup lang="ts">
import { CircleDollarSign, CreditCard, Ellipsis, Plus, Settings2, SquarePlus } from '@lucide/vue'
import { cashSeries, monthsAgo, today } from '~/lib/finance'

const { bank, currency, account, open, walletOptions } = useBank()
const cards = computed(() => bank.value.cards)
const cardId = ref(0)
const chart = ref<'balance' | 'flow'>('balance')
const chartPeriods = [
  { value: 0, label: 'This month' }, { value: 5, label: 'Last 6 months' }, { value: 11, label: 'Last 12 months' },
]
const activityPeriods = [
  { value: 0, label: 'This month' }, { value: 2, label: 'Last 3 months' }, { value: 11, label: 'Last 12 months' },
]
const months = ref(11)
const period = ref(0)
const selected = computed(() => cards.value.find(c => c.id === cardId.value))
const used = computed(() => selected.value ? Math.round(selected.value.spent / selected.value.limit * 100) : 0)
const code = (accountId: number) => bank.value.accounts.find(a => a.id === accountId)?.currency
const entries = computed(() => bank.value.entries.filter(e => e.account_id === account.value?.id))
const current = computed(() => entries.value.filter(e => e.created_at.slice(0, 10) >= monthsAgo(period.value)))
const points = computed(() => cashSeries(entries.value, monthsAgo(months.value), today(), account.value?.balance))
watch([account, cards], ([a, list]) => {
  if (selected.value && selected.value.account_id === a?.id) return
  cardId.value = list.find(c => c.account_id === a?.id)?.id ?? 0
}, { immediate: true })

function selectCard(id: number, accountId: number) {
  cardId.value = id
  currency.value = code(accountId) ?? currency.value
}
</script>

<template>
  <div class="fin-stack fin-compact">
    <div class="fin-row">
      <div class="balance">
        <h2><span class="muted">Overview /</span> Balance details</h2>
        <strong class="fin-amount">{{ money(account?.balance ?? 0, currency) }} {{ currency }}</strong>
        <span class="fin-quiet">Available balance in your {{ currency }} wallet</span>
      </div>
      <div class="fin-actions">
        <BankSelect v-model="currency" label="Current wallet" :options="walletOptions" />
        <button v-if="bank.accounts.length < 4" class="btn small outline" @click="open('account')"><Plus :size="15" />Open wallet</button>
        <button class="btn small lime" @click="open('deposit')"><SquarePlus :size="16" />Deposit</button>
      </div>
    </div>

    <div class="top">
      <section class="panel fin-stack">
        <header class="fin-row">
          <h2>Your cards</h2>
          <button class="icon-btn" aria-label="Issue virtual card" @click="open('card')"><Plus /></button>
        </header>
        <div v-if="cards.length" class="choices">
          <button
            v-for="(card, index) in cards" :key="card.id" class="choice" :aria-pressed="card.id === cardId"
                  @click="selectCard(card.id, card.account_id)">
            <span aria-hidden="true" class="radio" />
            <span :class="'plastic shade-' + index % 3" aria-hidden="true">SB</span>
            <span>{{ code(card.account_id) }} card<small>{{ card.frozen ? 'Frozen · ' : '' }}•••• {{ card.last_four }}</small></span>
            <Ellipsis :size="17" />
          </button>
        </div>
        <div v-else class="fin-empty">
          <span class="fin-icon"><CreditCard :size="17" /></span>
          <p>Set a monthly limit and pay other SimpleBank users.</p>
          <button class="btn small outline" @click="open('card')">Issue virtual card</button>
        </div>
      </section>
      <div class="fin-stack">
        <section class="panel fin-stack details">
          <div class="actions">
            <button @click="open('deposit')"><SquarePlus />Top up</button>
            <button @click="open('transfer')"><CircleDollarSign />Transfer</button>
            <button :disabled="!selected" @click="open('payment', cardId)"><CreditCard />Payment</button>
          </div>
          <template v-if="selected">
            <div class="fin-row">
              <h3>•••• {{ selected.last_four }}</h3>
              <span class="fin-tag" :class="{ danger: selected.frozen }">{{ selected.frozen ? 'Frozen' : 'Active' }}</span>
            </div>
            <button class="manage" @click="open('edit-card', cardId)"><Settings2 :size="15" />Manage card</button>
          </template>
          <button v-else class="btn small outline" @click="open('card')">Issue {{ currency }} card</button>
        </section>
        <section class="panel fin-stack limit">
          <div class="fin-row">
            <h3>Spending limit</h3><button v-if="selected" aria-label="Edit monthly spending limit" @click="open('edit-card', cardId)"><Ellipsis /></button>
          </div>
          <template v-if="selected">
            <div class="meter"><div :style="{ width: Math.min(100,used) + '%' }" /></div>
            <div class="fin-row fin-quiet">
              <span>{{ money(selected.spent, currency) }} of {{ money(selected.limit, currency) }} this month</span>
              <strong>{{ used }}%</strong>
            </div>
          </template>
          <p v-else class="fin-quiet">Issue a card for this wallet to set a limit.</p>
        </section>
      </div>
      <section class="panel fin-stack history">
        <div class="fin-row">
          <h2>My wallets</h2>
          <BankSelect v-model="months" label="Chart period" :options="chartPeriods" />
        </div>
        <div class="tabs">
          <button :aria-pressed="chart === 'balance'" @click="chart = 'balance'">Balance</button>
          <button :aria-pressed="chart === 'flow'" @click="chart = 'flow'">Income &amp; expenses</button>
        </div>
        <CashLines :points="points" :balance="chart === 'balance'" :currency="currency" />
      </section>
    </div>

    <div class="bottom">
      <section class="panel fin-stack recent">
        <div class="fin-row">
          <h2>Transactions</h2>
          <BankSelect v-model="period" label="Activity and expenses period" :options="activityPeriods" />
        </div>
        <ActivityTable :rows="current" compact />
        <NuxtLink :to="{ path: '/transactions', query: { currency, from: monthsAgo(period), to: today() } }" class="fin-quiet inline-link">View all transactions</NuxtLink>
      </section>
      <section class="panel fin-stack expenses">
        <div class="fin-row">
          <h2>Expenses</h2>
          <span class="fin-quiet">{{ period ? 'Last ' + (period + 1) + ' months' : 'This month' }}</span>
        </div>
        <CategoryDonut :rows="current" :currency="currency" :income="false" />
      </section>
      <ExchangePanel />
    </div>
  </div>
</template>

<style scoped>
.balance { display: grid; gap: 6px; }
.top, .bottom { display: grid; gap: var(--gap); }
.top { grid-template-columns: minmax(250px, 30fr) minmax(235px, 24fr) minmax(0, 46fr); }
.bottom { grid-template-columns: minmax(0, 44fr) minmax(255px, 26fr) minmax(275px, 30fr); }
.choices { display: flex; flex-direction: column; gap: 11px; max-height: 267px; overflow-y: auto; scrollbar-width: thin; scrollbar-color: var(--green) #ecefec; }
.choice { display: flex; align-items: center; text-align: left; gap: 10px; border: 1px solid var(--line); border-radius: 10px; font-weight: 650; color: var(--green); padding: 15px 12px; }
.choice:focus-visible { outline-offset: -3px; }
.choice:is(:hover,[aria-pressed=true]) { background: #f4fcef; border-color: #b1dd99; }
.choice small { display: block; margin-top: 4px; font-size: 11px; color: var(--muted); }
.choice svg { margin-left: auto; }
.radio { width: 15px; height: 15px; border-radius: 50%; border: 1px solid #d6ddd7; }
.choice[aria-pressed=true] .radio { border: 5px solid #8ad55e; }
.plastic { display: inline-block; border-radius: 5px; background: linear-gradient(150deg,#baf487,#75c739); color: var(--green); width: 54px; aspect-ratio: 1.57; padding: 3px 5px; font: italic 900 10px var(--heading); }
.plastic::after { content: ''; display: block; background: linear-gradient(100deg, #0007, #0001); margin: 4px -5px 0; height: 6px; }
.shade-1 { background: linear-gradient(150deg,#9ea2a2,#434746); color: white; }
.shade-2 { background: linear-gradient(150deg,#2b675d,#062f28); color: white; }
.details, .limit { padding: 14px; gap: 12px; justify-content: space-between; flex: 1; }
.actions { display: grid; grid-template-columns: repeat(3,1fr); background: #f6f8f7; padding: 14px 0; border-radius: 12px; }
.actions button { display: grid; justify-items: center; gap: 4px; color: var(--green); font-weight: 650; font-size: 11px; }
.actions button:hover, .manage:hover { text-decoration: underline; }
.actions button + button { border-left: 1px solid var(--line); }
.actions svg { width: 18px; height: 18px; }
.manage { color: var(--green); display: flex; align-items: center; font-size: 12px; font-weight: 650; gap: 5px; }
.limit { flex: 0 1 auto; }
.limit .fin-quiet { font-size: 11px; }
.limit .fin-row span { flex: 1; }
.meter { display: flex; gap: 4px; height: 15px; }
.meter::after { content: ''; flex: 1; border-radius: 4px; background: #b9ed97; }
.meter div { background: var(--green); border-radius: 4px; }
.tabs { display: flex; gap: 20px; font-size: 12px; color: var(--muted); }
.tabs button { padding: 0 0 7px; border-bottom: 2px solid transparent; }
.tabs button[aria-pressed=true] { border-color: var(--lime); color: var(--green); }
.recent a { align-self: start; margin-top: auto; }
@media(max-width:1210px) and (min-width:1041px), (max-width:920px) {
  .top, .bottom { grid-template-columns: 1fr 1fr; }
  .history, .recent { grid-column: span 2; }
}
@media(max-width:630px) {
  .top, .bottom { grid-template-columns: 1fr; }
  .history, .recent { grid-column: auto; }
  .choices { flex-direction: row; overflow-x: auto; padding-bottom: 4px; }
  .choice { flex-shrink: 0; }
}
</style>
