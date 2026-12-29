<script setup lang="ts">
const { notice, user, currency } = useBank()
const chat = useState<unknown[]>('assistant', () => [])
watch([() => user.value?.username, currency], () => { chat.value = [] })
useHead({ titleTemplate: title => title && title !== 'SimpleBank' ? title + ' · SimpleBank' : 'SimpleBank' })
</script>

<template>
  <NuxtLoadingIndicator color="#76ce49" />
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
  <div role="status" aria-live="polite" class="notice">{{ notice }}</div>
</template>

<style>
.notice { position: fixed; bottom: 26px; color: white; background: var(--green); left: 50%; transform: translateX(-50%); padding: 14px 22px; width: max-content; max-width: calc(100vw - 32px); border-radius: 15px; z-index: 200; box-shadow: 0 10px 40px #062f2830; overflow-wrap: anywhere; }
.notice:empty { display: none; }
</style>
