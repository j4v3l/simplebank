// A retry with an unchanged body must reuse its receipt key after a lost response.
export function usePosting() {
  const { mutate } = useBank()
  const pending = ref(false)
  const failure = ref('')
  let fingerprint = ''
  let key = ''
  function reset() {
    failure.value = ''
    fingerprint = ''
  }
  async function post(path: string, body: object) {
    if (pending.value) return
    const next = path + JSON.stringify(body)
    if (fingerprint !== next) {
      key = crypto.randomUUID()
      fingerprint = next
    }
    pending.value = true
    failure.value = ''
    try {
      const receipt = await mutate('/bank/' + path, body, key)
      reset()
      return receipt
    } catch (error) {
      failure.value = error instanceof Error ? error.message : 'Unable to save. Please try again.'
    } finally {
      pending.value = false
    }
  }
  return { pending, failure, post, reset }
}
