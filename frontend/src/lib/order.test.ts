import { describe, expect, it } from 'vitest'
import { ApiError } from '../api/client.ts'
import { explainOrderError, validateOrder } from './order.ts'

describe('validateOrder', () => {
  it('builds the request without any price', () => {
    expect(validateOrder(' Toko Maju ', [{ sku: ' A ', qty: '2' }])).toEqual({
      ok: true,
      value: { customer: 'Toko Maju', items: [{ sku: 'A', qty: 2 }] },
    })
  })
  it('reports every problem on its own line', () => {
    const result = validateOrder(' ', [
      { sku: 'A', qty: '1' },
      { sku: 'A ', qty: '0' },
      { sku: '', qty: '1.5' },
    ])
    expect(result.ok ? [] : Object.keys(result.errors).sort()).toEqual([
      'customer',
      'items[1].qty',
      'items[1].sku',
      'items[2].qty',
      'items[2].sku',
    ])
  })
})

describe('explainOrderError', () => {
  const lines = [
    { sku: 'A', qty: '1' },
    { sku: 'B', qty: '9' },
  ]
  it('points at the line that ran out of stock, also when nothing is left', () => {
    const error = new ApiError(409, { code: 'INSUFFICIENT_STOCK', message: 'x', sku: 'B', available: 0 })
    const { message, fields } = explainOrderError(error, lines)
    expect(fields).toEqual({ 'items[1].qty': 'Only 0 available' })
    expect(message).toContain('Not enough stock for B: only 0 available')
  })
  it('keeps validation messages, with or without a matching field', () => {
    const error = new ApiError(400, {
      code: 'VALIDATION_ERROR',
      message: 'x',
      fields: [
        { field: 'items[0].sku', message: 'unknown SKU A' },
        { field: 'items', message: 'the order total is too large' },
      ],
    })
    const { message, fields } = explainOrderError(error, lines)
    expect(fields).toEqual({ 'items[0].sku': 'Unknown SKU A' })
    expect(message).toContain('the order total is too large')
  })
  it('says that a retry is safe when the outcome is unknown', () => {
    const error = new ApiError(0, { code: 'UNREACHABLE', message: 'Cannot reach the server.' })
    expect(explainOrderError(error, lines).message).toMatch(/^Cannot reach the server\. .*not be created twice/)
  })
  it('passes other errors through', () => {
    const error = new ApiError(422, { code: 'IDEMPOTENCY_KEY_REUSED', message: 'Key was used.' })
    expect(explainOrderError(error, lines)).toEqual({ message: 'Key was used.', fields: {} })
  })
})
