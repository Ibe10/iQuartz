// Pure logic of the order form. Errors are keyed by the same paths the server
// uses ("customer", "items[0].sku"), so local and server errors share one place
// in the UI.
import type { ApiError } from '../api/client.ts'
import type { OrderInput } from '../api/types.ts'
import { formatNumber } from './format.ts'
import { qtyError, type FormErrors } from './validation.ts'

export interface OrderLine {
  sku: string
  qty: string
}

export const skuField = (index: number) => `items[${index}].sku`
export const qtyField = (index: number) => `items[${index}].qty`

export function validateOrder(
  customer: string,
  lines: OrderLine[],
): { ok: true; value: OrderInput } | { ok: false; errors: FormErrors } {
  const errors: FormErrors = {}
  if (!customer.trim()) errors.customer = 'Enter a customer name'

  const seen = new Set<string>()
  lines.forEach((line, index) => {
    const sku = line.sku.trim()
    if (!sku) errors[skuField(index)] = 'Choose a product'
    else if (seen.has(sku)) errors[skuField(index)] = 'Already in this order; combine the lines'
    seen.add(sku)
    const problem = qtyError(line.qty)
    if (problem) errors[qtyField(index)] = problem
  })
  if (Object.keys(errors).length > 0) return { ok: false, errors }
  return {
    ok: true,
    value: {
      customer: customer.trim(),
      items: lines.map((line) => ({ sku: line.sku.trim(), qty: Number(line.qty) })),
    },
  }
}

/**
 * Splits a server error into a message for the whole form and messages for
 * individual fields. Nothing is dropped: a message without a visible field ends
 * up in the form message.
 */
export function explainOrderError(error: ApiError, lines: OrderLine[]): { message: string; fields: FormErrors } {
  if (error.code === 'INSUFFICIENT_STOCK' && error.sku !== undefined && error.available !== undefined) {
    const available = formatNumber(error.available)
    const index = lines.findIndex((line) => line.sku.trim() === error.sku)
    return {
      message: `Not enough stock for ${error.sku}: only ${available} available. The order was not created and no stock was changed.`,
      fields: index === -1 ? {} : { [qtyField(index)]: `Only ${available} available` },
    }
  }
  if (error.status === 0 || error.status >= 500) {
    // The request may have been processed before the connection broke.
    return {
      message: `${error.message} If you submit this form again unchanged, the order will not be created twice.`,
      fields: {},
    }
  }
  if (error.fields.length === 0) return { message: error.message, fields: {} }

  const visible = new Set(['customer', ...lines.flatMap((_, index) => [skuField(index), qtyField(index)])])
  const fields: FormErrors = {}
  const rest: string[] = []
  for (const { field, message } of error.fields) {
    if (visible.has(field)) fields[field] = message.charAt(0).toUpperCase() + message.slice(1)
    else rest.push(`${field} ${message}`)
  }
  return { message: ['The order was not created. Please fix the problems below.', ...rest].join(' '), fields }
}
