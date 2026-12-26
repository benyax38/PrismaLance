import { afterEach, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import App from '../../app/App'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

function success() {
  return Response.json({ status: 'ok', checks: { database: 'ok', storage: 'ok' } })
}

it('consulta el estado al entrar en la ruta principal', async () => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(success()))
  render(<MemoryRouter><App /></MemoryRouter>)
  expect(screen.getByRole('status').textContent).toContain('cargando')
  expect(fetch).toHaveBeenCalledWith('/api/health', { credentials: 'include' })
  await screen.findByText('database: ok')
  expect(screen.getByRole('status').textContent).toContain('ok')
})

it('muestra el detalle del error y lo limpia al reintentar con éxito', async () => {
  vi.stubGlobal('fetch', vi.fn()
    .mockResolvedValueOnce(Response.json({
      error: { message: 'Algún componente no responde', details: { storage: 'sin acceso' } },
    }, { status: 503 }))
    .mockResolvedValueOnce(success()))
  render(<MemoryRouter><App /></MemoryRouter>)
  expect((await screen.findByRole('alert')).textContent).toBe('Algún componente no responde')
  screen.getByText('storage: sin acceso')
  fireEvent.click(screen.getByRole('button', { name: 'Reintentar' }))
  await screen.findByText('storage: ok')
  expect(screen.queryByRole('alert')).toBeNull()
  expect(screen.queryByText('storage: sin acceso')).toBeNull()
})
