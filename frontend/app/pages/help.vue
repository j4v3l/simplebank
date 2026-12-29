<script setup lang="ts">
import { ArrowUpRight, Search } from '@lucide/vue'
const filter = ref('')
const questions = [
  ['How do I deposit money?', 'Open My Wallet, choose a currency and select Deposit. Enter the amount and confirm it. Deposits create simulated funds inside SimpleBank. You can’t deposit or withdraw real money.'],
  ['How do I send funds?', 'Choose Send and enter the recipient’s SimpleBank username. Both of you need a wallet in the same currency. You can’t send more than your available balance.'],
  ['Who can I pay from the demo?', 'The shared demo has three recipients. Try jordan, taylor or studio. Demo users can only transact with other demo users. Avoid personal information in the shared demo.'],
  ['How do I verify my email?', 'Open Settings and select Open local inbox. Click the link in the latest message for your email. If it has expired, select Resend link. Changing your email requires verification again.'],
  ['How do virtual cards work?', 'Issue a virtual card from My Wallet and set a monthly spending limit. Card payments use that wallet’s available balance. Freeze the card at any time to stop further payments. Cards only work inside SimpleBank.'],
  ['How are exchange rates calculated?', 'Open two different currency wallets to exchange funds. SimpleBank uses published Frankfurter rates and rounds the amount you receive to the nearest cent. If updates fail, you can use the last saved rates. Check the date before confirming.'],
  ['Who can see an invoice or request?', 'Only the sender and recipient see it. Open Invoices to check incoming and outgoing items. Once the recipient pays, both parties see the payment and its updated status.'],
  ['Why do balances and cash flow differ?', 'Cash flow tracks deposits, receipts and spending within the selected period. Your balance includes earlier activity and exchanges. Each currency is reported separately. Date filters and monthly limits use UTC.'],
  ['How can I export my activity?', 'Open Transactions, select your wallet and apply any filters. Download the matching activity as a CSV file.'],
  ['Can the AI assistant move money?', 'No. Ollama runs locally and uses calculated totals from your selected wallet. Its answers can contain mistakes. Review the linked activity for exact figures. While the model loads, calculated totals remain available.'],
]
const matches = computed(() => questions.filter(q => q.join(' ').toLowerCase().includes(filter.value.toLowerCase())))
</script>

<template>
  <div class="help">
    <section class="panel">
      <h2>How can we help?</h2>
      <label><Search :size="20" /><input v-model.trim="filter" type="search" aria-label="Search help" placeholder="Search common questions"></label>
      <p v-if="!matches.length" class="muted">No matching questions. Try “wallet” or “payments”.</p>
      <details v-for="[question,answer] of matches" :key="question">
        <summary>{{ question }}</summary>
        <p>{{ answer }}</p>
      </details>
    </section>
    <section class="panel">
      <h2>Quick links</h2>
      <NuxtLink v-for="[to,title] of [['/wallet','Manage cards'],['/transactions','Review transactions'],['/invoices','Check invoices'],['/settings','Manage your profile']]" :key="to" :to="to">
        {{ title }} <ArrowUpRight :size="18" />
      </NuxtLink>
    </section>
  </div>
</template>

<style scoped>
.help { display:grid; grid-template-columns:minmax(0,2fr) minmax(220px,1fr); gap:var(--gap); align-items:start; color:var(--green); }
section { padding:clamp(16px,2.3vw,34px); }
h2 { margin-bottom:22px; font-size:22px; }
label { position:relative; display:block; margin-bottom:20px; }
label svg { position:absolute; top:13px; left:16px; color:var(--muted); }
input { padding-left:45px; }
details,a { padding:18px 0; border-top:1px solid var(--line); font-weight:600; }
p { margin-top:12px; color:var(--muted); font-weight:500; line-height:1.8; }
a { display:flex; justify-content:space-between; align-items:center; }
a:hover { text-decoration:underline; }
@media(max-width:730px) { .help { grid-template-columns:minmax(0,1fr); } }
</style>
