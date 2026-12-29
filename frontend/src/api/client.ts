// The only module that calls fetch, builds URLs and parses error responses.
import type {
  ApiErrorBody,
  DailySales,
  FieldError,
  Movement,
  Order,
  OrderInput,
  OrderSummary,
  Page,
  Product,
  ProductInput,
  ProductQuery,
  StockInput,
  Summary,
} from './types.ts'

/** Every failed call rejects with this, including network failures (status 0). */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly fields: FieldError[]
  readonly sku: string | undefined
  readonly available: number | undefined

  constructor(status: number, body: ApiErrorBody) {
    super(body.message)
    this.name = 'ApiError'
    this.status = status
    this.code = body.code
    this.fields = body.fields ?? []
    this.sku = body.sku
    this.available = body.available
  }
}

const unreachable: ApiErrorBody = {
  code: 'UNREACHABLE',
  message: 'Cannot reach the server. Check that it is running, then try again.',
}

function isErrorEnvelope(value: unknown): value is { error: ApiErrorBody } {
  if (typeof value !== 'object' || value === null || !('error' in value)) return false
  const { error } = value
  return (
    typeof error === 'object' &&
    error !== null &&
    'code' in error &&
    typeof error.code === 'string' &&
    'message' in error &&
    typeof error.message === 'string'
  )
}

/** Turns a failed response into an ApiError, even when a proxy answered instead of the API. */
export function parseError(status: number, text: string): ApiError {
  try {
    const body: unknown = JSON.parse(text)
    if (isErrorEnvelope(body)) return new ApiError(status, body.error)
  } catch {
    // Not JSON: the proxy answers in plain text or HTML when the API is down.
  }
  return new ApiError(status, unreachable)
}

interface Options {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
  idempotencyKey?: string
  signal?: AbortSignal
}

async function request<T>(path: string, { method = 'GET', body, idempotencyKey, signal }: Options = {}): Promise<T> {
  const headers = new Headers()
  if (body !== undefined) headers.set('Content-Type', 'application/json')
  if (idempotencyKey !== undefined) headers.set('Idempotency-Key', idempotencyKey)

  let status: number
  let text: string
  try {
    const response = await fetch(`/api${path}`, {
      method,
      signal,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    status = response.status
    text = await response.text()
    if (!response.ok) throw parseError(status, text)
  } catch (error) {
    if (error instanceof ApiError || signal?.aborted) throw error
    throw new ApiError(0, unreachable)
  }
  if (status === 204) return undefined as T
  try {
    return JSON.parse(text) as T
  } catch {
    throw new ApiError(status, unreachable)
  }
}

export function productListPath({ search, status, page, limit }: ProductQuery): string {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) })
  if (search) params.set('search', search)
  if (status) params.set('status', status)
  return `/products?${params}`
}

export const api = {
  listProducts: (query: ProductQuery, signal?: AbortSignal) =>
    request<Page<Product>>(productListPath(query), { signal }),
  createProduct: (body: ProductInput) => request<Product>('/products', { method: 'POST', body }),
  updateProduct: (id: number, body: ProductInput) =>
    request<Product>(`/products/${id}`, { method: 'PUT', body }),
  deleteProduct: (id: number) => request<void>(`/products/${id}`, { method: 'DELETE' }),
  adjustStock: (id: number, body: StockInput) =>
    request<Product>(`/products/${id}/stock`, { method: 'POST', body }),
  listMovements: (id: number, signal?: AbortSignal) =>
    request<{ data: Movement[] }>(`/products/${id}/movements`, { signal }),
  getSummary: (signal?: AbortSignal) => request<Summary>('/summary', { signal }),
  /** The server decides which day "today" is. */
  getTodaySales: (signal?: AbortSignal) => request<DailySales>('/reports/daily-sales', { signal }),

  listOrders: (page: number, limit: number, signal?: AbortSignal) =>
    request<Page<OrderSummary>>(`/orders?page=${page}&limit=${limit}`, { signal }),
  getOrder: (id: number, signal?: AbortSignal) => request<Order>(`/orders/${id}`, { signal }),
  /** Sending the same key and body again returns the first order instead of a second one. */
  createOrder: (body: OrderInput, idempotencyKey: string) =>
    request<Order>('/orders', { method: 'POST', body, idempotencyKey }),
  cancelOrder: (id: number) => request<Order>(`/orders/${id}/cancel`, { method: 'POST' }),
}
