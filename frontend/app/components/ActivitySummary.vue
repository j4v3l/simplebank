<script setup lang="ts">
import { CircleDollarSign, PiggyBank, TrendingDown, TrendingUp, Wallet } from '@lucide/vue'
import type { Point } from '~/lib/finance'

const props = defineProps<{ totals: { expense: number, income: number, savings: number }, currency: string, points?: Point[] }>()
const cards = computed(() => {
  const recent = props.points?.at(-1)
  const prior = props.points?.at(-2)
  return (['expense', 'savings', 'income'] as const).map((key, i) => {
    const value = (p: Point) => key === 'savings' ? p.income - p.expense : p[key]
    const delta = recent && prior && value(prior) ? (value(recent) - value(prior)) / Math.abs(value(prior)) * 100 : null
    return {
      value: money(props.totals[key], props.currency),
      icon: [CircleDollarSign, Wallet, PiggyBank][i],
      title: ['Total expenses', 'Total savings', 'Total income'][i],
      comparison: recent?.label + ' compared with ' + prior?.label,
      delta: delta ? recent?.label + ' ' + Math.abs(delta).toFixed(1) + '%' : '',
      down: delta && delta < 0,
      warning: delta && (key === 'expense' ? delta > 0 : delta < 0)
    }
  })
})
</script>

<template>
  <div class="fin-metrics">
    <div v-for="item in cards" :key="item.title" class="fin-card">
      <span class="fin-icon"><component :is="item.icon" :size="17" /></span>
      <span v-if="item.delta" class="trend" :class="{ warning: item.warning }" :title="item.comparison">
        <TrendingDown v-if="item.down" :size="12" aria-label="Down" /><TrendingUp v-else :size="12" aria-label="Up" />
        {{ item.delta }}
      </span>
      <strong class="fin-amount">{{ item.value }}</strong>
      <span class="fin-quiet">{{ item.title }}</span>
    </div>
  </div>
</template>

<style scoped>
.trend { display: inline-flex; gap: 5px; align-items: center; align-self: start; font-size: 10px; background: #effbe7; color: #34752e; border-radius: 9px; padding: 3px 6px; }
.warning { color: #ad4824; background: #fef2ee; }
@media(max-width:550px) { .trend { display: none; } }
</style>
