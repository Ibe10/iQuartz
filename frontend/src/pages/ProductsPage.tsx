import { useState } from 'react'
import type { Product, ProductStatus } from '../api/types.ts'
import { AdjustStockModal } from '../components/AdjustStockModal.tsx'
import { ConfirmModal } from '../components/ConfirmModal.tsx'
import { ErrorNotice } from '../components/ErrorNotice.tsx'
import { MovementsModal } from '../components/MovementsModal.tsx'
import { Pagination } from '../components/Pagination.tsx'
import { ProductFormModal } from '../components/ProductFormModal.tsx'
import { SkeletonRows } from '../components/SkeletonRows.tsx'
import { SummaryCards } from '../components/SummaryCards.tsx'
import { useDeleteProduct, useProducts } from '../hooks/queries.ts'
import { useDebounce } from '../hooks/useDebounce.ts'
import { formatDateTime, formatNumber, formatRupiah, timeAgo } from '../lib/format.ts'

const LIMIT = 10
const LOW_STOCK = 10

const filters: { label: string; status: ProductStatus | null }[] = [
  { label: 'All', status: null },
  { label: 'Active', status: 'active' },
  { label: 'Inactive', status: 'inactive' },
  { label: 'Low stock (≤ 10)', status: 'low_stock' },
]

type OpenModal =
  | { kind: 'create' }
  | { kind: 'edit' | 'adjust' | 'history' | 'delete'; product: Product }

export function ProductsPage() {
  const [searchText, setSearchText] = useState('')
  const [status, setStatus] = useState<ProductStatus | null>(null)
  const [page, setPage] = useState(1)
  const [modal, setModal] = useState<OpenModal | null>(null)
  const search = useDebounce(searchText.trim())

  const { data, error, isPending, isPlaceholderData, refetch } = useProducts({ search, status, page, limit: LIMIT })

  // Deleting or filtering can leave us past the last page.
  const lastPage = data ? Math.max(1, Math.ceil(data.total / LIMIT)) : null
  if (lastPage !== null && !isPlaceholderData && page > lastPage) setPage(lastPage)

  const filtered = search !== '' || status !== null
  const close = () => setModal(null)

  return (
    <>
      <div className="page-header">
        <h1>Products</h1>
        <button type="button" className="primary" onClick={() => setModal({ kind: 'create' })}>
          New product
        </button>
      </div>

      <SummaryCards />

      <div className="toolbar">
        <input
          type="search"
          aria-label="Search products"
          placeholder="Search SKU or name"
          value={searchText}
          onChange={(event) => {
            setSearchText(event.target.value)
            setPage(1)
          }}
        />
        <div className="filters" role="group" aria-label="Filter products">
          {filters.map((filter) => (
            <button
              key={filter.label}
              type="button"
              aria-pressed={status === filter.status}
              onClick={() => {
                setStatus(filter.status)
                setPage(1)
              }}
            >
              {filter.label}
            </button>
          ))}
        </div>
      </div>

      {error && <ErrorNotice message={error.message} onRetry={() => void refetch()} />}

      {(isPending || data) && (
        <div className="table-wrap" aria-busy={isPending || isPlaceholderData}>
          <table>
            <thead>
              <tr>
                <th>SKU</th>
                <th>Name</th>
                <th className="number">Price</th>
                <th className="number">Stock</th>
                <th>Status</th>
                <th>Last movement</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {isPending && <SkeletonRows columns={7} />}
              {data?.data.map((product) => (
                <tr key={product.id}>
                  <td className="sku">{product.sku}</td>
                  <td>{product.name}</td>
                  <td className="number">{formatRupiah(product.price)}</td>
                  <td className="number">
                    <span className={product.stock <= LOW_STOCK ? 'low-stock' : undefined}>
                      {formatNumber(product.stock)}
                    </span>
                  </td>
                  <td>
                    <span className={`badge ${product.is_active ? 'badge-ok' : 'badge-off'}`}>
                      {product.is_active ? 'Active' : 'Inactive'}
                    </span>
                  </td>
                  <td title={product.last_movement_at ? formatDateTime(product.last_movement_at) : undefined}>
                    {timeAgo(product.last_movement_at)}
                  </td>
                  <td className="actions">
                    {(['adjust', 'history', 'edit', 'delete'] as const).map((kind) => (
                      <button
                        key={kind}
                        type="button"
                        className="link"
                        aria-label={`${actionLabels[kind]} ${product.name}`}
                        onClick={() => setModal({ kind, product })}
                      >
                        {actionLabels[kind]}
                      </button>
                    ))}
                  </td>
                </tr>
              ))}
              {data?.data.length === 0 && (
                <tr>
                  <td colSpan={7} className="empty">
                    <p>{filtered ? 'No products match your search or filter.' : 'No products yet.'}</p>
                    {filtered && (
                      <button
                        type="button"
                        onClick={() => {
                          setSearchText('')
                          setStatus(null)
                        }}
                      >
                        Clear search and filter
                      </button>
                    )}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      )}
      {data && data.total > 0 && <Pagination page={page} limit={LIMIT} total={data.total} onChange={setPage} />}

      {modal?.kind === 'create' && <ProductFormModal product={null} onClose={close} />}
      {modal?.kind === 'edit' && <ProductFormModal product={modal.product} onClose={close} />}
      {modal?.kind === 'adjust' && <AdjustStockModal product={modal.product} onClose={close} />}
      {modal?.kind === 'history' && <MovementsModal product={modal.product} onClose={close} />}
      {modal?.kind === 'delete' && <DeleteProductModal product={modal.product} onClose={close} />}
    </>
  )
}

const actionLabels = { adjust: 'Adjust', history: 'History', edit: 'Edit', delete: 'Delete' } as const

function DeleteProductModal({ product, onClose }: { product: Product; onClose: () => void }) {
  const remove = useDeleteProduct()
  return (
    <ConfirmModal
      title="Delete product"
      message={`Delete ${product.name} (${product.sku})? This cannot be undone.`}
      confirmLabel="Delete product"
      pending={remove.isPending}
      error={remove.error}
      onConfirm={() => remove.mutate(product.id, { onSuccess: onClose })}
      onClose={onClose}
    />
  )
}
