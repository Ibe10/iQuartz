import { describe, expect, it } from 'vitest'
import { qtyError, validateProduct } from './validation.ts'

describe('qtyError', () => {
  it.each(['1', ' 25 ', '1000000'])('accepts %j', (text) => expect(qtyError(text)).toBeNull())
  it.each(['', '  ', '0', '-1', '1.5', '1,5', '1e3', 'abc', '1000001', '99999999999999999999'])(
    'rejects %j',
    (text) => expect(qtyError(text)).toEqual(expect.any(String)),
  )
})

describe('validateProduct', () => {
  it('trims text and converts the price', () => {
    expect(validateProduct({ sku: ' A-1 ', name: ' Soap ', price: '0', is_active: false })).toEqual({
      ok: true,
      value: { sku: 'A-1', name: 'Soap', price: 0, is_active: false },
    })
  })
  it('reports every invalid field', () => {
    const result = validateProduct({ sku: ' ', name: '', price: '10.5', is_active: true })
    expect(result.ok ? [] : Object.keys(result.errors)).toEqual(['sku', 'name', 'price'])
  })
  it('rejects a price the database cannot store', () => {
    expect(validateProduct({ sku: 'A', name: 'A', price: '3000000000', is_active: true }).ok).toBe(false)
  })
})
