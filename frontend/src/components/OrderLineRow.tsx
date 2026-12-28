import { useId } from 'react'
import { useProducts } from '../hooks/queries.ts'
import { useDebounce } from '../hooks/useDebounce.ts'
import { formatNumber, formatRupiah } from '../lib/format.ts'
import type { OrderLine } from '../lib/order.ts'
import { Field } from './Field.tsx'

interface Props {
  line: OrderLine
  skuError: string | undefined
  qtyError: string | undefined
  onChange: (patch: Partial<OrderLine>) => void
  /** Missing when this is the only line. */
  onRemove: (() => void) | undefined
}

/** One order line. The SKU input searches active products on the server as you type. */
export function OrderLineRow({ line, skuError, qtyError, onChange, onRemove }: Props) {
  const listId = useId()
  const search = useDebounce(line.sku.trim())
  const { data } = useProducts({ search, status: 'active', page: 1, limit: 20 })
  const product = data?.data.find((candidate) => candidate.sku === line.sku.trim())

  return (
    <li className="order-line">
      <div>
        <Field
          label="Product"
          placeholder="Type a SKU or name"
          autoComplete="off"
          list={listId}
          value={line.sku}
          error={skuError}
          onChange={(event) => onChange({ sku: event.target.value })}
        />
        <datalist id={listId}>
          {data?.data.map((option) => (
            <option key={option.id} value={option.sku}>
              {option.name} · {formatNumber(option.stock)} in stock
            </option>
          ))}
        </datalist>
        {product && (
          <p className="muted order-line-info">
            {product.name} · {formatRupiah(product.price)} · {formatNumber(product.stock)} in stock
          </p>
        )}
      </div>
      <Field
        label="Quantity"
        inputMode="numeric"
        autoComplete="off"
        value={line.qty}
        error={qtyError}
        onChange={(event) => onChange({ qty: event.target.value })}
      />
      <button type="button" className="order-line-remove" disabled={!onRemove} onClick={onRemove}>
        Remove
      </button>
    </li>
  )
}
