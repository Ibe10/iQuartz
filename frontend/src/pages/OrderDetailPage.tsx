import { useState } from 'react'
import { Link, useLocation, useParams } from 'react-router-dom'
import type { Order } from '../api/types.ts'
import { ConfirmModal } from '../components/ConfirmModal.tsx'
import { ErrorNotice } from '../components/ErrorNotice.tsx'
import { OrderStatusBadge } from '../components/OrderStatusBadge.tsx'
import { useCancelOrder, useOrder } from '../hooks/queries.ts'
import { formatDateTime, formatNumber, formatRupiah } from '../lib/format.ts'

export function OrderDetailPage() {
  const id = Number(useParams().id)
  const { data: order, error, isPending, refetch } = useOrder(id)
  const [confirming, setConfirming] = useState(false)
  const location = useLocation()
  const state: unknown = location.state
  const justCreated = typeof state === 'object' && state !== null && 'justCreated' in state

  return (
    <>
      <p>
        <Link to="/orders">← All orders</Link>
      </p>
      {isPending && <p className="muted">Loading order…</p>}
      {error && <ErrorNotice message={error.message} onRetry={() => void refetch()} />}
      {order && (
        <>
          <div className="page-header">
            <h1>
              Order #{order.id} <OrderStatusBadge status={order.status} />
            </h1>
            {order.status === 'CREATED' && (
              <button type="button" className="danger" onClick={() => setConfirming(true)}>
                Cancel order
              </button>
            )}
          </div>
          {order.status === 'CANCELLED' ? (
            <p className="notice notice-info" role="status">
              <span>
                Cancelled{order.cancelled_at && ` on ${formatDateTime(order.cancelled_at)}`}. All items are back in
                stock. <Link to="/products">View products</Link>
              </span>
            </p>
          ) : (
            justCreated && (
              <p className="notice notice-ok" role="status">
                Order created. The stock has been updated.
              </p>
            )
          )}
          <p className="muted">
            {order.customer} · {formatDateTime(order.created_at)}
          </p>
          <OrderItems order={order} />
        </>
      )}
      {order && confirming && <CancelOrderModal order={order} onClose={() => setConfirming(false)} />}
    </>
  )
}

function OrderItems({ order }: { order: Order }) {
  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>
            <th>SKU</th>
            <th>Name</th>
            <th className="number">Unit price</th>
            <th className="number">Quantity</th>
            <th className="number">Subtotal</th>
          </tr>
        </thead>
        <tbody>
          {order.items.map((item) => (
            <tr key={item.sku}>
              <td className="sku">{item.sku}</td>
              <td>{item.name}</td>
              <td className="number">{formatRupiah(item.unit_price)}</td>
              <td className="number">{formatNumber(item.qty)}</td>
              <td className="number">{formatRupiah(item.unit_price * item.qty)}</td>
            </tr>
          ))}
        </tbody>
        <tfoot>
          <tr>
            <th colSpan={4} className="number">
              Total
            </th>
            <td className="number total">{formatRupiah(order.total)}</td>
          </tr>
        </tfoot>
      </table>
    </div>
  )
}

function CancelOrderModal({ order, onClose }: { order: Order; onClose: () => void }) {
  const cancel = useCancelOrder(order.id)
  return (
    <ConfirmModal
      title={`Cancel order #${order.id}`}
      message="All items go back into stock. A cancelled order cannot be reopened."
      confirmLabel="Cancel order"
      pending={cancel.isPending}
      error={cancel.error}
      onConfirm={() => cancel.mutate(undefined, { onSuccess: onClose })}
      onClose={onClose}
    />
  )
}
