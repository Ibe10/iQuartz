import { Navigate, NavLink, Route, Routes } from 'react-router-dom'
import { NewOrderPage } from './pages/NewOrderPage.tsx'
import { OrderDetailPage } from './pages/OrderDetailPage.tsx'
import { OrdersPage } from './pages/OrdersPage.tsx'
import { ProductsPage } from './pages/ProductsPage.tsx'

export default function App() {
  return (
    <>
      <header className="topbar">
        <strong>StockFlow</strong>
        <nav>
          <NavLink to="/products">Products</NavLink>
          <NavLink to="/orders">Orders</NavLink>
        </nav>
      </header>
      <main>
        <Routes>
          <Route path="/products" element={<ProductsPage />} />
          <Route path="/orders" element={<OrdersPage />} />
          <Route path="/orders/new" element={<NewOrderPage />} />
          <Route path="/orders/:id" element={<OrderDetailPage />} />
          <Route path="*" element={<Navigate to="/products" replace />} />
        </Routes>
      </main>
    </>
  )
}
