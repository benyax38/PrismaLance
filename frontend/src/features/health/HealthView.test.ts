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
  it('muestra el error y el detalle cuando la API falla', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: false,
      status: 503,
      json: () => Promise.resolve({ error: { message: 'Algún componente no responde', details: { storage: 'sin acceso' } } }),
    }))

    const wrapper = mount(HealthView)
    await flushPromises()

    expect(wrapper.get('.error').text()).toContain('Algún componente no responde')
    expect(wrapper.text()).toContain('storage: sin acceso')
  })
})
