import { cashSeries, exportActivity, filterEntries, monthsAgo, today, type Filters } from '~/lib/finance'

export function useActivity(report = false) {
  const { bank, account, currency } = useBank()
  const route = useRoute()
  function defaults(): Filters {
    const { q, from, to, category, currency: requested } = route.query
    const wallet = bank.value.accounts.find(a => a.currency === requested)
    if (wallet) currency.value = wallet.currency
    return {
      account: wallet?.id ?? (report ? (account.value?.id ?? 0) : 0),
      q: String(q ?? ''),
      from: String(from ?? ''),
      to: String(to ?? ''),
      category: String(category ?? '')
    }
  }
  const filters = ref(defaults())
  watch(() => route.fullPath, () => { filters.value = defaults() })
  watch(account, (a) => {
    if (a && (report || filters.value.account)) filters.value.account = a.id
  })
  const selected = ref<number[]>([])
  const rows = computed(() => filterEntries(bank.value.entries, filters.value))
  const focus = computed(() => rows.value.filter(e => e.account_id === account.value?.id))
  const totals = computed(() => flow(focus.value))
  const from = computed(() => filters.value.from || focus.value.at(-1)?.created_at.slice(0, 10) || monthsAgo(11))
  const to = computed(() => filters.value.to || today())
  const points = computed(() => cashSeries(focus.value, from.value, to.value))
  function download() {
    const checks = new Set(selected.value)
    exportActivity(checks.size ? rows.value.filter(e => checks.has(e.id)) : rows.value, bank.value.accounts)
  }
  return { filters, rows, selected, download, totals, points, focus }
}
