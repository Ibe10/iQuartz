import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ApiError } from '../api/client.ts'
import { ErrorNotice } from '../components/ErrorNotice.tsx'
import { Field } from '../components/Field.tsx'
import { OrderLineRow } from '../components/OrderLineRow.tsx'
import { useCreateOrder } from '../hooks/queries.ts'
import { newIdempotencyKey } from '../lib/idempotency.ts'
import { explainOrderError, qtyField, skuField, validateOrder, type OrderLine } from '../lib/order.ts'
import type { FormErrors } from '../lib/validation.ts'

const MAX_LINES = 100

interface KeyedLine extends OrderLine {
  key: number
}

export function NewOrderPage() {
  const navigate = useNavigate()
  const create = useCreateOrder()
  const [customer, setCustomer] = useState('')
  const [lines, setLines] = useState<KeyedLine[]>([{ key: 0, sku: '', qty: '1' }])
  // Submitting the unchanged form again is a retry and keeps the key; an edited
  // form is a different order and gets a new one.
  const [key, setKey] = useState(newIdempotencyKey)
  const [localErrors, setLocalErrors] = useState<FormErrors>({})

  const failure = create.error instanceof ApiError ? explainOrderError(create.error, lines) : null
  const errors: FormErrors = { ...failure?.fields, ...localErrors }

  // Messages describe what was submitted, so any edit clears them.
  function handleEdit() {
    setKey(newIdempotencyKey())
    setLocalErrors({})
    create.reset()
  }
  function updateLines(next: KeyedLine[]) {
    setLines(next)
    handleEdit()
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    if (create.isPending) return
    const result = validateOrder(customer, lines)
    if (!result.ok) {
      create.reset()
      setLocalErrors(result.errors)
      return
    }
    create.mutate(
      { input: result.value, key },
      { onSuccess: (order) => navigate(`/orders/${order.id}`, { state: { justCreated: true } }) },
    )
  }

  return (
    <>
      <div className="page-header">
        <h1>New order</h1>
      </div>
      <form className="panel" onSubmit={submit} noValidate>
        {failure && <ErrorNotice message={failure.message} />}
        <fieldset className="plain" disabled={create.isPending}>
          <Field
            label="Customer"
            maxLength={200}
            autoFocus
            value={customer}
            error={errors.customer}
            onChange={(event) => {
              setCustomer(event.target.value)
              handleEdit()
            }}
          />
          <h2>Items</h2>
          <ul className="order-lines">
            {lines.map((line, index) => (
              <OrderLineRow
                key={line.key}
                line={line}
                skuError={errors[skuField(index)]}
                qtyError={errors[qtyField(index)]}
                onChange={(patch) => updateLines(lines.map((l) => (l.key === line.key ? { ...l, ...patch } : l)))}
                onRemove={lines.length > 1 ? () => updateLines(lines.filter((l) => l.key !== line.key)) : undefined}
              />
            ))}
          </ul>
          <button
            type="button"
            disabled={lines.length >= MAX_LINES}
            onClick={() =>
              updateLines([...lines, { key: Math.max(...lines.map((l) => l.key)) + 1, sku: '', qty: '1' }])
            }
          >
            Add item
          </button>
        </fieldset>
        <footer className="modal-actions">
          <Link className="button" to="/orders">
            Cancel
          </Link>
          <button type="submit" className="primary" disabled={create.isPending}>
            {create.isPending ? 'Creating…' : 'Create order'}
          </button>
        </footer>
        <p className="muted">Prices and the total are calculated by the server when the order is created.</p>
      </form>
    </>
  )
}
