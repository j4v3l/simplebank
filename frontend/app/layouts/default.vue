<script setup lang="ts">
import { ArrowLeftRight, ArrowUpRight, CornerDownLeft, ChartNoAxesCombined, ChartPie, ChevronDown, CircleQuestionMark, ClipboardList, House, Landmark, LogOut, Menu, Search, Settings, UserRound, WalletMinimal, X } from '@lucide/vue'

const { user, logout, currency, open, loading, loaded, refresh, notify } = useBank()
const pages = [
  { to: '/dashboard', title: 'Dashboard', icon: House, hint: 'Track your finances with AI insights and recommendations.' },
  { to: '/assistant', title: 'AI Assistant', icon: ChartNoAxesCombined, hint: 'Ask about your cash flow, savings and spending.' },
  { to: '/transactions', title: 'Transactions', icon: ArrowLeftRight, hint: 'Search activity, send funds and request payments.' },
  { to: '/wallet', title: 'My Wallet', icon: WalletMinimal, hint: 'Manage balances, virtual cards and exchanges.' },
  { to: '/invoices', title: 'Invoices', icon: ClipboardList, hint: 'Send invoices, settle requests and track payments.' },
  { to: '/reports', title: 'Reports', icon: ChartPie, hint: 'Explore your income and expenses by wallet.' },
  { to: '/settings', title: 'Settings', icon: Settings, hint: 'Manage your profile, security and preferences.' },
  { to: '/help', title: 'Help Center', icon: CircleQuestionMark, hint: 'Find answers about your account and how SimpleBank works.' },
]
const initials = computed(() => user.value?.full_name.split(/\s+/).map(s => s[0]).slice(0, 2).join('').toUpperCase())
const route = useRoute()
const activePage = computed(() => pages.find(p => p.to === route.path))
useHead({ title: () => activePage.value?.title })
const sidebar = ref(false)
const drawer = ref<HTMLElement>()
const navButton = ref<HTMLButtonElement>()
const ownerButton = ref<HTMLButtonElement>()
const profileButton = ref<HTMLButtonElement>()
const menu = ref<'profile' | 'owner' | ''>('')
const dialog = ref<HTMLDialogElement>()
const search = ref('')
const query = computed(() => search.value.trim().toLowerCase())
const matches = computed(() => pages.filter(p => (p.title + ' ' + p.hint).toLowerCase().includes(query.value)))
const shortcut = /Mac|iPad|iPhone/.test(navigator.userAgent) ? '⌘' : 'Ctrl'

async function openDrawer() {
  menu.value = ''
  sidebar.value = true
  await nextTick()
  drawer.value?.querySelector('button')?.focus()
}
function keepDrawerFocus(event: KeyboardEvent) {
  if (!sidebar.value || !drawer.value) return
  const items = drawer.value.querySelectorAll<HTMLElement>('a, button')
  const first = items[0]
  const last = items[items.length - 1]
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last?.focus()
  }
  else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first?.focus()
  }
}
function closeDrawer() {
  if (!sidebar.value) return
  sidebar.value = false
  nextTick(() => navButton.value?.focus())
}
function resetNav() {
  closeDrawer()
  menu.value = ''
  dialog.value?.close()
}
function showSearch() {
  resetNav()
  search.value = ''
  dialog.value?.showModal()
}
function searchActivity() {
  resetNav()
  return navigateTo({ path: '/transactions', query: { q: search.value.trim(), currency: currency.value } })
}
function submitSearch() {
  if (!query.value) return
  const page = pages.find(p => p.title.toLowerCase().includes(query.value))
  if (!page) return searchActivity()
  resetNav()
  return navigateTo(page.to)
}
function moveFocus(root: HTMLElement, key: string, selector: string) {
  const items = [...root.querySelectorAll<HTMLElement>(selector)]
  const current = items.indexOf(document.activeElement as HTMLElement)
  const direction = key === 'ArrowUp' ? -1 : 1
  const next = current < 0 ? (direction > 0 ? 0 : items.length - 1) : (current + direction + items.length) % items.length
  items[next]?.focus()
}
function onSearchKey(event: KeyboardEvent) {
  if (!['ArrowDown','ArrowUp'].includes(event.key)) return
  event.preventDefault()
  moveFocus(event.currentTarget as HTMLElement, event.key, 'input, .search-row')
}
async function onMenuKey(event: KeyboardEvent, name: 'owner' | 'profile') {
  if (!['ArrowDown','ArrowUp'].includes(event.key)) return
  event.preventDefault()
  const root = event.currentTarget as HTMLElement
  menu.value = name
  await nextTick()
  moveFocus(root, event.key, '.popover a, .popover button')
}
function blurMenu(event: FocusEvent) {
  if (event.relatedTarget && !(event.currentTarget as HTMLElement).contains(event.relatedTarget as Node)) menu.value = ''
}
function key(event: KeyboardEvent) {
  if (event.defaultPrevented || event.isComposing) return
  if (event.key === 'Escape') {
    if (menu.value) {
      const trigger = menu.value === 'owner' ? ownerButton : profileButton
      menu.value = ''
      trigger.value?.focus()
    }
    else if (sidebar.value) closeDrawer()
  }
  else if (event.key.toLowerCase() === 'k' && (event.metaKey || event.ctrlKey)) {
    if (document.querySelector('dialog[open]')) return
    event.preventDefault()
    showSearch()
  }
}
async function update() {
  try { await refresh() }
  catch (error) { notify((error as Error).message) }
}
watch(() => route.fullPath, resetNav)
function closeOnDesktop() {
  if (window.innerWidth > 1040) sidebar.value = false
  else if (!sidebar.value && menu.value === 'owner') menu.value = ''
}
onMounted(() => {
  window.addEventListener('keydown', key)
  window.addEventListener('resize', closeOnDesktop)
})
onUnmounted(() => {
  window.removeEventListener('keydown', key)
  window.removeEventListener('resize', closeOnDesktop)
})
</script>

<template>
  <div class="workspace" @click="menu = ''">
    <a href="#banking" class="skip" :inert="sidebar">Skip to content</a>
    <div v-if="sidebar" class="scrim" @click="resetNav" />
    <aside id="navigation" ref="drawer" :class="{ revealed: sidebar }" :role="sidebar ? 'dialog' : undefined" :aria-modal="sidebar || undefined" aria-label="Main navigation" @keydown.tab="keepDrawerFocus">
      <div class="side-head">
        <BankBrand />
        <button class="icon-btn on-phone" aria-label="Close menu" @click="resetNav"><X /></button>
      </div>
      <div class="menu-root" @focusout="blurMenu" @keydown="onMenuKey($event,'owner')">
        <button ref="ownerButton" class="owner" :aria-expanded="menu === 'owner'" :aria-controls="menu === 'owner' ? 'owner-actions' : undefined" @click.stop="menu = menu === 'owner' ? '' : 'owner'">
          <span class="avatar">{{ initials }}</span>
          <span>{{ user?.full_name }}<small>{{ user?.is_demo ? 'Demo' : 'Personal' }} Account</small></span>
          <ChevronDown :size="16" />
        </button>
        <div v-if="menu === 'owner'" id="owner-actions" class="popover">
          <p class="handle">@{{ user?.username }}</p>
          <NuxtLink to="/settings" @click="resetNav"><UserRound /> My profile</NuxtLink>
          <button class="sign-out" @click="logout"><LogOut /> Sign out</button>
        </div>
      </div>

      <nav @click="resetNav">
        <template v-for="(page,i) of pages" :key="page.to">
          <p v-if="i === 0 || i === 6">{{ i === 0 ? 'Main menu' : 'Preferences' }}</p>
          <NuxtLink :to="page.to"><component :is="page.icon" :size="19" />{{ page.title }}</NuxtLink>
        </template>
      </nav>
      <div class="side-cta panel">
        <Landmark :size="26" />
        <h2>{{ user?.is_demo ? 'Demo account' : 'Internal banking' }}</h2>
        <p>{{ user?.is_demo ? 'Try a transfer to @jordan with demo funds.' : 'Use a wallet for each currency. All funds stay in SimpleBank.' }}</p>
        <button class="btn" @click="resetNav(); open(user?.is_demo ? 'transfer' : 'deposit')">
          {{ user?.is_demo ? 'Try a transfer' : 'Deposit funds' }} <ArrowUpRight :size="16" />
        </button>
      </div>
    </aside>

    <div class="workspace-body" :inert="sidebar">
      <header>
        <button ref="navButton" class="icon-btn on-phone" aria-label="Open navigation" aria-controls="navigation" :aria-expanded="sidebar" @click="openDrawer"><Menu /></button>
        <div class="page-head">
          <h1>{{ activePage?.title }}</h1>
          <p>{{ activePage?.hint }}</p>
        </div>
        <button class="finder" aria-label="Search anything" aria-haspopup="dialog" aria-keyshortcuts="Control+k Meta+k" @click="showSearch">
          <Search :size="18" /><span>Search anything</span><kbd>{{ shortcut }}</kbd><kbd>K</kbd>
        </button>
        <NuxtLink to="/settings" class="quick" aria-label="Settings"><Settings :size="21" /></NuxtLink>
        <NuxtLink to="/help" class="quick" aria-label="Help center"><CircleQuestionMark :size="21" /></NuxtLink>
        <div class="menu-root profile" @focusout="blurMenu" @keydown="onMenuKey($event, 'profile')">
          <button ref="profileButton" class="avatar" aria-label="Profile menu" :aria-controls="menu === 'profile' ? 'profile-actions' : undefined" :aria-expanded="menu === 'profile'" @click.stop="menu = menu === 'profile' ? '' : 'profile'">{{ initials }}</button>
          <div v-if="menu === 'profile'" id="profile-actions" class="popover">
            <div class="identity">
              <span class="avatar">{{ initials }}</span>
              <div><strong>{{ user?.full_name }}</strong><span>@{{ user?.username }}</span></div>
            </div>
            <NuxtLink to="/settings"><UserRound /> My profile</NuxtLink>
            <NuxtLink to="/help"><CircleQuestionMark /> Help Center</NuxtLink>
            <button class="sign-out" @click="logout"><LogOut /> Sign out</button>
          </div>
        </div>
      </header>
      <main id="banking" tabindex="-1">
        <div v-if="user && !user.is_email_verified && !user.is_demo" class="reminder">
          <span>Check your local inbox to verify your email.</span>
          <NuxtLink to="/settings" class="inline-link">Verification options</NuxtLink>
        </div>
        <slot v-if="loaded" />
        <section v-else class="panel">
          <p v-if="loading">Loading your accounts…</p>
          <template v-else>
            <p>We couldn’t load your accounts.</p>
            <button class="btn" @click="update">Retry</button>
          </template>
        </section>
      </main>
    </div>
    <dialog ref="dialog" class="panel finder-modal" aria-label="Search SimpleBank" @keydown="onSearchKey" @click.self="resetNav">
      <div class="search-content">
        <form class="section-head" @submit.prevent="submitSearch">
          <Search :size="20" />
          <input v-model="search" maxlength="100" autofocus placeholder="Search pages or transactions" aria-label="Search pages or transactions">
          <button type="button" class="icon-btn" aria-label="Close search" @click="resetNav"><X /></button>
        </form>
        <div class="search-results">
          <p v-if="matches.length" class="group-title">Pages</p>
          <NuxtLink v-for="page in matches" :key="page.to" :to="page.to" class="search-row" @click="resetNav">
            <component :is="page.icon" :size="18" /> {{ page.title }}
            <CornerDownLeft class="return" :size="15" />
          </NuxtLink>
          <template v-if="query">
            <p class="group-title">{{ currency }} wallet</p>
            <button class="search-row" @click="searchActivity">
              <ArrowLeftRight :size="18" /> Search transactions for “{{ search.trim() }}”
              <CornerDownLeft class="return" :size="15" />
            </button>
          </template>
        </div>
        <div class="shortcuts" aria-hidden="true">
          <span><kbd>↑</kbd> <kbd>↓</kbd> Navigate</span>
          <span><kbd>Enter</kbd> Open</span>
          <span><kbd>Esc</kbd> Close</span>
        </div>
      </div>
    </dialog>
    <BankActions />
  </div>
</template>

<style scoped>
.skip { position:fixed; top:10px; left:12px; padding:12px; border-radius:10px; background:var(--green); color:white; z-index:10; transform:translateY(-160%); }
.skip:focus { transform:none; }
.workspace { --side: clamp(220px,17vw,260px); min-height: 100dvh; }
aside { position: fixed; inset: 0 auto 0 0; z-index: 8; overscroll-behavior:contain; scrollbar-width:thin; background: #f1f3f2; border-right: 1px solid var(--line); width: var(--side); padding: 20px 14px 15px; display: flex; flex-direction: column; overflow: auto; }
.side-head { display: flex; align-items: center; justify-content: space-between; margin: 0 7px 32px; }
.menu-root { position: relative; }
.owner { width: 100%; display: flex; text-align:left; align-items: center; padding: 10px; background: white; border: 1px solid var(--line); border-radius: 12px; box-shadow: 0 1px 4px #062f2806; color: var(--green); gap: 10px; }
.owner span:nth-child(2) { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; font-weight: 600; font-size: 13px; }
.owner small { display: block; margin-top: 3px; color: var(--muted); font: 500 14px/1.3 var(--display); }
.owner svg { margin-left: auto; transition:transform .18s; }
.owner[aria-expanded=true] svg { transform:rotate(180deg); }
.owner[aria-expanded=true], .owner:hover, .finder:hover { box-shadow:0 2px 8px #123b2910; border-color:#cedbd3; }
.avatar { background: radial-gradient(ellipse at 15% 20%,#628e72,transparent 49%),linear-gradient(45deg,#062f28,#143932,#3c8b66); border-radius: 50%; display: grid; place-items: center; font: 700 13px/1 var(--font); color: #fff; width: 35px; height: 35px; flex-shrink: 0; }
.profile > .avatar:is(:hover,[aria-expanded=true]) { box-shadow:0 0 0 2px #fff,0 0 0 4px #9dde7e; }
.popover { position:absolute; top:calc(100% + 8px); right:0; z-index:4; background:#fff; border:1px solid #e3e9e5; width:100%; padding:6px; border-radius:14px; box-shadow:0 3px 7px #112a2308, 0 16px 32px #112a231a; animation:reveal .16s ease-out; transform-origin:top right; }
.profile .popover { width:min(244px,90vw); top:calc(100% + 12px); padding:8px; }
.identity { display:flex; align-items:center; gap:11px; padding:9px 10px 15px; margin-bottom:6px; border-bottom:1px solid var(--line); }
.identity div { min-width:0; }
.identity strong, .identity div span, .handle { display:block; white-space:nowrap; text-overflow:ellipsis; overflow:hidden; }
.identity strong { font-weight:650; color:var(--green); }
.identity div span, .handle { font-size:12px; color:var(--muted); }
.handle { margin:5px 10px 6px; padding-bottom:9px; border-bottom:1px solid var(--line); }
.popover a, .popover button, .search-row, nav a { display:flex; width:100%; align-items:center; gap:11px; padding:11px; border-radius:9px; color:#525957; }
.popover a, .popover button { font-size:13px; font-weight:600; color:var(--green); }
.popover svg { width:18px; height:18px; color:var(--muted); }
.popover :is(a,button):is(:hover,:focus-visible), .search-row:is(:hover,:focus-visible) { color:var(--green); background:#eff8ed; }
.popover button.sign-out, .popover .sign-out svg { color:#a6383b; }
.popover button.sign-out:is(:hover,:focus-visible) { background:#fdf1f0; }
@keyframes reveal { from { opacity:0; transform:translateY(-4px) scale(.98); } }
nav { margin-bottom: 25px; }
nav p, .group-title { margin: 27px 11px 12px; color: var(--muted); font-size: 11px; font-weight: 600; text-transform: uppercase; letter-spacing: .065em; }
nav a { margin-bottom: 3px; font-size: 14px; padding: 10px 12px; border: 1px solid transparent; }
nav a:hover, nav a.router-link-active { background: #fff; color: var(--green); border-color: var(--line); }
nav a.router-link-active { font-weight: 700; box-shadow: 0 1px 4px #103b2a0a; }
nav a.router-link-active::after { content:""; width:6px; height:6px; border-radius:50%; margin-left:auto; background:#82d251; }
nav a svg { transition:transform .18s; }
nav a:not(.router-link-active):hover svg { transform:translateX(2px); }
nav a.router-link-active svg { stroke-width: 2.2; }
nav a:first-of-type.router-link-active svg { fill: var(--green); }
.side-cta { margin-top: auto; text-align: center; padding: 16px 13px; border-radius: 13px; color: var(--green); }
.side-cta h2 { margin: 8px 0 5px; }
.side-cta p { font-size: 13px; color: var(--muted); text-wrap: balance; }
.side-cta .btn { margin-top: 15px; width: 100%; padding-inline: 10px; }
.workspace-body { margin-left: var(--side); }
header { position:relative; z-index:5; min-height: 74px; display: flex; align-items: center; gap: 12px; padding: 12px 24px; background: #f1f3f2; border-bottom: 1px solid var(--line); }
.page-head { margin-right: auto; }
h1 { font-size: 17px; }
.page-head p { color: #606764; font: 500 15px/1.4 var(--display); }
.finder { display: flex; align-items: center; gap: 5px; padding: 7px 10px 7px 14px; color: #626967; background: #fff; border-radius: 9px; width: min(24vw,310px); border: 1px solid #edefee; font: 500 15px/1.4 var(--display); }
.finder span { margin: 0 auto 0 5px; }
kbd { padding: 3px 5px; min-width: 24px; text-align:center; color:#59655f; background:#fbfcfb; box-shadow:0 1px 0 #e2e7e4; border: 1px solid var(--line); border-radius: 5px; font: 500 12px/1.4 var(--font); }
.profile { border-left: 1px solid #dce1de; padding-left: 18px; }
.quick { display:flex; align-items:center; justify-content:center; height:36px; width:36px; border-radius:50%; color:#5d6461; }
.quick:hover, .quick.router-link-active { background:white; color:var(--green); box-shadow:0 1px 4px #103b2a0a; }
.quick svg { transition:transform .25s; }
.quick:first-of-type:hover svg { transform:rotate(35deg); }
main { padding: 18px 24px 30px; max-width: 1740px; margin: 0 auto; }
main:focus { outline:none; }
.finder-modal { width:min(535px,94vw); max-height:none; margin:clamp(24px,11dvh,92px) auto auto; padding:0; border:0; box-shadow:0 20px 70px #07211c33; }
.finder-modal[open] { animation:reveal .16s ease-out; }
.finder-modal::backdrop, .scrim { background:#09271f4d; backdrop-filter:blur(3px); }
.search-content { display:flex; flex-direction:column; max-height:82dvh; }
.finder-modal form { padding:14px 18px; border-bottom:1px solid var(--line); color:var(--muted); }
.search-results { overflow-y:auto; overscroll-behavior:contain; padding:2px 12px 12px; scrollbar-width:thin; }
.group-title { margin-block:12px 6px; }
.search-row { text-align:left; overflow-wrap:anywhere; font-size:14px; }
.search-row svg:first-child { color:#628170; }
.search-row:is(:hover,:focus-visible) svg { color:var(--green); }
.return { margin-left:auto; opacity:0; }
.search-row:is(:hover,:focus-visible) .return { opacity:1; }
.shortcuts { display:flex; gap:20px; align-items:center; border-top:1px solid var(--line); padding:15px 20px; font-size:12px; color:var(--muted); background:#fafbfa; }
.shortcuts kbd { font-size:11px; color:#47564f; background:white; }
:global(body:has(.workspace aside.revealed)), :global(body:has(.finder-modal[open])) { overflow:hidden; }
.reminder { display: flex; flex-wrap: wrap; gap: 5px 10px; background: #ebfbe3; margin-bottom: 14px; border-radius: 12px; padding: 12px 16px; font-size: 13px; }
.on-phone, .scrim { display: none; }
@media(max-width:1040px) {
  aside { display:none; width:min(306px,88vw); padding-top:max(16px,env(safe-area-inset-top)); padding-bottom:max(18px,env(safe-area-inset-bottom)); }
  aside.revealed { display:flex; animation:drawer .18s ease-out; border-radius:0 18px 18px 0; box-shadow:0 0 50px #052a2024; }
  @keyframes drawer { from { transform:translateX(-100%); } }
  .side-head { margin-bottom:23px; }
  nav a, .popover a, .popover button { min-height:44px; }
  header { position:sticky; top:0; background:#f1f3f2f5; backdrop-filter:blur(12px); }
  main { scroll-margin-top:74px; }
  .workspace-body { margin: 0; }
  main, header { padding-inline: 20px; }
  .on-phone { display: inline-flex; }
  .scrim { display: block; position: fixed; inset: 0; z-index: 7; }
}
@media(max-width:930px) {
  .finder { width: 36px; height: 36px; padding: 0; justify-content: center; border-radius: 50%; }
  .finder span, kbd { display: none; }
  header { gap: 12px; }
}
@media(max-width:680px) {
  header { min-height:64px; gap:8px; }
  .finder, .on-phone, .quick, .profile > .avatar { width:39px; height:39px; }
  .shortcuts { display:none; }
  .finder-modal form { padding:12px; gap:5px; }
  .search-row { min-height:46px; }
  .finder-modal { margin-top:24px; }
  .finder-modal form > svg { display:none; }
  header, main { padding-inline: 14px; }
  main { padding-top: 14px; }
  .page-head p, .quick:nth-of-type(1) { display: none; }
  .profile { padding: 0; border: 0; }
  .quick { background: white; padding: 8px; border-radius: 50%; }
}
@media(max-width:370px) { .quick { display: none; } }
</style>
