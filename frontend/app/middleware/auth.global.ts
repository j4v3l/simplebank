import type { User } from '~/types'

export default defineNuxtRouteMiddleware(async (to) => {
  const { ready, user, api, login, refresh, notify } = useBank()
  const isPublic = ['/', '/login', '/register', '/verify'].includes(to.path)
  if (!ready.value) {
    const profile = await api<User | { signedOut: true }>('/me').catch(() => null)
    if (profile && 'username' in profile) await login(profile).catch((error: Error) => notify(error.message))
    ready.value = true
  }
  else if (user.value && !isPublic) {
    await refresh().catch((error: Error) => notify(error.message))
  }
  if (!user.value && !isPublic) return navigateTo('/login')
  if (user.value && ['/register', '/login'].includes(to.path)) return navigateTo('/dashboard')
})
