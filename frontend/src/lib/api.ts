// Formato de error de la API (Architecture.md §10).
interface ErrorBody {
  error?: { message?: string; details?: Record<string, unknown> }
}

export class ApiError extends Error {
  constructor(message: string, readonly status: number, readonly body: ErrorBody | null) {
    super(message)
  }
}

// Cliente HTTP mínimo. credentials: 'include' envía la cookie de sesión.
export async function apiGet<T>(path: string): Promise<T> {
  const res = await fetch(`/api${path}`, { credentials: 'include' })
  const body = await res.json().catch(() => null)
  if (!res.ok) {
    throw new ApiError(body?.error?.message ?? `Error HTTP ${res.status}`, res.status, body)
  }
  return body
}
