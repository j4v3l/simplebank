<script setup lang="ts">
import { ArrowLeftRight, RefreshCw } from '@lucide/vue'
import type { Quote } from '~/types'

const props = defineProps<{ embedded?: boolean }>()
const { bank, account, open, api, refresh, close, notify } = useBank()
const { post, pending, failure } = usePosting()
const source = ref(0)
const target = ref(0)
const amount = ref('100.00')
const quote = ref<Quote>()
const checking = ref(false)
const refreshing = ref(false)
const review = ref(false)
const from = computed(() => bank.value.accounts.find(a => a.id === source.value))
const to = computed(() => bank.value.accounts.find(a => a.id === target.value))
const params = computed(() => ({ account_id: source.value, to_account_id: target.value, amount: cents(amount.value) }))
const walletChoices = (exclude: number) => bank.value.accounts.map(a => ({
  value: a.id, label: a.currency, currency: a.currency, disabled: a.id === exclude,
  detail: money(a.balance, a.currency),
}))
const hasPair = computed(() => bank.value.accounts.length > 1)
const affordable = computed(() => params.value.amount <= (from.value?.balance ?? 0))

watch([() => account.value?.id, hasPair], ([id]) => {
  source.value = id ?? 0
  target.value = bank.value.accounts.find(item => item.id !== source.value && item.currency === 'GBP')?.id
    ?? bank.value.accounts.find(item => item.id !== source.value)?.id ?? 0
}, { immediate: true })

watch([params, () => bank.value.rates], ([body, rates], _, onCleanup) => {
  quote.value = undefined
  failure.value = ''
  review.value = false
  checking.value = false
  if (!body.to_account_id || !rates || !body.account_id) return
  if (!(body.amount > 0) || body.amount > 1_000_000_000) {
    failure.value = 'Enter an amount between 0.01 and 10,000,000.00.'
    return
  }
  let stale = false
  checking.value = true
  const timer = setTimeout(async () => {
    try {
      const result = await api<Quote>('/bank/quote', body)
      if (!stale) quote.value = result
    } catch (error) {
      if (!stale) failure.value = (error as Error).message
    } finally {
      if (!stale) checking.value = false
    }
  }, 200)
  onCleanup(() => {
    stale = true
    clearTimeout(timer)
  })
}, { immediate: true })

function swap() {
  const temp = source.value
  source.value = target.value
  target.value = temp
}

async function retryRates() {
  refreshing.value = true
  failure.value = ''
  try {
    await api('/bank/rates', {})
    await refresh()
  } catch (error) {
    await refresh().catch(() => undefined)
    failure.value = (error as Error).message
  } finally {
    refreshing.value = false
  }
}

async function convert() {
  if (!quote.value || !affordable.value) return
  if (!review.value) {
    review.value = true
    return
  }
  const { rate, received, date } = quote.value
  const result = await post('exchange', { ...params.value, rate, received, date })
  if (result) {
    review.value = false
    notify(result.message)
    if (props.embedded) close()
    return
  }
  const error = failure.value
  await refresh().catch(() => undefined)
  review.value = false
  failure.value = error
}
</script>

<template>
  <section class="exchange fin-stack fin-compact" :class="{ panel: !embedded }">
    <header class="fin-row">
      <h2 v-if="!embedded">Exchange</h2>
      <button class="refresh fin-quiet" :disabled="refreshing || pending" @click="retryRates">
        <RefreshCw :size="13" /> {{ refreshing ? 'Checking…' : 'Refresh rates' }}
      </button>
    </header>
    <div v-if="!hasPair" class="fin-empty">
      <span class="fin-icon"><ArrowLeftRight :size="17" /></span>
      <p>Open a second wallet to exchange currencies.</p>
      <button class="btn lime small" @click="open('account')">Open a wallet</button>
    </div>
    <div v-else-if="!bank.rates" class="fin-empty">
      <p>Exchange is paused until rates are available. Your balance is unchanged.</p>
      <button class="btn small outline" :disabled="refreshing" @click="retryRates">Retry</button>
    </div>
    <form v-else-if="from && to" class="fin-card fin-stack" @submit.prevent="convert">
      <p class="fin-quiet">
        {{ quote ? '1 ' + from.currency + ' = ' + Number(quote.rate.toPrecision(6)) + ' ' + to.currency : checking ? 'Getting quote…' : 'Quote unavailable' }}
      </p>
      <div class="pairs">
        <BankSelect v-model="source" label="From wallet" :options="walletChoices(target)" variant="exchange" :disabled="pending || review" />
        <button type="button" class="icon-btn" aria-label="Swap currencies" :disabled="pending || review" @click="swap">
          <ArrowLeftRight />
        </button>
        <BankSelect v-model="target" label="To wallet" :options="walletChoices(source)" variant="exchange" :disabled="pending || review" />
      </div>
      <div>
        <label class="fin-amount">
          <span aria-hidden="true">{{ money(0,from.currency).split('0')[0] }}</span>
          <input v-model.trim="amount" inputmode="decimal" aria-label="Amount to exchange" placeholder="0.00" :disabled="pending || review">
        </label>
        <p class="fin-quiet" :class="{ 'fin-error': quote && !affordable }">Available · {{ money(from.balance, from.currency) }}</p>
      </div>
      <div class="received">
        <div><span>Fee</span>{{ money(0, from.currency) }}</div>
        <div><span>You receive</span>{{ quote ? money(quote.received, to.currency) : '—' }}</div>
      </div>
      <small class="fin-quiet">
        {{ quote?.source ?? bank.rates.source }} · {{ quote?.date ?? bank.rates.date }}
        <b v-if="quote?.cached ?? bank.rates.cached"> · Cached</b>
      </small>
      <div class="fin-row">
        <button v-if="review" class="btn small outline" type="button" :disabled="pending" @click="review = false">Edit</button>
        <button class="btn lime small" type="submit" :disabled="!quote || pending || !affordable || refreshing">
          {{ pending ? 'Exchanging…' : review ? 'Confirm exchange' : 'Exchange' }}
        </button>
      </div>
    </form>
    <p v-if="failure" class="fin-error" role="alert">{{ failure }}</p>
  </section>
</template>

<style scoped>
.exchange { gap: 12px; container-type: inline-size; }
.refresh { display: flex; gap: 5px; align-items: center; font-size: 11px; }
.refresh:hover { color: var(--green); }
form { text-align: center; flex: 1; justify-content: space-between; gap: 11px; }
.pairs { display: grid; grid-template-columns: 1fr auto 1fr; align-items: center; gap: 7px; }
.icon-btn { width: 32px; height: 32px; border-radius: 50%; color: #4a9637; box-shadow: 0 2px 5px #1824190c; }
label { display: flex; align-items: center; justify-content: center; font-size: 24px; }
input { width: 7ch; field-sizing: content; max-width: 80%; min-width: 3ch; padding: 3px 1px; border: none; letter-spacing: inherit; }
@supports(field-sizing: content) { input { width: auto; } }
input:hover:not(:disabled) { background: #f6f8f6; }
p.fin-error { color: #af263b; }
.received { border: 1px solid var(--line); display: flex; justify-content: space-between; text-align: left; gap: 8px; border-radius: 9px; padding: 8px 12px; font-weight: 700; flex-wrap: wrap; overflow-wrap: anywhere; }
.received div:last-child { text-align: right; }
.received span { display: block; font-size: 11px; font-weight: 500; color: var(--muted); }
small { font-size: 11px; }
.btn[type=submit] { min-height: 38px; flex: 1; }
@container(max-width:248px) { .fin-card { padding: 8px; } .pairs { gap: 3px; } :deep(.picker) { font-size: 11px; padding-inline: 1px; gap: 2px; } }
</style>
