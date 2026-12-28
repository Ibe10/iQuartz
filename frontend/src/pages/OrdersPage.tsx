import { useState } from 'react'
import { Link } from 'react-router-dom'
import { ErrorNotice } from '../components/ErrorNotice.tsx'
import { OrderStatusBadge } from '../components/OrderStatusBadge.tsx'
import { Pagination } from '../components/Pagination.tsx'
import { SkeletonRows } from '../components/SkeletonRows.tsx'
import { useOrders } from '../hooks/queries.ts'
import { formatDateTime, formatRupiah } from '../lib/format.ts'

const LIMIT = 10

export function OrdersPage() {
  const [page, setPage] = useState(1)
  const { data, error, isPending, isPlaceholderData, refetch } = useOrders(page, LIMIT)
  return (
    <>
      <div className="page-header">
        <h1>Orders</h1>
        <Link className="button primary" to="/orders/new">
          New order
        </Link>
      </div>
      {error && <ErrorNotice message={error.message} onRetry={() => void refetch()} />}
      {(isPending || data) && (
        <div className="table-wrap" aria-busy={isPending || isPlaceholderData}>
          <table>
            <thead>
              <tr>
                <th>Order</th>
                <th>Customer</th>
                <th>Status</th>
                <th className="number">Total</th>
                <th>Created</th>
              </tr>
            </thead>
            <tbody>
              {isPending && <SkeletonRows columns={5} />}
              {data?.data.map((order) => (
                <tr key={order.id}>
                  <td>
                    <Link to={`/orders/${order.id}`}>#{order.id}</Link>
                  </td>
                  <td>{order.customer}</td>
                  <td>
                    <OrderStatusBadge status={order.status} />
                  </td>
                  <td className="number">{formatRupiah(order.total)}</td>
                  <td>{formatDateTime(order.created_at)}</td>
                </tr>
              ))}
              {data?.data.length === 0 && (
                <tr>
                  <td colSpan={5} className="empty">
                    No orders yet.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      )}
      {data && data.total > 0 && <Pagination page={page} limit={LIMIT} total={data.total} onChange={setPage} />}
    </>
  )
}
