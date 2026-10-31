import { defineStore } from 'pinia'
import { apiGet } from '../lib/api'

export const useHealthStore = defineStore('health', {
  state: () => ({ status: 'cargando', checks: {}, error: null }),
  actions: {
    async load() {
      this.status = 'cargando'
      this.error = null
      try {
        const data = await apiGet('/health')
        this.status = data.status
        this.checks = data.checks
      } catch (err) {
        this.status = 'error'
        this.checks = err.body?.error?.details ?? {}
        this.error = err.message
      }
    },
  },
})
