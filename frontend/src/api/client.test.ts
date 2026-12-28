import { afterEach, describe, expect, it, vi } from 'vitest'
import { api, ApiError, parseError, productListPath } from './client.ts'

afterEach(() => vi.unstubAllGlobals())

describe('parseError', () => {
  it('keeps the details of an insufficient stock error', () => {
    const error = parseError(
      409,
      '{"error":{"code":"INSUFFICIENT_STOCK","message":"insufficient stock","sku":"A-1","available":0}}',
    )
    expect(error).toMatchObject({ status: 409, code: 'INSUFFICIENT_STOCK', sku: 'A-1', available: 0 })
  })
  it('keeps validation messages per field', () => {
    const fields = [{ field: 'items[1].qty', message: 'must be greater than 0' }]
    const text = JSON.stringify({ error: { code: 'VALIDATION_ERROR', message: 'x', fields } })
    expect(parseError(400, text).fields).toEqual(fields)
  })
  it.each(['', '<html>502</html>', '{}', 'null', '{"error":"text"}'])('survives a non-API body: %j', (text) => {
    expect(parseError(502, text)).toMatchObject({ status: 502, code: 'UNREACHABLE', fields: [] })
  })
})

describe('requests', () => {
  it('reports a network failure as an ApiError', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    const error: unknown = await api.deleteProduct(1).catch((reason: unknown) => reason)
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({ status: 0, code: 'UNREACHABLE' })
  })
  it('sends the idempotency key with an order', async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(new Response('{}', { status: 201 }))
    vi.stubGlobal('fetch', fetchMock)
    await api.createOrder({ customer: 'X', items: [] }, 'key-1')
    expect(new Headers(fetchMock.mock.calls[0]?.[1]?.headers).get('Idempotency-Key')).toBe('key-1')
  })
  it('handles 204 No Content', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })))
    await expect(api.deleteProduct(1)).resolves.toBeUndefined()
  })
})

describe('productListPath', () => {
  it('escapes the search text and leaves out empty filters', () => {
    expect(productListPath({ search: 'a&b 5%', status: null, page: 2, limit: 10 })).toBe(
      '/products?page=2&limit=10&search=a%26b+5%25',
    )
    expect(productListPath({ search: '', status: 'low_stock', page: 1, limit: 10 })).toBe(
      '/products?page=1&limit=10&status=low_stock',
    )
  })
})
