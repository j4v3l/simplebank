<script setup lang="ts">
import { CheckCircle2, ExternalLink, KeyRound, UserRound, WalletMinimal } from '@lucide/vue'
import type { User } from '~/types'

const { api, user, bank, currency, logout, notify, open, walletOptions } = useBank()
const fullName = ref(user.value?.full_name)
const email = ref(user.value?.email)
const preferred = ref(user.value?.currency ?? currency.value)
const password = ref('')
const confirm = ref('')
const current = ref('')
const pending = ref(false)
const error = ref('')
const section = ref('')
async function submit(type: 'profile' | 'security' | 'preference' | 'resend') {
  if (!user.value || pending.value) return
  pending.value = true
  section.value = type
  error.value = ''
  try {
    if (type === 'resend') {
      await api('/auth/resend', {})
      notify('Check your local inbox for a new verification link.')
      return
    }
    if (type === 'security' && confirm.value !== password.value) throw new Error('Passwords do not match.')
    const body = type === 'security' ? { password: password.value, current_password: current.value }
      : type === 'profile' ? { full_name: fullName.value, email: email.value }
        : { currency: preferred.value }
    const profile = await api<User>('/auth/update', body)
    user.value = profile
    if (type === 'security') {
      current.value = password.value = confirm.value = ''
      notify('Password updated.')
    }
    else if (type === 'preference') {
      currency.value = profile.currency
      notify('Default wallet saved.')
    }
    else notify('Profile saved.')
  }
  catch (e) { error.value = (e as Error).message }
  finally { pending.value = false }
}
</script>

<template>
  <div v-if="user" class="preferences">
    <section class="panel profile">
      <h2><UserRound /> Profile</h2>
      <p class="muted">@{{ user.username }} · Member since {{ user.created_at.slice(0,10) }}</p>
      <form @submit.prevent="submit('profile')">
        <label class="field">Full name
          <input v-model.trim="fullName" required minlength="3" maxlength="100" autocomplete="name" pattern="[a-zA-Z ]+" title="Use letters and spaces only" :disabled="user.is_demo">
        </label>
        <label class="field">Email
          <input v-model.trim="email" required maxlength="200" autocomplete="email" type="email" :disabled="user.is_demo">
        </label>
        <p v-if="user.is_demo">The demo profile is shared. Its name, email and password are locked.</p>
        <p v-else-if="error && section === 'profile'" role="alert" class="form-error">{{ error }}</p>
        <button v-if="!user.is_demo" class="btn" :disabled="pending">Save profile</button>
      </form>
      <p v-if="user.is_email_verified" class="verified"><CheckCircle2 :size="17" /> Email verified</p>
      <div v-else-if="!user.is_demo" class="verify">
        <h3>Verify your email</h3>
        <p class="muted">Open the latest link sent to {{ user.email }}. Development mail stays on this computer.</p>
        <div class="fin-actions">
          <a class="btn small outline" href="http://localhost:8025/" target="_blank" rel="noreferrer">Open local inbox <ExternalLink :size="14" /></a>
          <button class="btn small lime" :disabled="pending" @click="submit('resend')">Resend link</button>
        </div>
        <p v-if="section === 'resend' && error" role="alert" class="form-error">{{ error }}</p>
      </div>
      <button class="btn outline" @click="logout">Sign out</button>
    </section>
    <section class="panel">
      <h2><WalletMinimal /> Preferences</h2>
      <form @submit.prevent="submit('preference')">
        <div class="field">Default wallet
          <BankSelect v-model="preferred" label="Default wallet" :options="walletOptions" variant="field" />
        </div>
        <p class="muted">Choose which wallet appears when you log in.</p>
        <p v-if="section === 'preference' && error" role="alert" class="form-error">{{ error }}</p>
        <div class="fin-actions">
          <button class="btn lime" :disabled="pending">Save preference</button>
          <button v-if="bank.accounts.length < 4" type="button" class="btn outline" @click="open('account')">Open a wallet</button>
        </div>
      </form>
    </section>
    <section class="panel">
      <h2><KeyRound /> Security</h2>
      <p v-if="user.is_demo" class="muted">Sign out to leave this shared session and access your personal account.</p>
      <form v-else @submit.prevent="submit('security')">
        <label class="field">Current password
          <input v-model="current" type="password" autocomplete="current-password" required>
        </label>
        <label class="field">New password
          <input v-model="password" type="password" autocomplete="new-password" minlength="6" maxlength="72" required>
          <small>Use at least six characters.</small>
        </label>
        <label class="field">Confirm new password
          <input v-model="confirm" type="password" autocomplete="new-password" required>
        </label>
        <p v-if="section === 'security' && error" role="alert" class="form-error">{{ error }}</p>
        <button class="btn" :disabled="pending">Change password</button>
      </form>
    </section>
  </div>
</template>

<style scoped>
.preferences { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:var(--gap); align-items:start; }
.panel, form, .verify { display:grid; gap:17px; }
.panel { padding:clamp(16px,2vw,32px); }
.profile { grid-row:span 2; }
h2, .verified { display:flex; align-items:center; gap:9px; }
.verified { color:#397238; }
.btn { justify-self:start; }
p { overflow-wrap:anywhere; }
.verify { background:#f5f9f3; border-radius:14px; padding:18px; gap:10px; }
@media(max-width:780px) { .preferences { grid-template-columns:minmax(0,1fr); } }
</style>
