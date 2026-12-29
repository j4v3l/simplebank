<script setup lang="ts">
import { CalendarDays, ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight, Eraser } from '@lucide/vue'
import { calendarWeeks, isBankDate, shiftMonth, stepDate } from '~/lib/calendar'
import { today } from '~/lib/finance'

const props = defineProps<{ label: string, min?: string, max?: string, disabled?: boolean }>()
const model = defineModel<string>({ required: true })
const emit = defineEmits<{ change: [value: string], input: [value: string] }>()
const id = useId()
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLElement>()
const expanded = ref(false)
const now = ref(today())
const cursor = ref(now.value)
const first = computed(() => isBankDate(props.min) ? props.min! : '0001-01-01')
const last = computed(() => isBankDate(props.max) ? props.max! : '9999-12-31')
const selected = computed(() => isBankDate(model.value) ? model.value : '')
const weeks = computed(() => calendarWeeks(cursor.value))
const month = computed(() => cursor.value.slice(0, 7))
const short = new Intl.DateTimeFormat('en-US', { dateStyle: 'medium', timeZone: 'UTC' })
const long = new Intl.DateTimeFormat('en-US', { dateStyle: 'full', timeZone: 'UTC' })
const monthName = new Intl.DateTimeFormat('en-US', { month: 'long', year: 'numeric', timeZone: 'UTC' })
const text = computed(() => selected.value ? short.format(new Date(selected.value)) : 'Select date')
const bounded = (day: string) => day < first.value ? first.value : day > last.value ? last.value : day
const canMove = (step: number) => bounded(shiftMonth(cursor.value, step)).slice(0, 7) !== month.value

function place() {
  if (!trigger.value || !panel.value || !expanded.value) return
  const rect = trigger.value.getBoundingClientRect()
  const { offsetHeight: height, offsetWidth: width } = panel.value
  const padding = 8
  const below = innerHeight - rect.bottom
  const anchor = below >= height + padding || below >= rect.top ? rect.bottom + padding : rect.top - height - padding
  panel.value.style.top = Math.max(padding, Math.min(anchor, innerHeight - height - padding)) + 'px'
  const left = innerWidth <= 460 ? (innerWidth - width) / 2 : rect.left
  panel.value.style.left = Math.max(padding, Math.min(left, innerWidth - width - padding)) + 'px'
}

watch(expanded, (visible, _, onCleanup) => {
  if (!visible) return
  window.addEventListener('scroll', place, true)
  window.addEventListener('resize', place)
  onCleanup(() => {
    window.removeEventListener('scroll', place, true)
    window.removeEventListener('resize', place)
  })
})

async function move(day: string) {
  cursor.value = bounded(day)
  await nextTick()
  panel.value?.querySelector<HTMLButtonElement>('td button[tabindex="0"]')?.focus({ preventScroll: true })
}

async function toggle(event: Event) {
  expanded.value = (event as ToggleEvent).newState === 'open'
  if (!expanded.value) return
  now.value = today()
  await move(selected.value || now.value)
  place()
}

function dismiss() {
  panel.value?.hidePopover()
  trigger.value?.focus({ preventScroll: true })
}

function pick(day: string) {
  if (props.disabled || (day && bounded(day) !== day)) return
  model.value = day
  emit('input', day)
  emit('change', day)
  dismiss()
}

function navigate(event: KeyboardEvent) {
  const date = stepDate(cursor.value, event.key, event.shiftKey)
  if (!date) return
  event.preventDefault()
  move(date)
}

function blur(event: FocusEvent) {
  if (expanded.value && event.currentTarget instanceof Node && event.relatedTarget instanceof Node
    && !event.currentTarget.contains(event.relatedTarget)) panel.value?.hidePopover()
}
</script>

<template>
  <div class="bank-date" @focusout="blur">
    <button
      ref="trigger" type="button" class="trigger" :disabled="disabled" aria-haspopup="dialog"
      :aria-expanded="expanded" :aria-label="label + ', ' + text" :popovertarget="id"
    >
      <CalendarDays :size="16" />
      <span :class="{ muted: !selected }">{{ text }}</span>
    </button>
    <div
      :id="id" ref="panel" popover="auto" class="calendar" role="dialog" :aria-label="label"
      @toggle="toggle" @keydown.esc.stop.prevent="dismiss"
    >
      <header>
        <button type="button" :disabled="!canMove(-12)" aria-label="Previous year" @click="move(shiftMonth(cursor, -12))"><ChevronsLeft :size="16" /></button>
        <button type="button" :disabled="!canMove(-1)" aria-label="Previous month" @click="move(shiftMonth(cursor, -1))"><ChevronLeft :size="16" /></button>
        <strong :id="id + '-month'" aria-live="polite">{{ monthName.format(new Date(cursor)) }}</strong>
        <button type="button" :disabled="!canMove(1)" aria-label="Next month" @click="move(shiftMonth(cursor, 1))"><ChevronRight :size="16" /></button>
        <button type="button" :disabled="!canMove(12)" aria-label="Next year" @click="move(shiftMonth(cursor, 12))"><ChevronsRight :size="16" /></button>
      </header>
      <table role="grid" :aria-labelledby="id + '-month'">
        <thead>
          <tr>
            <th v-for="name in ['Mon','Tue','Wed','Thu','Fri','Sat','Sun']" :key="name" scope="col">{{ name }}</th>
          </tr>
        </thead>
        <tbody @keydown="navigate">
          <tr v-for="(week, i) in weeks" :key="i">
            <td v-for="(day, j) in week" :key="j" :aria-selected="day === selected">
              <button
                type="button" :disabled="bounded(day) !== day" :class="{ outside: !day.startsWith(month) }"
                :tabindex="day === cursor ? 0 : -1" :aria-current="day === now ? 'date' : undefined"
                :aria-label="long.format(new Date(day))" @click="pick(day)"
              >
                {{ Number(day.slice(-2)) }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <footer>
        <button type="button" :disabled="!model" @click="pick('')"><Eraser :size="14" />Clear</button>
        <button type="button" :disabled="bounded(now) !== now" @click="pick(now)">Today</button>
      </footer>
    </div>
  </div>
</template>

<style scoped>
.bank-date { min-width: 0; }
.trigger { width: 100%; min-height: 38px; display: flex; align-items: center; gap: 8px; padding: 8px 11px; border: 1px solid var(--line); border-radius: 10px; background: white; color: var(--green); font-size: 12px; }
.trigger span { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.trigger:hover, .trigger[aria-expanded=true] { border-color: #91bd9a; box-shadow: 0 0 0 3px #eaf7e9; }
.calendar { position: fixed; inset: auto; margin: 0; width: min(314px, 100vw - 16px); max-height: calc(100dvh - 16px); padding: 14px; border: 1px solid var(--line); border-radius: 18px; background: white; color: var(--green); box-shadow: 0 16px 45px #062f281c, 0 3px 10px #062f280d; }
.calendar:popover-open { animation: reveal .13s ease-out; }
@keyframes reveal { from { opacity: 0; transform: translateY(-3px); } }
header, footer, .calendar button { display: flex; align-items: center; justify-content: center; }
header strong { flex: 1; text-align: center; letter-spacing: -.025em; font: 650 16px var(--heading); }
.calendar button { width: 30px; height: 30px; border-radius: 10px; gap: 6px; font-size: 13px; color: inherit; font-weight: 600; }
.calendar button:disabled { opacity: .3; }
.calendar button:enabled:hover { background: #ecf9e7; }
.calendar button:focus-visible { outline-offset: 1px; outline-width: 2px; }
table { width: 100%; table-layout: fixed; margin: 10px 0; border-spacing: 0; }
th { padding: 6px 0; font-size: 11px; font-weight: 550; color: var(--muted); text-align: center; }
td { padding: 1px; }
td button { margin: auto; }
.calendar td button { width: min(36px,100%); height: auto; aspect-ratio: 1; position: relative; border-radius: 50%; font-weight: 550; }
.calendar .outside { color: #82928a; }
td button[aria-current=date]::after { content: ''; position: absolute; bottom: 4px; width: 4px; height: 4px; border-radius: 50%; background: #6cc23c; }
.calendar td[aria-selected=true] button, .calendar td[aria-selected=true] button:hover { background: var(--green); color: #fff; }
footer { padding-top: 11px; border-top: 1px solid var(--line); justify-content: space-between; }
.calendar footer button { width: auto; border-radius: 50px; padding: 0 12px; font-size: 12px; }
.calendar footer button:last-child { background: var(--lime); padding-inline: 17px; }
.calendar footer button:last-child:enabled:hover { background: #8be05a; }
@media(max-width: 460px) {
  .trigger { padding-inline: 7px; gap: 5px; min-height: 42px; }
  .calendar { width: min(344px, 100vw - 16px); }
  .calendar td button { width: min(40px,100%); }
  .calendar button { height: 36px; }
}
</style>
