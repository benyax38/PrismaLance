import { defineStore } from 'pinia'
import { ApiError, apiGet } from '../lib/api'

interface Health {
  status: string
  checks: Record<string, unknown>
}

export const useHealthStore = defineStore('health', {
  state: (): Health & { error: string | null } => ({ status: 'cargando', checks: {}, error: null }),
  actions: {
    async load() {
      this.status = 'cargando'
      this.error = null
      try {
        const data = await apiGet<Health>('/health')
        this.status = data.status
        this.checks = data.checks
      } catch (err) {
        this.status = 'error'
        this.checks = (err instanceof ApiError && err.body?.error?.details) || {}
        this.error = err instanceof Error ? err.message : String(err)
      }
    },
  },
})
