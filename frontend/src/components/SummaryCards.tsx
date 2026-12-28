import { useSummary } from '../hooks/queries.ts'
import { formatNumber, formatRupiah } from '../lib/format.ts'

export function SummaryCards() {
  const { data, error, isPending, refetch } = useSummary()
  const cards = [
    { label: 'Total products', value: data && formatNumber(data.total_products) },
    { label: 'Active products', value: data && formatNumber(data.active_products) },
    { label: 'Total stock value', value: data && formatRupiah(data.total_stock_value) },
    { label: 'Low stock (≤ 10)', value: data && formatNumber(data.low_stock_count) },
  ]
  return (
    <section aria-label="Summary" aria-busy={isPending}>
      <dl className="cards">
        {cards.map(({ label, value }) => (
          <div key={label}>
            <dt>{label}</dt>
            <dd>{value ?? (isPending ? <span className="skeleton" /> : '–')}</dd>
          </div>
        ))}
      </dl>
      {error && (
        <p className="muted">
          The summary could not be {data ? 'refreshed' : 'loaded'}.{' '}
          <button type="button" className="link" onClick={() => void refetch()}>
            Reload summary
          </button>
        </p>
      )}
    </section>
  )
}
