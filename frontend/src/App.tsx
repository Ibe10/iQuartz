import { Navigate, NavLink, Route, Routes } from 'react-router-dom'
import { ProductsPage } from './pages/ProductsPage.tsx'

export default function App() {
  return (
    <>
      <header className="topbar">
        <strong>StockFlow</strong>
        <nav>
          <NavLink to="/products">Products</NavLink>
        </nav>
      </header>
      <main>
        <Routes>
          <Route path="/products" element={<ProductsPage />} />
          <Route path="*" element={<Navigate to="/products" replace />} />
        </Routes>
      </main>
    </>
  )
}
