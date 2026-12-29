<script setup lang="ts">
import type { Entry } from '~/types'
const props = defineProps<{ rows: Entry[], currency: string, balance: number }>()
const now = new Date()
const periods = [12, 6, 3].map(value => ({ value, label: value + ' months' }))
const count = ref(12)
const months = computed(() => monthSeries(props.rows, now, count.value))
const ceiling = computed(() => {
  const top = Math.max(1, ...months.value.flatMap(m => [m.income, m.expense]))
  const unit = 10 ** Math.floor(Math.log10(top))
  return Math.ceil(top / unit) * unit
})
const label = new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 2 })
const monthName = (month: string) => new Date(month + '-01T00:00:00Z').toLocaleDateString('en-US', { month: 'short', timeZone: 'UTC' })
</script>

<template>
  <section class="panel cash">
    <div class="section-head">
      <h2>Cashflow</h2>
      <BankSelect v-model="count" label="Cash flow period" :options="periods" />
    </div>
    <div class="cash-head">
      <div><p>Total balance</p><strong>{{ money(balance, currency) }}</strong></div>
      <span>Income</span><span>Expense</span>
    </div>
    <div v-if="months.some(m => m.income || m.expense)" class="chart">
      <div v-for="y of [1,0.5,0,-0.5,-1]" :key="y" class="line" :style="{ top: (1 - y) * 50 + '%' }">
        <span>{{ label.format(y * ceiling / 100) }}</span>
      </div>
      <button
        v-for="m in months" :key="m.month" class="column"
        :aria-label="m.month + ' income ' + money(m.income,currency) + ', expense ' + money(m.expense,currency)"
      >
        <span class="income" :style="{height:m.income / ceiling * 50 + '%'}" />
        <span class="out" :style="{height:m.expense / ceiling * 50 + '%'}" />
        <span class="month">{{ monthName(m.month) }}</span>
        <span class="point">
          {{ monthName(m.month) }} {{ m.month.slice(0,4) }}
          <span>Income <b>{{ money(m.income,currency) }}</b></span>
          <span>Expense <b>{{ money(m.expense,currency) }}</b></span>
        </span>
      </button>
    </div>
    <div v-else class="fin-empty">Your cash flow will appear once funds move in or out of this wallet.</div>
  </section>
</template>

<style scoped>
.cash { display:flex; flex-direction:column; min-height:320px; container-type:inline-size; }
.cash-head { display:flex; align-items: center; flex-wrap:wrap; gap:6px 18px; color: var(--green); font-size: 12px; font-weight:600; }
.cash-head div { margin-right:auto; }
.cash-head p { color: var(--muted); font-size:11px; font-weight:500; }
.cash-head strong { font: 650 25px/1.4 var(--heading); letter-spacing:-.045em; overflow-wrap:anywhere; }
.cash-head span::before { content:''; display:inline-block; width:9px; height:9px; background:var(--green); border-radius:2px; margin-right:5px; }
.cash-head span:last-child::before { background:var(--lime); }
.chart { position:relative; display:flex; flex:1; min-height:146px; margin: 6px 0 29px 34px; font-size:11px; }
.line { position:absolute; width:100%; height:1px; background: var(--line); pointer-events:none; }
.line span { position:absolute; left:-35px; top:0; transform: translateY(-50%); font-size:10px; color:#4e5853; }
.column { position:relative; flex:1; display:flex; justify-content:center; cursor:help; }
.column .income, .column .out { position:absolute; width:62%; border-radius:4px 4px 0 0; background:var(--green); bottom:50%; max-width:44px; }
.column .out { top:50%; bottom:auto; border-radius:0 0 4px 4px; background:var(--lime); }
.month { position:absolute; top:calc(100% + 12px); }
.point { position:absolute; z-index:1; bottom:92%; white-space:nowrap; padding:10px; font-size:11px; text-align:left; border-radius:10px; color:var(--muted); background:#fff; border:1px solid var(--line); box-shadow: 0 3px 10px #13271f12; display:none; pointer-events:none; }
.point span { display:flex; gap:12px; justify-content:space-between; margin-top:4px; }
.point b { color:var(--ink); }
.column:is(:hover,:focus) .point { display:block; }
.column:is(:hover,:focus) { background: #c8fbaa44; }
.column:nth-child(-n+9) .point { left:0; }
.column:nth-last-child(-n+4) .point { right:0; left:auto; }
@container(max-width:410px) {
  .month { font-size:9px; }
  .cash-head { font-size:10px; gap: 5px 9px; }
  .cash-head strong { font-size:21px; }
  .chart { min-height:120px; }
  .column .income, .column .out { width:72%; }
}
</style>
