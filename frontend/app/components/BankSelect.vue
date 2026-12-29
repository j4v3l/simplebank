<script setup lang="ts" generic="T extends string | number | boolean">
import { Check, ChevronDown } from '@lucide/vue'
import {
  SelectContent, SelectIcon, SelectItem, SelectItemIndicator, SelectItemText,
  SelectPortal, SelectRoot, SelectTrigger, SelectViewport,
} from 'reka-ui'
import { flag } from '~/lib/finance'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  label: string
  options: ReadonlyArray<{ value: T, label: string, currency?: string, detail?: string, disabled?: boolean }>
  disabled?: boolean
  variant?: 'field' | 'compact' | 'inline' | 'exchange' | 'pill'
}>()
const model = defineModel<T>({ required: true })
const emit = defineEmits<{ change: [value: T] }>()
const selected = computed(() => props.options.find(item => item.value === model.value))

// Keep menus inside modal focus boundaries, separate from Vue's form nodes.
const text = ref<HTMLElement>()
const portal = shallowRef<HTMLElement | string>('body')
onMounted(() => {
  portal.value = text.value?.closest('dialog')?.querySelector<HTMLElement>('[data-bank-overlays]') ?? 'body'
})

// Reka reserves an empty string for clearing. Preserve the actual type of
// every option, including the "All" filters, zero-based periods and booleans.
function key(value: T) {
  return typeof value + ':' + value
}
function choose(next: string) {
  const match = props.options.find(item => key(item.value) === next)
  if (!match || match.disabled || props.disabled) return
  model.value = match.value
  emit('change', match.value)
}
</script>

<template>
  <SelectRoot
    :model-value="key(model)"
    :disabled="disabled || !options.length"
    @update:model-value="choose"
  >
    <SelectTrigger v-bind="$attrs" class="picker" :class="variant || 'compact'" :aria-label="label">
      <span v-if="selected?.currency && variant !== 'inline' && variant !== 'pill'" aria-hidden="true" class="flag">{{ flag[selected.currency] }}</span>
      <span ref="text" class="selection">{{ selected?.label ?? 'Select…' }}</span>
      <SelectIcon class="chevron"><ChevronDown :size="14" /></SelectIcon>
    </SelectTrigger>
    <SelectPortal :to="portal">
      <SelectContent
        class="bank-select-options" position="popper" align="start" :side-offset="6"
        :collision-padding="10" :aria-label="label"
      >
        <SelectViewport class="bank-select-viewport">
          <SelectItem
            v-for="option of options" :key="key(option.value)" class="choice"
            :value="key(option.value)" :disabled="option.disabled" :text-value="option.label"
          >
            <span v-if="option.currency" class="flag" aria-hidden="true">{{ flag[option.currency] }}</span>
            <SelectItemText class="option-label">{{ option.label }}</SelectItemText>
            <span v-if="option.detail" class="detail">{{ option.detail }}</span>
            <SelectItemIndicator class="check"><Check :size="13" :stroke-width="2.5" /></SelectItemIndicator>
          </SelectItem>
        </SelectViewport>
      </SelectContent>
    </SelectPortal>
  </SelectRoot>
</template>

<style scoped>
.picker {
  display: inline-flex; align-items: center; gap: 7px; max-width: 100%; min-width: 0;
  padding: 7px 10px; min-height: 34px; border-radius: 10px; border: 1px solid #dfe5e1;
  color: var(--green); background: white; text-align: left; font-weight: 600; font-size: 12px;
  transition: background .16s, border-color .16s, box-shadow .16s;
}
.selection { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.chevron { display: flex; margin-left: auto; flex: none; color: #426058; transition: transform .18s; }
.picker:hover:not(:disabled) { background: #f8fbf8; border-color: #afc6b9; }
.picker[data-state=open] { border-color: #76a789; box-shadow: 0 0 0 3px #70bf6a21; }
.picker[data-state=open] .chevron { transform: rotate(180deg); }
.picker.field { width: 100%; min-height: 43px; font-size: 13px; padding: 10px 12px; font-weight: 500; border-radius: 12px; }
.picker.inline { padding: 3px; min-height: 26px; font-size: 13px; gap: 2px; border-color: transparent; background: transparent; }
.picker.inline:is(:hover, [data-state=open]):not(:disabled) { background: #ffffff61; border-color: transparent; }
.picker.pill { background: white; color: #44574e; font-size: 11px; padding: 4px 9px; border-radius: 18px; min-height: 27px; gap: 4px; border-color: transparent; }
.picker.exchange { justify-content: center; gap: 5px; padding: 8px 4px; font-size: 13px; min-height: 39px; }
.picker.exchange .chevron { margin-left: 0; }
.flag { font: 16px/1 system-ui; flex-shrink: 0; }
/* Reka renders the listbox inside its own floating wrapper. */
:global(.bank-select-options) {
  z-index: 300; background: white; color: var(--green); border: 1px solid var(--line); border-radius: 14px;
  min-width: max(154px, var(--reka-select-trigger-width)); max-width: min(360px, calc(100vw - 20px));
  overflow: hidden; box-shadow: 0 6px 12px #09291e08, 0 14px 38px #09291e1a;
  transform-origin: var(--reka-select-content-transform-origin);
}
:global(.bank-select-options[data-state=open]) { animation: reveal .14s ease-out; }
:global(.bank-select-viewport) { padding: 5px; max-height: min(322px, calc(var(--reka-select-content-available-height) - 2px)); overscroll-behavior: contain; }
.choice {
  position: relative; display: flex; align-items: center; gap: 9px; min-height: 37px; border-radius: 9px;
  padding: 8px 35px 8px 10px; outline: none; font: 550 13px/1.4 var(--font); text-align: left;
  user-select: none; cursor: pointer; overflow-wrap: anywhere;
}
.choice + .choice { margin-top: 2px; }
.choice[data-highlighted] { background: #f1f5f2; }
.choice[data-state=checked] { background: #effbe7; font-weight: 650; }
.choice[data-state=checked][data-highlighted] { background: #e4f8d6; }
.choice[data-disabled] { color: #78837d; opacity: .6; cursor: not-allowed; }
.detail { margin-left: auto; font-size: 11px; font-variant-numeric: tabular-nums; white-space: nowrap; color: #52665a; }
.check { position: absolute; right: 9px; width: 18px; height: 18px; display: grid; place-items: center; border-radius: 50%; background: var(--lime); }
@keyframes reveal { from { opacity: 0; transform: scale(.98); } }
@media (max-width: 680px) {
  .picker:not(.inline, .pill) { min-height: 39px; }
  .choice { min-height: 43px; font-size: 14px; }
}
</style>
