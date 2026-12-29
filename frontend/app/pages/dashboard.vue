<script setup lang="ts">
import { ArrowDown, ArrowDownLeft, ArrowUpRight, CircleHelp, Plus, SlidersHorizontal, Wallet, X } from '@lucide/vue'

const { bank, account, currency, open, walletOptions } = useBank()
const rows = computed(() => bank.value.entries.filter(e => e.account_id === account.value?.id))
const now = new Date()
const series = computed(() => monthSeries(rows.value, now))
const score = computed(() => cashScore(series.value))
const scoreLabel = computed(() => {
  const n = score.value
  if (n === null) return 'Building history'
  if (n >= 80) return 'Excellent'
  if (n >= 60) return 'Good'
  if (n >= 50) return 'Steady'
  return 'Review'
})
const scoreDialog = ref<HTMLDialogElement>()
const period = ref(1)
const recentPeriod = ref(1)
const statPeriod = ref(1)
const income = ref(false)
const periods = [{ value: 1, label: 'This month' }, { value: 3, label: '3 months' }, { value: 6, label: '6 months' }, { value: 12, label: '12 months' }]
function activity(n: number) {
  return rows.value.filter(e => e.created_at.slice(0,7) >= series.value.at(-n)!.month)
}
const metrics = computed(() => {
  const months = monthSeries(rows.value, now, 2 * period.value)
  const current = flow(activity(period.value))
  const previous = flow(months.slice(0, period.value).flatMap(m => m.activity))
  return (['income', 'expense', 'savings'] as const).map((key,i) => {
    const change = previous[key] ? (current[key] - previous[key]) / Math.abs(previous[key]) * 100 : null
    return {
      key, icon: [ArrowDownLeft, ArrowUpRight, Wallet][i],
      value: money(current[key], currency.value),
      delta: change == null ? '' : (change > 0 ? '+' : '') + change.toFixed(1) + '%',
      negative: change != null && (key === 'expense' ? change > 0 : change < 0),
    }
  })
})
const balance = computed(() => money(account.value?.balance ?? 0, currency.value).replace(/\.00$/, ''))
</script>

<template>
  <div class="dashboard">
    <div class="summary">
      <section class="panel balance-art">
        <div class="section-head">
          <h2>Total Balance</h2>
          <button class="icon-btn" :aria-label="bank.accounts.length === 4 ? 'Add funds' : 'Open another wallet'" @click="open(bank.accounts.length === 4 ? 'deposit' : 'account')"><Plus /></button>
        </div>
        <div class="amount">
          <strong :class="{ long: balance.length > 9 }">{{ balance }}</strong>
          <BankSelect v-model="currency" label="Dashboard wallet" :options="walletOptions" variant="inline" />
        </div>
        <div class="balance-actions">
          <button class="btn light" @click="open('deposit', account?.id)">Deposit <ArrowDown :size="14" /></button>
          <button class="btn" @click="open('transfer', account?.id)">Send <ArrowUpRight :size="14" /></button>
        </div>
      </section>

      <section class="panel highlights">
        <div class="section-head">
          <h2>Financial insights</h2>
          <BankSelect v-model="period" label="Insights period" :options="periods" />
        </div>
        <div class="metrics">
          <div v-for="metric of metrics" :key="metric.key">
            <div class="name"><component :is="metric.icon" :size="17" />{{ metric.key }}</div>
            <div class="metric">
              <strong>{{ metric.value }}</strong>
              <span v-if="metric.delta" class="delta" :class="{negative:metric.negative}" :title="'Compared with the preceding ' + period + ' calendar month(s)'">{{ metric.delta }}</span>
            </div>
          </div>
        </div>
      </section>

      <section class="panel score">
        <div class="section-head">
          <h2>Finance Score</h2>
          <button class="icon-btn" aria-label="How is the score calculated?" @click="scoreDialog?.showModal()"><CircleHelp /></button>
        </div>
        <div>
          <p>{{ score === null ? 'Three active months needed' : 'Cash flow quality' }}</p>
          <div class="rating">
            <strong>{{ scoreLabel }}</strong><span>{{ score === null ? '—' : score + '%' }}</span>
          </div>
        </div>
        <div class="meter" :class="{ blank: score === null }"><span v-if="score" :style="{width: score + '%'}" /></div>
      </section>
    </div>

    <div class="overview">
      <CashChart :rows="rows" :balance="account?.balance ?? 0" :currency="currency" />
      <BankAssistant compact />
    </div>

    <div class="lower">
      <section class="panel recent">
        <div class="section-head">
          <h2>Recent Transactions</h2>
          <BankSelect v-model="recentPeriod" label="Recent transactions period" :options="periods" />
          <NuxtLink class="icon-btn" aria-label="View and filter transactions" :to="{path:'/transactions', query:{ currency, from:series.at(-recentPeriod)?.month + '-01' }}"><SlidersHorizontal /></NuxtLink>
        </div>
        <ActivityTable :rows="activity(recentPeriod)" compact />
      </section>
      <section class="panel stats">
        <div class="section-head">
          <h2>Statistics</h2>
          <BankSelect v-model="statPeriod" label="Statistics period" :options="periods" />
        </div>
        <div class="switch">
          <button :aria-pressed="income" @click="income = true">Income</button>
          <button :aria-pressed="!income" @click="income = false">Expense</button>
        </div>
        <CategoryDonut :rows="activity(statPeriod)" :income="income" :currency="currency" />
      </section>
      <ExchangePanel />
    </div>
    <dialog ref="scoreDialog" class="panel" aria-label="About your finance score">
      <div class="section-head">
        <h2>Your finance score</h2>
        <button class="icon-btn" aria-label="Close" @click="scoreDialog?.close()"><X /></button>
      </div>
      <p>This score compares income and expenses in your {{ currency }} wallet over the past 12 calendar months, including this month. Exchanges are excluded.</p>
      <p>Breaking even scores 50. Each percentage point of income saved adds a point. Spending more than you earn reduces the score in the same way. The range is 0 to 100.</p>
      <p>The score needs income and at least three months with activity. It describes your cash flow only and has no effect on your credit.</p>
    </dialog>
  </div>
</template>

<style scoped>
.dashboard, .summary, .overview, .lower { display:grid; grid-template-columns:minmax(0,1fr); gap:var(--gap); }
.dashboard :deep(.panel) { padding:clamp(14px,1.2vw,22px); }
.summary { grid-template-columns:minmax(0,1.1fr) minmax(0,2.07fr) minmax(0,1.13fr); }
.overview { grid-template-columns:repeat(2,minmax(0,1fr)); }
.lower { grid-template-columns:minmax(0,2.06fr) minmax(0,1fr) minmax(0,1.23fr); }
.summary > section, .lower > section { display:flex; flex-direction:column; }
.summary > section { justify-content:space-between; min-height:172px; gap:13px; }
.balance-art { border-color:transparent; color:var(--green); container-type:inline-size; }
.balance-art h2 { font: 600 16px var(--display); letter-spacing:0; }
.balance-art .icon-btn { width:30px; height:30px; }
.amount { display:flex; align-items:flex-start; gap:4px; margin:-17px 0 auto; flex-wrap:wrap; }
.amount strong { font: 650 clamp(27px,15cqw,44px)/1.1 var(--display); letter-spacing:-.035em; }
.amount strong.long { font-size:clamp(18px,8cqw,29px); overflow-wrap:anywhere; }
.balance-actions { display:grid; grid-template-columns:1fr 1fr; gap:12px; }
.balance-actions .btn { padding-inline:6px; }
.balance-actions .light svg { color: #57a02c; }
.metrics { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:10px; flex:1; }
.metrics > div { display:flex; flex-direction:column; justify-content:space-between; border:1px solid #edf0ef; border-radius:12px; padding:clamp(9px,.75vw,15px); gap:8px; container-type:inline-size; }
.name { display:flex; align-items:center; color:#58605d; gap:6px; font-size:13px; text-transform:capitalize; }
.name svg { width:25px; height:25px; padding:4px; color:#6bb93b; border-radius:7px; border:1px solid var(--line); box-shadow:0 1px 4px #062f2807; }
.metric { display:flex; flex-wrap:wrap; align-items:center; gap:4px; color:var(--green); }
.metric strong { font: 650 clamp(17px,14.5cqw,24px)/1.15 var(--display); letter-spacing:-.03em; overflow-wrap:anywhere; }
.delta { display:inline-block; color:#34752e; background:#effbe7; font-size:10px; padding:2px 5px; border-radius:8px; }
.delta.negative { background:#fef2ee; color:#ad4824; }
.score .icon-btn, .recent .icon-btn { border-radius:8px; width:32px; height:32px; }
.score p { font-size:11px; color:var(--muted); }
.rating { display:flex; justify-content:space-between; align-items:center; gap:6px; font: 500 clamp(21px,1.8vw,31px)/1.2 var(--display); color:var(--green); margin-top:4px; }
.meter { height:26px; border-radius:5px; background: var(--lime); overflow:hidden; }
.meter span { display:block; background:var(--green); border-radius:5px; height:100%; box-shadow:6px 0 0 white; }
.meter.blank { background:var(--line); }
.lower .section-head { flex-wrap:wrap; }
.switch { display:flex; }
.switch button { flex:1; border-bottom:2px solid var(--line); padding:5px 3px 9px; font-weight:600; color:var(--muted); font-size:12px; }
.switch button[aria-pressed=true] { color:var(--green); border-color:var(--lime); }
dialog { width:min(92vw,450px); color:var(--ink); padding:24px; }
dialog p { margin-top:15px; line-height:1.7; }
dialog::backdrop { background:#062f2844; }
@container(max-width:130px) {
  .metric { flex-direction:column; align-items:flex-start; }
}
@media(max-width:1220px) {
  .summary { grid-template-columns:minmax(0,1.24fr) minmax(0,2fr) minmax(0,1.14fr); }
  h2 { font-size:16px; }
  .metrics { gap:6px; }
  .name { gap:4px; font-size:12px; }
  .metrics > div { padding:8px; }
  .lower {grid-template-columns:minmax(0,1.8fr) minmax(0,1fr) minmax(0,1.27fr);}
}
@media(max-width:1120px) {
  .lower { grid-template-columns:repeat(2,minmax(0,1fr)); }
  .recent { grid-column:1/-1; }
}
@media(max-width:930px) {
  .summary { grid-template-columns:minmax(0,1fr) minmax(0,1fr); }
  .highlights { grid-row:2; grid-column:1/-1; }
  .summary .highlights { min-height:155px; }
}
@media(max-width:760px) {
  .overview { grid-template-columns:minmax(0,1fr); }
}
@media(max-width:680px) {
  .summary { display:flex; overflow-x:auto; scroll-snap-type:x mandatory; scrollbar-width:thin; scrollbar-color:#d3ded6 transparent; padding-bottom:5px; }
  .summary > section { scroll-snap-align:start; flex:0 0 90%; }
  .summary .highlights { flex-basis:max(90%,338px); }
  .metrics > div { padding:7px; }
  .name svg { width:20px; height:20px; padding:2px; }
  .lower { grid-template-columns:minmax(0,1fr); }
  .recent h2 { flex:1 1 100%; }
  .recent .section-head { justify-content:flex-start; }
}
</style>
