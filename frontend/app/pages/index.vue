<script setup lang="ts">
import { ArrowDown, ArrowRight, ArrowUp, ArrowUpRight, ArrowRightLeft, WalletMinimal, Plus, ChartNoAxesCombined, Sparkles, ChevronDown } from '@lucide/vue'

definePageMeta({ layout: false })
const { user } = useBank()
const { signIn, pending, failure } = useSignIn()
const features = [
  { title: 'Manage four currencies', icon: WalletMinimal, body: 'Keep separate wallets in USD, EUR, GBP and CAD. Set monthly card limits and preview every conversion.' },
  { title: 'Track every payment', icon: ChartNoAxesCombined, body: 'Send an invoice, check its status and see the payment in your cash flow. Export the details whenever you need them.' },
  { title: 'Ask about your money', icon: Sparkles, body: 'Ask the local AI assistant what changed this month and follow the numbers back to your transactions.' },
]
</script>

<template>
  <main id="top" class="home">
    <header>
      <BankBrand />
      <nav>
        <a href="#features">Features</a>
        <a href="#start">How it works</a>
        <a href="#faq">FAQ</a>
      </nav>
      <div v-if="!user" class="access">
        <NuxtLink class="btn outline" to="/login">Log in</NuxtLink>
        <NuxtLink class="btn" to="/register">Sign up</NuxtLink>
      </div>
      <NuxtLink v-else class="btn" to="/dashboard">Dashboard <ArrowRight :size="16" /></NuxtLink>
    </header>

    <section class="hero">
      <div class="intro">
        <h1>See where your money goes with SimpleBank.</h1>
        <p>Manage wallets, send payments and explore your cash flow with a private AI assistant. Try it all with simulated funds.</p>
        <div v-if="!user" class="access">
          <NuxtLink class="btn" to="/register">Get started <ArrowRight :size="17" /></NuxtLink>
          <button class="btn outline" :disabled="pending" @click="signIn('demo')">{{ pending ? 'Opening…' : 'Try demo' }}</button>
        </div>
        <NuxtLink v-else class="btn" to="/dashboard">Open dashboard <ArrowRight :size="16" /></NuxtLink>
        <p v-if="failure" role="alert" class="form-error">{{ failure }}</p>
      </div>

      <div class="preview" role="img" aria-label="Example balance and exchange preview">
        <div class="panel quote">
          <h2>Exchange</h2><small>Example</small>
          <div class="quote-body">
            <div class="section-head">
              <span>🇺🇸 USD</span> <ArrowRightLeft :size="20" color="#62af38" /> <span>🇬🇧 GBP</span>
            </div>
            <strong>$100.00</strong>
            <p>Available · $1,600.86</p>
            <div class="detail">
              <div>Rate<b>0.7700</b></div><div>Fee<b>$0.00</b></div><div>Receive<b>£77.00</b></div>
            </div>
            <div class="example">Exchange</div>
          </div>
        </div>
        <div class="balance-art">
          <div class="section-head">Total Balance <Plus /></div>
          <strong>$20,670</strong> <sup>USD</sup>
          <div class="section-head">
            <span>Deposit <ArrowDown :size="12" /></span>
            <span>Send <ArrowUpRight :size="12" /></span>
          </div>
        </div>
      </div>
    </section>

    <section id="features">
      <h2>What you can do</h2>
      <div class="features">
        <article v-for="feature in features" :key="feature.title" class="panel">
          <component :is="feature.icon" :size="27" />
          <h3>{{ feature.title }}</h3><p>{{ feature.body }}</p>
        </article>
      </div>
    </section>
    <section id="start">
      <div class="walkthrough">
        <div>
          <h2>How it works</h2>
          <ol>
            <li>Sign up and open your first USD wallet.</li>
            <li>Deposit simulated funds to get started.</li>
            <li>Send a payment to a SimpleBank username or open a second wallet to exchange currencies.</li>
          </ol>
        </div>
        <div class="demo">
          <h3>Prefer to explore first?</h3>
          <p>See a year of payments and spending in the shared demo. Changes you make here are visible to other demo visitors.</p>
          <button v-if="!user" class="btn" :disabled="pending" @click="signIn('demo')">{{ pending ? 'Opening…' : 'Open shared demo' }} <ArrowRight :size="16" /></button>
          <NuxtLink v-else class="btn" to="/dashboard">Open dashboard <ArrowRight :size="16" /></NuxtLink>
          <p v-if="failure" role="alert" class="form-error">{{ failure }}</p>
        </div>
      </div>
    </section>
    <section id="faq">
      <h2>Common questions</h2>
      <details><summary>Can I use real money?<ChevronDown :size="19" /></summary><p>No. SimpleBank is a local banking simulation. All balances, cards and transfers stay within the app.</p></details>
      <details><summary>Where do my questions go?<ChevronDown :size="19" /></summary><p>The assistant runs on your local Ollama server. It uses totals from your selected wallet and can’t move money.</p></details>
      <details><summary>Can demo users send money to personal accounts?<ChevronDown :size="19" /></summary><p>No. Demo users can only transact with other demo users.</p></details>
    </section>
    <footer>
      <BankBrand />
      <a href="#top">Back to top <ArrowUp :size="16" /></a>
    </footer>
  </main>
</template>

<style scoped>
.home { background: radial-gradient(ellipse 46vw 450px at 82% 370px,#eaf5e6,transparent),linear-gradient(122deg,#fdfdfc,#f6f7f6 60%,#fafbfa); color: var(--green); }
.home > * { max-width: 1440px; margin: auto; padding-inline: 6%; }
header, nav, .access { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
header { height: 88px; }
nav { gap: 40px; }
nav a { position:relative; padding-block:9px; }
nav a::after { content:""; position:absolute; inset:auto 0 3px; height:2px; background:#80cf50; transform:scaleX(0); transition:transform .18s; }
nav a:is(:hover,:focus-visible)::after { transform:scaleX(1); }
header .btn { min-height: 38px; padding: 9px 18px; }
.btn.outline { background: transparent; border-color: #c6ceca; }
.hero { display:grid; grid-template-columns: 1.18fr 1fr; gap: 5%; align-items: center; min-height: min(720px,calc(95svh - 88px)); padding-block: 62px 98px; }
.intro .access { justify-content: flex-start; }
.intro .btn { min-height: 53px; font-size: 15px; padding-inline: 23px; }
h1 { font: 630 clamp(45px,4.85vw,76px)/1.08 var(--display); letter-spacing: -.034em; text-wrap: balance; }
.intro p:not(.form-error), #start p:not(.form-error) { max-width: 560px; margin: 24px 0 36px; color: var(--muted); font: 500 clamp(17px,1.36vw,20px)/1.55 var(--display); }
.preview { height: clamp(490px,41vw,578px); position: relative; font-family: var(--display); }
.preview::before { content: ''; position: absolute; width: 210%; height: 110%; right: 0; bottom: 0; background: repeating-linear-gradient(30deg,transparent 0 30px,#94b8a728 31px,transparent 32px),repeating-linear-gradient(-30deg,transparent 0 30px,#94b8a728 31px,transparent 32px); mask-image: radial-gradient(ellipse 45% 50% at 70% 66%,black,transparent); pointer-events:none; }
.quote, .balance-art { box-shadow: 0 6px 18px #273c3206, 0 25px 70px #273c3212; position: absolute; border-radius: 18px; }
.quote { width: 81%; bottom: 0; left: 0; padding: 5%; }
.quote h2 { font-size: 21px; }
.quote small { color:var(--muted); font-size:11px; }
.quote-body { margin-top: 17px; padding: 10% 4% 5%; border: 1px solid var(--line); border-radius: 14px; text-align: center; }
.quote-body span { border: 1px solid var(--line); font-size: 16px; padding: 10px; width: 38%; border-radius: 10px; }
.quote-body strong { display: block; font-size: 34px; margin-top: 14px; }
.quote-body p { color:var(--muted); font-size: 16px; }
.detail { display: flex; justify-content: space-between; text-align: left; border: 1px solid var(--line); border-radius: 12px; margin: 5% 0; padding: 4%; }
.detail div { font-size: 14px; color: var(--muted); }
.detail b { display: block; font-size: 18px; color: var(--green); }
.example { background: var(--lime); padding: 12px; border-radius: 9px; font-size: 17px; font-weight: 600; }
.balance-art { width: 61%; top: 0; right: 0; padding: 3.5%; font-weight:600; font-size: clamp(14px,1.25vw,18px); }
.balance-art :first-child svg { background: white; border-radius:50%; padding: 4px; }
.balance-art strong { font-size: clamp(30px,3.1vw,48px); line-height: 1.1; letter-spacing: -.03em; }
.balance-art sup { vertical-align: top; }
.balance-art span { width: 48%; background: white; border-radius: 28px; padding: 8px 0; text-align: center; margin-top: 12%; font-size: 13px; }
.balance-art span + span { color:white; background:var(--green); }
section[id] { padding-block: 56px; }
section[id] h2 { font-size: 34px; margin-bottom: 22px; }
.features { display:grid; gap:18px; grid-template-columns: repeat(3,1fr); }
.features article { padding:30px; background:#fffffff2; }
.features svg { box-sizing:content-box; padding:11px; background:#e6f9db; color:var(--green); border-radius:15px; }
.intro .form-error, #start .form-error { margin-top:15px; }
@media(prefers-reduced-motion:no-preference) {
  .balance-art { transition:transform .32s ease-out; }
  .preview:hover .balance-art { transform:translateY(-4px); }
  .features article { transition:box-shadow .2s, transform .2s; }
  .features article:hover { transform:translateY(-2px); box-shadow:0 12px 28px #1537270a; }
}
.features h3 { margin: 18px 0 8px; font-size: 20px; }
.features p, details p { color:var(--muted); line-height:1.7; }
#start { padding-block:20px; }
.walkthrough { display:grid; grid-template-columns:1.3fr 1fr; gap:36px; align-items:center; }
ol { padding:0; margin:0; display:grid; gap:14px; list-style:none; counter-reset:step; }
li { display:flex; align-items:center; gap:14px; max-width:530px; line-height:1.65; color:#41534e; }
li::before { counter-increment:step; content:counter(step); display:grid; place-items:center; width:32px; height:32px; border:1px solid #dde7e0; color:var(--green); background:white; border-radius:50%; flex-shrink:0; font-size:13px; font-weight:650; }
.demo { border-radius:22px; background:linear-gradient(120deg,#e6f9db,#f0f9ec); padding:clamp(24px,3vw,40px); }
.demo h3 { font-size:23px; }
#start .demo p:not(.form-error) { font-size:17px; color:#475953; margin:12px 0 22px; }
details { border-top:1px solid #dde5df; }
summary { display:flex; justify-content:space-between; align-items:center; gap:14px; padding:21px 0; font-size:16px; font-weight:600; list-style:none; }
summary::-webkit-details-marker { display:none; }
summary svg { transition:transform .2s; }
details[open] summary svg { transform:rotate(180deg); }
details p { max-width:710px; padding-bottom:22px; }
footer { display:flex; align-items:center; justify-content:space-between; padding-block:25px 35px; }
footer > a:last-child { display:flex; align-items:center; gap:8px; }
@media(max-width:940px) {
  nav { display:none; }
  .hero { grid-template-columns:1fr; gap:48px; max-width: 740px; }
  .preview { width: min(100%,500px); justify-self: center; height: 525px; }
  .intro { text-align:center; }
  .intro .access { justify-content:center; }
  .intro p { margin-inline:auto; }
  .features, .walkthrough { grid-template-columns:1fr; }
}
@media(max-width:540px) {
  header { height:72px; }
  .home > * { padding-inline: 4%; }
  .brand { gap:5px; font-size:18px; }
  .brand :deep(img) { width:29px; height:29px; }
  header .access { gap:5px; }
  header .btn { font-size: 12px; padding: 8px 11px; }
  .hero { padding-block: 44px; }
  h1 { font-size: clamp(35px,9vw,46px); }
  .preview { height: 104vw; min-height: 398px; }
  section[id] { padding-block:34px; }
  section[id] h2 { font-size:29px; }
  .features article { padding:22px; }
  summary { font-size:15px; }
  .quote { width:87%; padding:4%; }
  .quote-body { padding-top:14%; }
  .quote-body span { padding:6px; font-size:14px; }
  .quote h2 { font-size: 16px; }
  .quote-body strong { font-size: 26px; }
  .quote-body p, .detail b, .example { font-size:14px; }
  .balance-art span, .detail div { font-size: 11px; }
  .balance-art span { margin-top:6%; }
}
</style>
