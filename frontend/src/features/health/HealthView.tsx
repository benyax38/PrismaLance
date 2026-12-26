import { useEffect, useState } from 'react'
import { ApiError, apiGet } from '../../lib/api'

interface Health {
  status: string
  checks: Record<string, unknown>
}

const loading = { status: 'cargando', checks: {} }

export default function HealthView() {
  const [health, setHealth] = useState<Health & { error?: string }>(loading)
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    let active = true
    setHealth(loading)
    apiGet<Health>('/health').then(data => {
      if (active) setHealth(data)
    }).catch(err => {
      if (!active) return
      setHealth({
        status: 'error',
        checks: err instanceof ApiError ? err.body?.error?.details ?? {} : {},
        error: err instanceof Error ? err.message : String(err),
      })
    })
    return () => { active = false }
  }, [attempt])

  return (
    <section>
      <h1>Estado del sistema</h1>
      <p data-test="status" role="status">Estado: <strong>{health.status}</strong></p>
      {health.error && <p className="error" role="alert">{health.error}</p>}
      <ul>
        {Object.entries(health.checks).map(([name, value]) => (
          <li key={name}>{name}: {typeof value === 'object' ? JSON.stringify(value) : String(value)}</li>
        ))}
      </ul>
      <button onClick={() => setAttempt(n => n + 1)}>Reintentar</button>
    </section>
  )
}
