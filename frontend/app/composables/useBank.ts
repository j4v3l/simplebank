import type { Action, Bank, User } from '~/types'

const empty = (): Bank => ({ accounts: [], entries: [], invoices: [], cards: [], rates: null })

export function useBank() {
  const user = useState<User | null>('user', () => null)
  const bank = useState<Bank>('bank', empty)
  const currency = useState('currency', () => 'USD')
  const account = computed(() => bank.value.accounts.find(a => a.currency === currency.value))
  const walletOptions = computed(() => bank.value.accounts.map(a => ({
    value: a.currency, label: a.currency, currency: a.currency, detail: money(a.balance, a.currency),
  })))
  const action = useState<{ type: Action, id?: number } | null>('action', () => null)
  const ready = useState('ready', () => false)
  const { $sessionChannel } = useNuxtApp()
  const loaded = useState('loaded', () => false)
  const loading = useState('loading', () => false)
  const notice = useState('notice', () => '')
  const revision = useState('revision', () => 0)
  const router = useRouter()

  function notify(message: string) {
    notice.value = message
    setTimeout(() => {
      if (notice.value === message) notice.value = ''
    }, 4500)
  }

  function reset() {
    revision.value++
    loading.value = false
    loaded.value = false
    user.value = null
    bank.value = empty()
    currency.value = 'USD'
    action.value = null
    notice.value = ''
  }

  async function api<T>(path: string, body?: object, key?: string): Promise<T> {
    try {
      const data = await $fetch<T>('/api' + path, {
        method: body ? 'POST' : 'GET',
        body,
        headers: {
          ...(key && { 'Idempotency-Key': key }),
          ...(user.value && { 'X-Expected-User': user.value.username }),
        },
        retry: 0,
      }) as T
      if (['/auth/login', '/auth/register', '/auth/demo', '/auth/logout'].includes(path)) {
        $sessionChannel?.postMessage('changed')
      }
      return data
    }
    catch (error) {
      const response = error as { status?: number, data?: { message?: string } }
      if (response.status === 401 && user.value) {
        reset()
        await router.replace('/login')
      }
      throw new Error(response.data?.message || 'Unable to reach SimpleBank. Please try again.', { cause: error })
    }
  }

  async function refresh() {
    const id = ++revision.value
    loading.value = true
    try {
      const result = await api<Bank>('/bank')
      if (revision.value !== id) return
      loaded.value = true
      bank.value = result
      if (!account.value) currency.value = result.accounts[0]?.currency ?? 'USD'
    }
    finally {
      if (revision.value === id) loading.value = false
    }
  }

  async function login(profile: User) {
    reset()
    user.value = profile
    currency.value = profile.currency
    ready.value = true
    await refresh()
  }

  async function logout() {
    try {
      await api('/auth/logout', {})
      reset()
      await router.replace('/')
    }
    catch (error) {
      notify((error as Error).message)
    }
  }

  async function mutate(path: string, body: object, key: string = crypto.randomUUID()) {
    const result = await api<{ message: string }>(path, body, key)
    // A failed read after a committed write must not invite a second payment.
    await refresh().catch(() => notify('Saved. Reload to update your balances.'))
    return result
  }

  return {
    user, bank, account, currency, walletOptions, action, notice, loading, loaded, ready,
    notify, refresh, api, mutate, login, logout,
    open(type: Action, id?: number) { action.value = { type, id } },
    close() { action.value = null },
  }
}
