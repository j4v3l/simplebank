<script setup lang="ts">
import { Download, Search, SlidersHorizontal } from '@lucide/vue'
import { monthsAgo, today, type Filters } from '~/lib/finance'

const props = defineProps<{ count: number, report?: boolean, selected?: number }>()
defineEmits<{ download: [] }>()
const model = defineModel<Filters>({ required: true })
const { bank, currency } = useBank()
const categories = computed(() => [...new Set(bank.value.entries.map(e => e.category))].sort())
const periods = [
  { value: '', label: 'All time' }, { value: '0', label: 'This month' },
  { value: '2', label: 'Last 3 months' }, { value: '11', label: 'Last 12 months' },
  { value: 'custom', label: 'Custom dates' },
]
const categoryOptions = computed(() => [
  { value: '', label: 'All categories' },
  ...categories.value.map(cat => ({ value: cat, label: cat })),
])
const accounts = computed(() => [
  ...(!props.report ? [{ value: 0, label: 'All accounts' }] : []),
  ...bank.value.accounts.map(a => ({ value: a.id, label: a.currency + ' wallet', currency: a.currency })),
])
const period = ref(model.value.to || model.value.from ? 'custom' : '')
const dates = ref(period.value === 'custom')
function changePeriod() {
  dates.value = period.value === 'custom'
  if (!dates.value) {
    model.value.from = period.value === '' ? '' : monthsAgo(Number(period.value))
    model.value.to = period.value === '' ? '' : today()
  }
}
function selectWallet() {
  const next = bank.value.accounts.find(a => a.id === model.value.account)
  if (next) currency.value = next.currency
}
watch(() => [model.value.from, model.value.to], () => {
  if (model.value.to && model.value.to !== today()) {
    period.value = 'custom'
    dates.value = true
  }
})
</script>

<template>
  <div class="fin-stack fin-compact">
    <header class="fin-row">
      <div class="fin-actions">
        <h2>{{ report ? 'Activity report' : 'Recent transactions' }}</h2>
        <slot />
      </div>
      <div class="fin-actions">
        <BankSelect v-model="period" label="Date range" :options="periods" @change="changePeriod" />
        <button class="icon-btn" aria-label="Toggle date filters" :aria-expanded="dates" @click="dates = !dates">
          <SlidersHorizontal />
        </button>
      </div>
    </header>
    <div class="filters">
      <label class="search-field">
        <input v-model="model.q" type="search" placeholder="Search transactions" aria-label="Search transactions">
        <Search :size="16" />
      </label>
      <BankSelect v-model="model.category" label="Category" :options="categoryOptions" />
      <BankSelect v-model="model.account" label="Filter by wallet" :options="accounts" @change="selectWallet" />
      <button class="btn small" :disabled="!count" @click="$emit('download')">
        <Download :size="15" />{{ selected ? 'Download (' + selected + ')' : 'Download CSV' }}
      </button>
    </div>
    <div v-if="dates" class="fin-actions">
      <div class="field">From (UTC)
        <BankDate v-model="model.from" label="From (UTC)" :max="model.to || today()" @input="period = 'custom'" />
      </div>
      <div class="field">Through (UTC)
        <BankDate v-model="model.to" label="Through (UTC)" :min="model.from" :max="today()" @input="period = 'custom'" />
      </div>
      <button class="btn small outline" @click="period = ''; changePeriod()">Clear dates</button>
    </div>
    <p v-if="model.from && model.to && model.from > model.to" class="fin-error">Start date must be before or equal to end date.</p>
  </div>
</template>

<style scoped>
.filters { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.filters .btn { margin-left: auto; }
.search-field { display: flex; align-items: center; position: relative; width: 240px; }
.search-field input { background: #f6f7f6; padding: 8px 36px 8px 11px; font-size: 12px; border-radius: 9px; }
.search-field svg { position: absolute; right: 12px; color: var(--green); }

@media(max-width:680px) {
  header > .fin-actions:last-child { flex-wrap: nowrap; }
  .filters { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .search-field, .filters .btn { grid-column: 1 / -1; width: 100%; }
  .field { flex: 1 1 130px; }

  .search-field input, .filters :deep(.picker) { min-height: 39px; font-size: 14px; }
}
</style>
