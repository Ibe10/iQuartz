import { useSummary, useTodaySales } from '../hooks/queries.ts'
import { formatNumber, formatRupiah } from '../lib/format.ts'

export function SummaryCards() {
  const summary = useSummary()
  const sales = useTodaySales()
  const stock = summary.data
  const today = sales.data
  const cards = [
    { label: 'Total products', query: summary, value: stock && formatNumber(stock.total_products) },
    { label: 'Active products', query: summary, value: stock && formatNumber(stock.active_products) },
    { label: 'Total stock value', query: summary, value: stock && formatRupiah(stock.total_stock_value) },
    { label: 'Low stock (≤ 10)', query: summary, value: stock && formatNumber(stock.low_stock_count) },
    {
      label: today ? `Sales today (${today.order_count} ${today.order_count === 1 ? 'order' : 'orders'})` : 'Sales today',
      query: sales,
      value: today && formatRupiah(today.total_sales),
    },
  ]
  const failed = [summary, sales].filter((query) => query.isError)

  return (
    <section aria-label="Summary" aria-busy={summary.isPending || sales.isPending}>
      <dl className="cards">
        {cards.map(({ label, query, value }, index) => (
          <div key={index}>
            <dt>{label}</dt>
            <dd>{value ?? (query.isPending ? <span className="skeleton" /> : '–')}</dd>
          </div>
        ))}
      </dl>
      {failed.length > 0 && (
        <p className="muted">
          Some figures could not be loaded or may be out of date.{' '}
          <button type="button" className="link" onClick={() => failed.forEach((query) => void query.refetch())}>
            Reload summary
          </button>
        </p>
      )}
    </section>
  )
}
