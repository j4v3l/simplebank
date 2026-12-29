<script setup lang="ts">
import type { User } from '~/types'

definePageMeta({ layout: 'auth' })
useHead({ title: 'Verify email' })
const { user, api } = useBank()
const route = useRoute()
const pending = ref(true)
const error = ref('')
onMounted(async () => {
  const { email_id, secret_code } = route.query
  try {
    if (!email_id || !secret_code) throw new Error('This link is incomplete. Request a new one in Settings.')
    await api('/auth/verify', { email_id: Number(email_id), secret_code })
    if (user.value) user.value = await api<User>('/me')
  }
  catch (e) { error.value = (e as Error).message }
  finally { pending.value = false }
})
</script>

<template>
  <section class="panel auth">
    <BankBrand />
    <h1>{{ pending ? 'Verifying email…' : error ? 'Verification failed' : 'Email verified' }}</h1>
    <p v-if="error" class="form-error" role="alert">{{ error }}</p>
    <NuxtLink v-if="!pending" class="btn" :to="user ? (error ? '/settings' : '/dashboard') : '/login'">
      {{ user ? (error ? 'Go to settings' : 'Open dashboard') : 'Log in' }}
    </NuxtLink>
  </section>
</template>
