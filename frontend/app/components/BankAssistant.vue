<script setup lang="ts">
import { ArrowRight, ArrowUp, Download, Maximize2, Plus, Sparkles, WandSparkles } from '@lucide/vue'
import type { Answer } from '~/types'

defineProps<{ compact?: boolean }>()
const { api, currency, walletOptions } = useBank()
const examples = [
  { title: 'Track cash flow', text: 'Compare the money coming in and going out this month.', question: 'How does my cash flow compare with last month?' },
  { title: 'Review my spending', text: 'Find out which category changed the most since last month.', question: 'Why did my spending change this month?' },
  { title: 'Plan my savings', text: 'See how much of this month’s income is left to save.', question: 'How much have I saved this month?' },
  { title: 'Finance score', text: 'Understand what your cash flow says about your score.', question: 'What does my finance score mean?' },
]
type Turn = { question: string, response?: Answer, error?: string }
const turns = useState<Turn[]>('assistant', () => [])
const pending = computed(() => turns.value.some(t => !t.response && !t.error))
const question = ref('')
const chat = ref<HTMLElement>()
function reset() {
  question.value = ''
  turns.value = []
}
watch(currency, () => { question.value = '' })
watch(turns, async () => {
  await nextTick()
  if (chat.value) chat.value.scrollTop = chat.value.scrollHeight
}, { deep: true, immediate: true })
async function ask(text: string, retry = false) {
  text = text.trim()
  if (!text || pending.value) return
  if (retry) turns.value.pop()
  const history = turns.value.slice(-2).flatMap(turn => turn.response?.available ? [
    { role: 'user', content: turn.question }, { role: 'assistant', content: turn.response.answer },
  ] : [])
  const turn = reactive<Turn>({ question: text })
  turns.value.push(turn)
  question.value = ''
  try {
    turn.response = await api<Answer>('/assistant', { question: text, currency: currency.value, history })
  }
  catch (error) { turn.error = (error as Error).message }
}
function exportChat() {
  const text = turns.value.map(t => [t.question, t.response?.answer, t.response?.facts, t.error].filter(Boolean).join('\n')).join('\n\n')
  const link = document.createElement('a')
  link.download = 'SimpleBank-' + currency.value + '-conversation.txt'
  link.href = URL.createObjectURL(new Blob([text], { type:'text/plain' }))
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}
</script>

<template>
  <section class="assistant panel" :class="{ compact }">
    <div class="section-head">
      <template v-if="compact">
        <h2>AI Assistant</h2>
        <NuxtLink to="/assistant" class="icon-btn" aria-label="Open AI Assistant"><Maximize2 /></NuxtLink>
      </template>
      <template v-else>
        <button class="btn small outline" :disabled="!turns.length || pending" @click="exportChat"><Download :size="16" /> Export</button>
        <button class="btn small lime" :disabled="!turns.length" @click="reset"><Plus :size="16" /> New chat</button>
      </template>
    </div>
    <div class="assistant-body">
      <div v-if="!turns.length" class="welcome">
        <img src="/orb.svg" class="orb" alt="">
        <template v-if="compact">
          <h3>What can I help with?</h3>
          <div class="suggestions">
            <button v-for="e of examples" :key="e.title" @click="ask(e.question)"><Sparkles :size="11" /> {{ e.title }}</button>
          </div>
        </template>
        <template v-else>
          <span>Good to see you!</span>
          <h2>How can I assist you with your finances?</h2>
          <p>Explore your cash flow and spending with a local, read-only assistant.</p>
        </template>
      </div>
      <div v-else ref="chat" class="chat" aria-live="polite">
        <article v-for="(turn,i) of turns" :key="i">
          <p class="question">{{ turn.question }}</p>
          <template v-if="turn.response">
            <p>{{ turn.response.available ? turn.response.answer : 'The local model isn’t available yet. You can still review your wallet totals below.' }}</p>
            <p class="facts">{{ turn.response.facts }}</p>
            <NuxtLink class="inline-link" :to="{ path:'/transactions', query: { currency, from:turn.response.from, to:turn.response.to } }">View activity</NuxtLink>
          </template>
          <p v-else-if="turn.error" class="form-error">{{ turn.error }}</p>
          <p v-else>Checking your {{ currency }} wallet with Ollama…</p>
          <button v-if="i === turns.length - 1 && !pending && !turn.response?.available" class="btn small outline" @click="ask(turn.question,true)">Retry</button>
        </article>
      </div>
      <form @submit.prevent="ask(question)">
        <div>
          <WandSparkles :size="17" />
          <textarea v-model="question" rows="2" aria-label="Question for AI Assistant" placeholder="Ask anything…" maxlength="500" @keydown.enter.exact.prevent="ask(question)" />
        </div>
        <div>
          <span>Local AI</span>
          <BankSelect v-model="currency" label="Assistant wallet" :options="walletOptions" variant="pill" :disabled="pending" />
          <button class="btn lime small" :disabled="pending || !question.trim()"><ArrowUp :size="17" /> Send</button>
        </div>
      </form>
      <div v-if="!compact && !turns.length" class="examples">
        <h3>Get started with an example</h3>
        <button v-for="e of examples" :key="e.title" @click="ask(e.question)">
          <strong>{{ e.title }}</strong>
          <span>{{ e.text }}</span>
          <b>Ask assistant <ArrowRight :size="15" /></b>
        </button>
      </div>
    </div>
  </section>
</template>

<style scoped>
.assistant { color: var(--green); }
.section-head { justify-content:flex-end; }
.section-head .btn,.icon-btn { border-radius:8px; }
.icon-btn { width:30px; height:30px; }
.icon-btn svg { width:15px; }
.assistant-body { max-width:880px; margin:14px auto; width:90%; }
.welcome { display:flex; flex-direction:column; align-items:center; text-align:center; gap:20px; margin:0 auto 36px; }
.orb { width:112px; height:112px; }
.welcome span { font:500 26px var(--display); }
.welcome h2 { font:600 clamp(25px,2.4vw,37px)/1.15 var(--display); letter-spacing:-.02em; }
.welcome p { max-width:420px; color: var(--muted); font:500 19px/1.5 var(--display); text-wrap:balance; }
.chat { overflow-y:auto; max-height:54vh; min-height:340px; padding:5px; overflow-wrap:anywhere; }
article { margin-bottom:22px; line-height:1.65; white-space:pre-wrap; }
article p { margin-bottom:12px; }
.question { margin-left:auto; padding:10px 16px; border-radius:18px 18px 5px; background:#eefbe6; width:fit-content; max-width:88%; }
.facts { background:var(--bg); border-radius:12px; padding:12px; font-size:13px; }
article .btn { margin-left:12px; }
form { padding:16px; border-radius:15px; background:#f6f7f6; }
form:focus-within { box-shadow: inset 0 0 0 2px #7baf83; }
form div { display:flex; align-items:center; gap:7px; }
form div:first-child { align-items:flex-start; padding:3px; color:var(--muted); }
textarea { border:0; background:none; padding:0 0 2px; resize:none; outline:0; color:var(--ink); min-height:58px; }
form span { width:auto; background:white; color:#505e58; font-size:11px; padding:5px 9px; border-radius:15px; border:0; }
form .btn { margin-left:auto; }
.examples { display:grid; grid-template-columns:1fr 1fr; gap:14px; margin-top:28px; }
.examples h3 { grid-column:1/-1; }
.examples button { padding:18px; border-radius:12px; border:1px solid var(--line); text-align:left; background:linear-gradient(140deg,#f9fbfa,#f6f9f5); display:flex; flex-direction:column; gap:8px; }
.examples button:hover, .suggestions button:hover { background:#effce7; }
.examples button strong { font:600 17px var(--display); }
.examples button span { color:var(--muted); margin-bottom:8px; }
.examples button b { display:flex; align-items:center; gap:5px; margin-top:auto; padding-top:12px; width:100%; border-top:1px solid var(--line); font-size:13px; font-weight:600; }
.compact { display:flex; flex-direction:column; gap:6px; }
.compact .assistant-body { margin:0; width:100%; display:flex; flex-direction:column; flex:1; justify-content:space-between; }
.compact .welcome { flex:1; gap:7px; justify-content:center; margin:-20px auto 14px; }
.compact .orb { width:80px; height:80px; }
.suggestions { max-width:312px; display:flex; gap:5px; flex-wrap:wrap; justify-content:center; }
.suggestions button { display:flex; align-items:center; gap:5px; border:1px solid #edf0ee; padding:4px 9px; color:#525d56; font-size:10px; border-radius:18px; }
.compact form { padding:10px; font-size:13px; }
.compact textarea { min-height:0; height:26px; }
.compact .chat { min-height:174px; max-height:210px; font-size:13px; }
.compact .facts { font-size:12px; }
@media(max-width:680px) {
  .assistant-body { width:100%; margin-top:28px; }
  .examples { grid-template-columns:1fr; }
  .orb { width:92px; height:92px; }
  .compact .welcome { margin-top:0; }
  .welcome p { font-size:16px; }
  form { padding:10px; }
}
</style>
