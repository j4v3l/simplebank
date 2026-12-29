// Synchronize logins without exposing the session cookie or profile to JS storage.
export default defineNuxtPlugin(() => {
  if (typeof BroadcastChannel === 'undefined') return
  const channel = new BroadcastChannel('simplebank-session')
  channel.onmessage = () => window.location.reload()
  if (import.meta.hot) import.meta.hot.dispose(() => channel.close())
  return { provide: { sessionChannel: channel } }
})
