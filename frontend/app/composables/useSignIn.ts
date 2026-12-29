import type { User } from '~/types'

export function useSignIn() {
  const { api, login, notify } = useBank()
  const pending = ref(false)
  const failure = ref('')

  async function signIn(type: 'login' | 'register' | 'demo', data: object = {}) {
    if (pending.value) return
    failure.value = ''
    pending.value = true
    try {
      const profile = await api<User>('/auth/' + type, data)
      await login(profile).catch((error: Error) => notify(error.message))
      await navigateTo('/dashboard')
    }
    catch (error) {
      failure.value = (error as Error).message
    }
    finally { pending.value = false }
  }
  return { signIn, pending, failure }
}
