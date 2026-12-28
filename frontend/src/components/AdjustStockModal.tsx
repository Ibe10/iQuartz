import { useState, type FormEvent } from 'react'
import { ApiError } from '../api/client.ts'
import type { MovementType, Product } from '../api/types.ts'
import { useAdjustStock } from '../hooks/queries.ts'
import { formatNumber } from '../lib/format.ts'
import { qtyError } from '../lib/validation.ts'
import { ErrorNotice } from './ErrorNotice.tsx'
import { Field } from './Field.tsx'
import { Modal } from './Modal.tsx'

export function AdjustStockModal({ product, onClose }: { product: Product; onClose: () => void }) {
  const [type, setType] = useState<MovementType>('in')
  const [qty, setQty] = useState('')
  const [note, setNote] = useState('')
  const [submitted, setSubmitted] = useState(false)
  const adjust = useAdjustStock(product.id)

  const failure = adjust.error instanceof ApiError ? adjust.error : null
  const insufficient = failure?.code === 'INSUFFICIENT_STOCK'
  // After a 409 the server's number is newer than the one in the list.
  const stock = failure?.available ?? product.stock
  const localError = submitted ? qtyError(qty) : null

  function submit(event: FormEvent) {
    event.preventDefault()
    setSubmitted(true)
    // Overdraw is deliberately not checked here: only the server knows the
    // current stock, and its 409 is shown below.
    if (adjust.isPending || qtyError(qty)) return
    adjust.mutate({ type, qty: Number(qty), note: note.trim() }, { onSuccess: onClose })
  }

  return (
    <Modal title="Adjust stock" onClose={onClose} busy={adjust.isPending}>
      <form onSubmit={submit} noValidate>
        <p className="muted">
          {product.name} ({product.sku}) · <strong>{formatNumber(stock)}</strong> in stock
        </p>

        <fieldset className="segmented">
          <legend>Direction</legend>
          {(['in', 'out'] as const).map((value) => (
            <label key={value}>
              <input
                type="radio"
                name="type"
                checked={type === value}
                onChange={() => {
                  setType(value)
                  adjust.reset()
                }}
              />
              {value === 'in' ? 'Stock in' : 'Stock out'}
            </label>
          ))}
        </fieldset>

        <Field
          label="Quantity"
          inputMode="numeric"
          autoComplete="off"
          autoFocus
          value={qty}
          onChange={(event) => {
            setQty(event.target.value)
            adjust.reset()
          }}
          error={localError ?? (insufficient ? `Only ${formatNumber(stock)} available` : null)}
        />
        <Field label="Note (optional)" maxLength={200} value={note} onChange={(event) => setNote(event.target.value)} />

        {adjust.error && (
          <ErrorNotice
            message={
              insufficient
                ? `Not enough stock: you asked for ${formatNumber(Number(qty))}, but only ${formatNumber(stock)} available. Nothing was changed.`
                : adjust.error.message
            }
          />
        )}
        <footer className="modal-actions">
          <button type="button" onClick={onClose} disabled={adjust.isPending}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={adjust.isPending}>
            {adjust.isPending ? 'Saving…' : 'Save adjustment'}
          </button>
        </footer>
      </form>
    </Modal>
  )
}
