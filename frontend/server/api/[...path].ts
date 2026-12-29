// The browser never receives a gateway token in a JSON response. Only the
// session cookie is translated to the private Go session header.
export default defineEventHandler(async (event) => {
  const path = getRouterParam(event, 'path') ?? ''
  const method = getMethod(event)
  const read = ['me', 'bank'].includes(path)
  if (!read && !/^(?:assistant|auth\/[a-z]+|bank\/[a-z]+(?:\/update)?)$/.test(path)) {
    throw createError({ statusCode: 404 })
  }
  if (method !== (read ? 'GET' : 'POST')) throw createError({ statusCode: 405 })
  const url = getRequestURL(event)
  const origin = getHeader(event, 'origin')
  if (origin && origin !== url.origin) throw createError({ statusCode: 403 })
  if (!read && getHeader(event, 'content-type')?.split(';')[0] !== 'application/json') {
    throw createError({ statusCode: 415 })
  }
  const session = getCookie(event, 'sb_session')
  setHeader(event, 'Cache-Control', 'private, no-store')
  const expected = getHeader(event, 'x-expected-user')
  if (!session && !expected && path === 'me') return { signedOut: true }
  const key = getHeader(event, 'idempotency-key')
  const config = useRuntimeConfig(event)
  const response = await fetch(config.apiProxyTarget + '/v1/' + path, {
    method,
    redirect: 'error',
    body: read ? undefined : await readRawBody(event),
    headers: {
      'Content-Type': 'application/json',
      ...(session && { 'X-Bank-Session': session }),
      ...(expected && { 'X-Expected-User': expected }),
      ...(key && { 'Idempotency-Key': key }),
    },
    signal: AbortSignal.timeout(path === 'assistant' ? 90000 : 25000),
  }).catch(() => null)
  if (!response) {
    setResponseStatus(event, 502)
    return { message: 'The banking service is unavailable. Please try again.' }
  }

  const options = { path: '/api', secure: url.protocol === 'https:', httpOnly: true, sameSite: 'lax' as const }
  const token = response.headers.get('x-bank-session')
  if (path === 'auth/logout' && response.ok) {
    deleteCookie(event, 'sb_session', options)
  }
  else if (token) {
    setCookie(event, 'sb_session', token, { ...options, maxAge: 30 * 86400 })
  }

  setResponseStatus(event, response.status)
  return response.json()
})
