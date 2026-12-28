import { useState, type FormEvent } from 'react'
import { ApiError } from '../api/client.ts'
import type { Product } from '../api/types.ts'
import { useSaveProduct } from '../hooks/queries.ts'
import { validateProduct, type FormErrors, type ProductForm } from '../lib/validation.ts'
import { ErrorNotice } from './ErrorNotice.tsx'
import { Field } from './Field.tsx'
import { Modal } from './Modal.tsx'

/** Creates a product, or edits the given one. */
export function ProductFormModal({ product, onClose }: { product: Product | null; onClose: () => void }) {
  const [form, setForm] = useState<ProductForm>({
    sku: product?.sku ?? '',
    name: product?.name ?? '',
    price: product ? String(product.price) : '',
    is_active: product?.is_active ?? true,
  })
  const [localErrors, setLocalErrors] = useState<FormErrors>({})
  const save = useSaveProduct(product?.id ?? null)

  const serverErrors =
    save.error instanceof ApiError
      ? Object.fromEntries(save.error.fields.map(({ field, message }) => [field, message]))
      : {}
  const errors: FormErrors = { ...serverErrors, ...localErrors }

  function change(patch: Partial<ProductForm>) {
    setForm({ ...form, ...patch })
    setLocalErrors({})
    save.reset()
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    if (save.isPending) return
    const result = validateProduct(form)
    if (!result.ok) {
      setLocalErrors(result.errors)
      return
    }
    save.mutate(result.value, { onSuccess: onClose })
  }

  return (
    <Modal title={product ? 'Edit product' : 'New product'} onClose={onClose} busy={save.isPending}>
      <form onSubmit={submit} noValidate>
        <Field label="SKU" autoFocus maxLength={64} value={form.sku} error={errors.sku} onChange={(e) => change({ sku: e.target.value })} />
        <Field label="Name" maxLength={200} value={form.name} error={errors.name} onChange={(e) => change({ name: e.target.value })} />
        <Field label="Price (Rp)" inputMode="numeric" value={form.price} error={errors.price} onChange={(e) => change({ price: e.target.value })} />
        <label className="checkbox">
          <input type="checkbox" checked={form.is_active} onChange={(e) => change({ is_active: e.target.checked })} />
          Active (can be ordered)
        </label>
        {save.error && <ErrorNotice message={save.error.message} />}
        <footer className="modal-actions">
          <button type="button" onClick={onClose} disabled={save.isPending}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={save.isPending}>
            {save.isPending ? 'Saving…' : 'Save product'}
          </button>
        </footer>
      </form>
    </Modal>
  )
}
