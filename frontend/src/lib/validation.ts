// Quick checks before a request is sent. The server stays the authority: it
// repeats all of them and also knows the current stock.
import type { ProductInput } from '../api/types.ts'

export const MAX_QTY = 1_000_000
const MAX_PRICE = 2_147_483_647

/** Error messages by field name; an empty object means valid. */
export type FormErrors = Record<string, string>

/** Accepts plain digits only: "1.5", "1e3" and "-2" are all null. */
export function parseWholeNumber(text: string): number | null {
  const trimmed = text.trim()
  if (!/^\d+$/.test(trimmed)) return null
  const value = Number(trimmed)
  return Number.isSafeInteger(value) ? value : null
}

export function qtyError(text: string): string | null {
  if (text.trim() === '') return 'Enter a quantity'
  const qty = parseWholeNumber(text)
  if (qty === null || qty === 0) return 'Must be a whole number greater than 0'
  if (qty > MAX_QTY) return 'Must be at most 1.000.000'
  return null
}

export interface ProductForm {
  sku: string
  name: string
  price: string
  is_active: boolean
}

export function validateProduct(
  form: ProductForm,
): { ok: true; value: ProductInput } | { ok: false; errors: FormErrors } {
  const errors: FormErrors = {}
  const sku = form.sku.trim()
  const name = form.name.trim()
  const price = parseWholeNumber(form.price)
  if (!sku) errors.sku = 'Enter a SKU'
  if (!name) errors.name = 'Enter a name'
  if (price === null) errors.price = 'Must be a whole number, 0 or more'
  else if (price > MAX_PRICE) errors.price = 'Must be at most 2.147.483.647'
  if (price === null || Object.keys(errors).length > 0) return { ok: false, errors }
  return { ok: true, value: { sku, name, price, is_active: form.is_active } }
}
