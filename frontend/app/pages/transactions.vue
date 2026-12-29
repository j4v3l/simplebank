<script setup lang="ts">
import { ArrowDownRight, ArrowUpRight, Plus } from '@lucide/vue'
const { bank, currency, account, open, walletOptions } = useBank()
const { rows, filters, selected, totals, points, download } = useActivity()
const wallets = computed(() => new Map(bank.value.accounts.map(a => [a.id, a])))
const pending = computed(() => bank.value.invoices.filter(i => i.status === 'pending' && i.kind === 'request').length)
</script>

<template>
  <div class="fin-stack fin-compact">
    <div class="overview">
      <section class="panel fin-stack summary">
        <div class="pair">
          <div class="fin-stack fin-card balance">
            <div class="fin-row">
              <h3>Total balance</h3>
              <BankSelect v-model="currency" label="Summary wallet" :options="walletOptions" />
            </div>
            <strong class="fin-amount">{{ money(account?.balance ?? 0, currency) }}</strong>
            <div class="quick-actions">
              <button class="btn small outline" @click="open('transfer')"><Plus :size="14" />Transfer</button>
              <button class="btn small lime" @click="open('request')"><Plus :size="14" />Request</button>
            </div>
          </div>
          <div class="fin-stack fin-card cards">
            <div class="fin-row">
              <h3>Your cards</h3>
              <button aria-label="Issue virtual card" class="icon-btn" @click="open('card')"><Plus /></button>
            </div>
            <div v-if="bank.cards.length" class="strip">
              <button
                v-for="(card, i) in bank.cards" :key="card.id" class="mini-card" :class="{ dark: i % 2 === 0 }"
                :aria-label="'Manage card ending in ' + card.last_four" @click="open('edit-card', card.id)"
              >
                <span class="card-value">{{ money(wallets.get(card.account_id)?.balance ?? 0, wallets.get(card.account_id)?.currency) }}</span>
                <span>•••• {{ card.last_four }} <b>{{ card.frozen ? 'Frozen' : wallets.get(card.account_id)?.currency }}</b></span>
              </button>
            </div>
            <button v-else class="new-card" @click="open('card')">Issue a virtual card</button>
          </div>
        </div>
        <ActivitySummary :totals="totals" :currency="currency" :points="points" />
      </section>
      <section class="panel fin-stack">
        <header class="fin-row">
          <h2>Cash flow</h2>
          <span class="fin-quiet">{{ currency }} · {{ filters.from || filters.to ? 'Selected dates' : 'All time' }}</span>
        </header>
        <div class="fin-card cash">
          <div><span class="fin-icon"><ArrowDownRight :size="16" /></span><div>Income<strong>{{ money(totals.income, currency) }}</strong></div></div>
          <div><span class="fin-icon"><ArrowUpRight :size="16" /></span><div>Expenses<strong>{{ money(totals.expense, currency) }}</strong></div></div>
        </div>
        <CashLines :points="points" :currency="currency" />
      </section>
    </div>
    <section class="panel fin-stack">
      <ActivityFilters v-model="filters" :count="rows.length" :selected="selected.length" @download="download">
        <NuxtLink v-if="pending" class="pending" to="/invoices?kind=request">
          {{ pending }} pending {{ pending === 1 ? 'request' : 'requests' }} <ArrowUpRight :size="15" />
        </NuxtLink>
      </ActivityFilters>
      <ActivityTable v-model:selected="selected" :rows="rows" />
    </section>
  </div>
</template>

<style scoped>
.overview { display: grid; grid-template-columns: minmax(435px,43fr) minmax(0,57fr); gap: var(--gap); }
.summary { padding: 15px; }
.pair { display: grid; grid-template-columns: 1.2fr minmax(0,1fr); gap: var(--gap); flex: 1; }
.balance, .cards { justify-content: space-between; }
.balance :deep(.picker) { font-size: 11px; padding: 5px 7px; min-height: 30px; }
.quick-actions { display: flex; flex-wrap: wrap; gap: 6px; }
.quick-actions button { flex: 1; font-size: 11px; padding: 6px; }
.strip { display: flex; gap: 8px; overflow-x: auto; margin-right: -12px; padding-right: 12px; mask-image: linear-gradient(to right, black calc(100% - 12px), transparent); padding-bottom: 4px; scrollbar-width: thin; scroll-snap-type: x mandatory; }
.mini-card { position: relative; isolation: isolate; overflow: hidden; flex: 0 0 86%; display: flex; flex-direction: column; gap: 23px; justify-content: space-between; padding: 13px; border-radius: 12px; scroll-snap-align: start; text-align: left; background: #f5f7f6; color: var(--green); font: 600 16px var(--heading); letter-spacing: -.03em; }
.mini-card::before { content: ''; position: absolute; inset: 0; background: url('/ribbon.svg') center / cover; opacity: .13; z-index: -1; }
.mini-card.dark { background: linear-gradient(125deg,#062f28,#114e43); color: white; }
.mini-card:hover { box-shadow: inset 0 0 0 2px #73c759; }
.card-value { overflow-wrap: anywhere; }
.mini-card span:last-child { display: flex; align-items: center; gap: 8px; justify-content: space-between; font: 600 10px var(--font); }
.mini-card.dark b { color: var(--lime); }
.mini-card:focus-visible { outline-offset: -3px; }
.cards .icon-btn { width: 27px; height: 27px; border-radius: 50%; border: 1px dashed #82908a; }
.new-card { background: #f5faf3; border-radius: 10px; min-height: 80px; font-size: 12px; color: var(--green); }
.cash { display: flex; font-size: 12px; color: var(--muted); }
.cash > div { display: flex; align-items: center; gap: 10px; flex: 1; min-width: 0; }
.cash strong { display: block; color: var(--green); font: 650 16px var(--heading); overflow-wrap: anywhere; }
.cash > div + div { border-left: 1px solid var(--line); padding-left: 12px; }
.cash .fin-icon { width: 26px; height: 26px; background: #86cf5b; }
.cash > div + div .fin-icon { color: white; background: var(--green); }
.pending { color: #23533d; background: #eefae8; display: inline-flex; gap: 5px; align-items: center; font-size: 11px; font-weight: 650; padding: 6px 10px; border-radius: 18px; }
.pending:hover { background: #daf6ce; }
@media(max-width:900px), (min-width:1041px) and (max-width:1130px) {
  .overview { grid-template-columns: 1fr; }
  .mini-card { flex-basis: 135px; }
}
@media(max-width:550px) {
  .pair { grid-template-columns: 1fr; }
  .cash .fin-icon { display: none; }
}
</style>
