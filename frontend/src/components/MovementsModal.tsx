import type { Product } from '../api/types.ts'
import { useMovements } from '../hooks/queries.ts'
import { formatDateTime, formatNumber } from '../lib/format.ts'
import { ErrorNotice } from './ErrorNotice.tsx'
import { Modal } from './Modal.tsx'

export function MovementsModal({ product, onClose }: { product: Product; onClose: () => void }) {
  const { data, error, isPending, refetch } = useMovements(product.id)
  return (
    <Modal title="Stock history" onClose={onClose}>
      <p className="muted">
        {product.name} ({product.sku})
      </p>
      {isPending && <p className="muted">Loading history…</p>}
      {error && <ErrorNotice message={error.message} onRetry={() => void refetch()} />}
      {data?.data.length === 0 && <p className="muted">No stock movements yet.</p>}
      {data && data.data.length > 0 && (
        <ul className="history">
          {data.data.map((movement) => (
            <li key={movement.id}>
              <span className={`change change-${movement.type}`}>
                {movement.type === 'in' ? '+' : '−'}
                {formatNumber(movement.qty)}
              </span>
              <span>{movement.note ?? 'No note'}</span>
              <time dateTime={movement.created_at}>{formatDateTime(movement.created_at)}</time>
            </li>
          ))}
        </ul>
      )}
    </Modal>
  )
}
