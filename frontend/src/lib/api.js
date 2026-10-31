// Cliente HTTP mínimo. credentials: 'include' envía la cookie de sesión.
export async function apiGet(path) {
  const res = await fetch(`/api${path}`, { credentials: 'include' })
  const body = await res.json().catch(() => null)
  if (!res.ok) {
    const message = body?.error?.message ?? `Error HTTP ${res.status}`
    throw Object.assign(new Error(message), { status: res.status, body })
  }
  return body
}
