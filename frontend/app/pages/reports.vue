<script setup lang="ts">
const { currency } = useBank()
const { rows, filters, selected, download, totals, points, focus } = useActivity(true)
const categories = [{ value: false, label: 'Expenses' }, { value: true, label: 'Income' }]
const showIncome = ref(false)
</script>

<template>
  <div class="fin-stack">
    <section class="panel fin-stack">
      <ActivityFilters v-model="filters" report :count="rows.length" :selected="selected.length" @download="download" />
      <ActivitySummary :totals="totals" :currency="currency" />
      <p class="fin-quiet">Savings equal income minus expenses in this {{ currency }} wallet. Exchanges appear in activity and exports only.</p>
    </section>
    <div class="insights">
      <section class="panel fin-stack">
        <header class="fin-row">
          <h2>Cash flow</h2>
          <div class="fin-actions fin-quiet"><span>Income</span><span>Expenses</span></div>
        </header>
        <CashLines :points="points" :currency="currency" />
      </section>
      <section class="panel fin-stack">
        <div class="fin-row">
          <h2>By category</h2>
          <BankSelect v-model="showIncome" label="Report by category" :options="categories" />
        </div>
        <CategoryDonut :rows="focus" :currency="currency" :income="showIncome" />
      </section>
    </div>
    <section class="panel fin-stack">
      <h2>Transactions in this report</h2>
      <ActivityTable v-model:selected="selected" :rows="rows" />
    </section>
  </div>
</template>

<style scoped>
.insights { display: grid; grid-template-columns: 1.9fr 1fr; gap: var(--gap); }
.fin-actions span::before { display: inline-block; content: ''; background: #87ce5c; width: 9px; height: 9px; border-radius: 50%; margin-right: 6px; }
.fin-actions span + span::before { background: var(--green); }
@media(max-width:800px) { .insights { grid-template-columns: 1fr; } }
</style>
