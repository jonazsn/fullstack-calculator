import { afterEach, vi } from 'vitest'
import { calculate, SERVER_UNAVAILABLE } from './api'

type FetchMock = ReturnType<typeof vi.fn>

function mockFetch(status: number, body: unknown) {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    json: async () => body,
  }))
}

afterEach(() => vi.unstubAllGlobals())

describe('calculate', () => {
  it('devuelve el resultado cuando todo sale bien', async () => {
    mockFetch(200, { result: 5 })
    await expect(calculate('add', 2, 3)).resolves.toBe(5)
    const [url, init] = (fetch as unknown as FetchMock).mock.calls[0]
    expect(url).toBe('/api/v1/calculate')
    expect(JSON.parse(init.body)).toEqual({ operation: 'add', a: 2, b: 3 })
  })

  it('omite b en operaciones unarias', async () => {
    mockFetch(200, { result: 3 })
    await calculate('sqrt', 9)
    const init = (fetch as unknown as FetchMock).mock.calls[0][1]
    expect(JSON.parse(init.body)).toEqual({ operation: 'sqrt', a: 9 })
  })

  it('lanza el mensaje de error que envía el servidor', async () => {
    mockFetch(422, { error: 'no se puede dividir entre cero' })
    await expect(calculate('divide', 1, 0)).rejects.toThrow('no se puede dividir entre cero')
  })

  it('muestra un mensaje amable si no hay conexión con el servidor', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    await expect(calculate('add', 1, 1)).rejects.toThrow(SERVER_UNAVAILABLE)
  })

  it('muestra el mismo mensaje amable si la respuesta no es JSON (proxy caído)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: false,
      json: async () => { throw new Error('no json') },
    }))
    await expect(calculate('add', 1, 1)).rejects.toThrow(SERVER_UNAVAILABLE)
  })
})
