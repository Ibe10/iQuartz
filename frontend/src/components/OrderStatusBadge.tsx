import type { OrderStatus } from '../api/types.ts'

export function OrderStatusBadge({ status }: { status: OrderStatus }) {
  return status === 'CREATED' ? (
    <span className="badge badge-ok">Created</span>
  ) : (
    <span className="badge badge-off">Cancelled</span>
  )
}
