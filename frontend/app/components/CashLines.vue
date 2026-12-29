<script setup lang="ts">
import type { Point } from '~/lib/finance'

const props = defineProps<{ points: Point[], currency: string, balance?: boolean }>()
const id = useId()
const active = ref<number>()
const point = computed(() => active.value === undefined ? null : props.points[active.value])
const max = computed(() => Math.max(1, ...props.points.map(p => props.balance ? p.balance : Math.max(p.income, p.expense))))
const steps = computed(() => Math.max(props.points.length - 1, 1))
const x = (i: number) => props.points.length === 1 ? 50 : i / steps.value * 100
const y = (value: number) => 100 - 94 * value / max.value
const axis = computed(() => new Intl.NumberFormat('en-US', {
  style: 'currency', currency: props.currency, notation: 'compact', maximumFractionDigits: 1
}))
const tracks = computed(() => props.balance ? (['balance'] as const) : (['expense', 'income'] as const))
const colors = { income: '#87ce5c', expense: '#062f28', balance: '#87ce5c' }

function line(key: 'income' | 'expense' | 'balance') {
  return props.points.map((p, i) => {
    const prev = props.points[i - 1]
    if (!prev) return 'M' + x(i) + ' ' + y(p[key])
    const middle = (x(i) + x(i - 1)) / 2
    return ['C', middle, y(prev[key]), middle, y(p[key]), x(i), y(p[key])].join(' ')
  }).join(' ')
}

function pointLabel(p: Point) {
  if (props.balance) return p.label + ' balance ' + money(p.balance, props.currency)
  return p.label + ' income ' + money(p.income, props.currency) + ', expenses ' + money(p.expense, props.currency)
}
</script>

<template>
  <div v-if="points.some(p => balance ? p.balance : p.income || p.expense)" class="chart" @pointerleave="active = undefined">
    <div class="axis" aria-hidden="true">
      <span v-for="i in 5" :key="i">{{ axis.format(max * (5 - i) / 400) }}</span>
    </div>
    <div class="plot">
      <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
        <defs>
          <linearGradient :id="id" x1="0" y1="0" x2="0" y2="1">
            <stop stop-color="#b6ec92" stop-opacity=".36" />
            <stop offset="1" stop-color="#b6ec92" stop-opacity=".02" />
          </linearGradient>
        </defs>
        <path
          v-for="(_, i) in points" :key="i" :d="'M' + x(i) + ' 0 V100'" vector-effect="non-scaling-stroke"
              :stroke="i === active ? '#8fd26b' : '#e9eeeb'" stroke-dasharray="3,4" />
        <path v-if="points.length > 1" :d="line(balance ? 'balance' : 'income') + ' L100 100 H0 Z'" :fill="'url(#' + id + ')'" />
        <path v-for="key in tracks" :key="key" :d="line(key)" vector-effect="non-scaling-stroke" :stroke="colors[key]" stroke-width="2" fill="none" />
      </svg>
      <button
        v-for="(p,i) in points" :key="i" class="hit" :aria-label="pointLabel(p)"
              :style="{ left: x(i) + '%', width: (100 / steps) + '%' }"
              @pointerenter="active = i" @focus="active = i" @blur="active = undefined" @click="active = i">
        <template v-if="active === i || points.length === 1">
          <span v-for="key in tracks" :key="key" class="dot" :style="{ top: y(p[key]) + '%', background: colors[key] }" />
        </template>
        <span v-if="i % Math.ceil(points.length / 12) === 0" class="xtick" :class="{ minor: i % (Math.ceil(points.length / 12)*2) }">
          {{ p.label }}
        </span>
      </button>
      <div v-if="point && active !== undefined" aria-hidden="true" class="tip" :style="{ left: 'clamp(70px,' + x(active) + '%,100% - 70px)' }">
        <span>{{ point.label }}</span>
        <strong v-if="balance">{{ money(point.balance,currency) }}</strong>
        <template v-else>
          <span>Income <strong>{{ money(point.income, currency) }}</strong></span>
          <span>Expenses <strong>{{ money(point.expense, currency) }}</strong></span>
        </template>
      </div>
    </div>
  </div>
  <div v-else class="fin-empty">No activity for this period.</div>
</template>

<style scoped>
.chart { display: flex; flex: 1; gap: 18px; min-height: 180px; margin: 4px 16px 27px 0; container-type: inline-size; color: var(--muted); font-size: 11px; }
.axis { display: flex; flex-direction: column; justify-content: space-between; align-items: start; padding-top: 6px; margin-bottom: -6px; }
.plot { position: relative; flex: 1; min-width: 0; }
svg { width: 100%; height: 100%; overflow: visible; position: absolute; inset: 0; }
.hit { position: absolute; height: 100%; top: 0; transform: translateX(-50%); max-width: 60px; cursor: crosshair; }
.hit:focus-visible { outline-width: 1px; }
.hit:first-of-type:not(:only-of-type) { transform: none; }
.hit:first-of-type:not(:only-of-type) span { left: 0; }
.hit:last-of-type:not(:only-of-type) { transform: translateX(-100%); }
.hit:last-of-type:not(:only-of-type) span { left: 100%; }
.xtick, .dot { position: absolute; left: 50%; transform: translate(-50%, -50%); }
.xtick { top: calc(100% + 18px); white-space: nowrap; font-size: 10px; }
.dot { width: 11px; height: 11px; border-radius: 50%; border: 2px solid white; }
.tip { position: absolute; top: 28%; transform: translateX(-50%); padding: 12px; width: max-content; max-width: min(100%, 170px); background: rgb(255 255 255 / 93%); border: 1px solid var(--line); border-radius: 12px; display: grid; gap: 6px; color: var(--muted); box-shadow: 0 6px 22px #0c271417; pointer-events: none; }
.tip span { display: flex; gap: 8px; justify-content: space-between; flex-wrap: wrap; }
.tip strong { color: var(--green); }
@container(max-width:520px) { .minor { display: none; } }
</style>
