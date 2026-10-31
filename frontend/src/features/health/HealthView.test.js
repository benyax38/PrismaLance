import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import HealthView from './HealthView.vue'

describe('HealthView', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('muestra el estado que devuelve la API', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ status: 'ok', checks: { database: 'ok', storage: 'ok' } }),
    }))

    const wrapper = mount(HealthView)
    await flushPromises()

    expect(wrapper.get('[data-test="status"]').text()).toContain('ok')
    expect(wrapper.text()).toContain('database: ok')
  })
})
