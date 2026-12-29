// The API contract, mirrored from backend/internal/domain. Dates are ISO strings
// and money is whole rupiah.

export interface Product {
  id: number
  sku: string
  name: string
  price: number
  stock: number
  is_active: boolean
  created_at: string
  last_movement_at: string | null
}

export interface ProductInput {
  sku: string
  name: string
  price: number
  is_active: boolean
}

export type ProductStatus = 'active' | 'inactive' | 'low_stock'

export interface ProductQuery {
  search: string
  status: ProductStatus | null
  page: number
  limit: number
}

export interface Page<T> {
  data: T[]
  page: number
  limit: number
  total: number
}

export type MovementType = 'in' | 'out'

export interface StockInput {
  type: MovementType
  qty: number
  note: string
}

export interface Movement {
  id: number
  product_id: number
  type: MovementType
  qty: number
  note: string | null
  order_id: number | null
  created_at: string
}

/** Totals over all products, active or not. */
export interface Summary {
  total_products: number
  active_products: number
  total_stock_value: number
  low_stock_count: number
}

/** One day of sales in Jakarta time, without cancelled orders. */
export interface DailySales {
  date: string
  order_count: number
  items_sold: number
  total_sales: number
}

export type OrderStatus = 'CREATED' | 'CANCELLED'

export interface OrderSummary {
  id: number
  customer: string
  status: OrderStatus
  total: number
  created_at: string
  cancelled_at: string | null
}

export interface OrderItem {
  sku: string
  name: string
  qty: number
  unit_price: number
}

export interface Order extends OrderSummary {
  items: OrderItem[]
}

/** Carries no prices: the server takes them from the products table. */
export interface OrderInput {
  customer: string
  items: { sku: string; qty: number }[]
}

export interface FieldError {
  field: string
  message: string
}

/** The "error" object of every failed response. */
export interface ApiErrorBody {
  code: string
  message: string
  fields?: FieldError[]
  sku?: string
  available?: number
}
