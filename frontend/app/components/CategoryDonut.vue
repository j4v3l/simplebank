<script setup lang="ts">
import type { Entry } from '~/types'

const props = defineProps<{ rows: Entry[], currency: string, income?: boolean }>()
const colors = ['#062f28', '#9fe870', '#e5efe0', '#d3d9d6', '#87958f']
const totals = computed(() => {
  const byCategory = new Map<string, number>()
  for (const row of props.rows) {
    if (row.kind === 'exchange' || (props.income ? row.amount <= 0 : row.amount >= 0)) continue
    byCategory.set(row.category, (byCategory.get(row.category) ?? 0) + Math.abs(row.amount))
  }
  const sorted = Array.from(byCategory).sort((a,b) => b[1] - a[1])
  if (sorted.length > 5) {
    const rest = sorted.splice(4)
    sorted.push(['Remaining', rest.reduce((sum, [,amount]) => sum + amount, 0)])
  }
  const total = sorted.reduce((sum, [,amount]) => sum + amount, 0)
  let offset = 0
  const data = sorted.map(([name,amount], i) => {
    const percent = amount / total * 100
    const start = offset
    offset += percent
    return { name, amount, percent, start, color: colors[i] }
  })
  return { total, data }
})
</script>

<template>
  <div v-if="totals.total" class="breakdown">
    <div class="donut">
      <svg viewBox="0 0 100 100" aria-hidden="true">
        <circle
          v-for="(item,i) of totals.data" :key="i" cx="50" cy="50" r="42" :stroke="item.color" fill="none"
          stroke-width="12" pathLength="100" :stroke-dasharray="Math.max(item.percent - (totals.data.length > 1 ? 0.7 : 0),0.1) + ' 100'"
          :stroke-dashoffset="-item.start" transform="rotate(-90 50 50)"
        />
      </svg>
      <div>Total {{ income ? 'income' : 'expense' }}<strong>{{ money(totals.total, currency) }}</strong></div>
    </div>
    <div class="legend">
      <div v-for="(item,i) of totals.data" :key="i" class="legend-row">
        <span :style="{background:item.color,color: i === 0 ? '#fff' : 'var(--green)'}">{{ Math.round(item.percent) }}%</span>
        <span>{{ item.name }}</span>
        <strong>{{ money(item.amount,currency) }}</strong>
      </div>
    </div>
  </div>
  <div v-else class="fin-empty">No {{ income ? 'income' : 'expenses' }} recorded for this period.</div>
</template>

<style scoped>
.breakdown { container-type:inline-size; display:flex; flex-wrap:wrap; align-items:center; justify-content:center; gap:16px; min-width:0; flex:1; }
.donut { position:relative; width:min(74%,164px); aspect-ratio:1; }
.donut svg { width:100%; display:block; }
.donut div { position:absolute; inset:0; display:flex; flex-direction:column; align-items:center; justify-content:center; gap:2px; color:var(--muted); font-size:10px; text-align:center; }
.donut strong { color:var(--green); font:650 17px/1.2 var(--heading); letter-spacing:-.04em; max-width:71%; overflow-wrap:anywhere; }
.legend { display:grid; gap:8px; flex:1 1 204px; }
.legend-row { display:flex; align-items:center; gap:8px; font-size:12px; color:var(--green); overflow-wrap:anywhere; }
.legend-row span:first-child { border-radius:7px; padding:5px; min-width:32px; text-align:center; font-size:10px; font-weight:700; }
.legend-row strong { flex:none; max-width:50%; margin-left:auto; font-weight:650; text-align:right; }
@container(max-width:236px) {
  .legend-row { font-size:11px; gap:6px; }
  .donut strong { font-size:15px; }
}
</style>
