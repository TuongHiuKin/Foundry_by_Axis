import { Link, NavLink, Navigate, Route, Routes } from 'react-router-dom'
import type { ReactNode } from 'react'
import { useAuth } from './auth'
import Home from './pages/Home'
import ProductDetail from './pages/ProductDetail'
import { Login, Register } from './pages/AuthPages'
import ProductForm from './pages/ProductForm'
import Dashboard from './pages/Dashboard'
import Admin from './pages/Admin'
import Notifications, { NotificationBell } from './pages/Notifications'
import Profile from './pages/Profile'
import Top from './pages/Top'

const navClass = ({ isActive }: { isActive: boolean }) => (isActive ? 'nav-link active' : 'nav-link')

export default function App() {
  const { user, logout } = useAuth()

  return (
    <>
      <header className="nav">
        <div className="nav-in">
          <Link to="/" className="brand" aria-label="Foundry, về trang Khám phá">
            <span className="brand-mark" aria-hidden="true" />
            Foundry
          </Link>
          <nav className="nav-links" aria-label="Điều hướng chính">
            <NavLink to="/" end className={navClass}>Khám phá</NavLink>
            <NavLink to="/top" className={navClass}>Xếp hạng</NavLink>
            {user && <NavLink to="/dashboard" className={navClass}>Dashboard</NavLink>}
            {user?.role === 'admin' && <NavLink to="/admin" className={navClass}>Admin</NavLink>}
          </nav>
          <div className="nav-right">
            {user ? (
              <>
                <Link to="/products/new" className="btn hide-sm">+ Đăng sản phẩm</Link>
                <NotificationBell />
                <Link to={`/u/${user.id}`} className="user-pill">
                  <span className="initial" aria-hidden="true">{user.name[0]}</span>
                  <span className="hide-sm">Chào, {user.name}</span>
                </Link>
                <button className="btn-ghost" onClick={logout}>Đăng xuất</button>
              </>
            ) : (
              <>
                <Link to="/login" className="nav-link">Đăng nhập</Link>
                <Link to="/register" className="btn">Đăng ký</Link>
              </>
            )}
          </div>
        </div>
      </header>

      <main className="container">
        <Routes>
          <Route path="/" element={<Home />} />
          <Route path="/products/:id" element={<ProductDetail />} />
          <Route path="/login" element={<Login />} />
          <Route path="/register" element={<Register />} />
          <Route path="/products/new" element={<NeedLogin><ProductForm /></NeedLogin>} />
          <Route path="/products/:id/edit" element={<NeedLogin><ProductForm /></NeedLogin>} />
          <Route path="/dashboard" element={<NeedLogin><Dashboard /></NeedLogin>} />
          <Route path="/top" element={<Top />} />
          <Route path="/u/:id" element={<Profile />} />
          <Route path="/notifications" element={<NeedLogin><Notifications /></NeedLogin>} />
          <Route path="/admin" element={<NeedLogin admin><Admin /></NeedLogin>} />
          <Route path="*" element={<p>Không tìm thấy trang.</p>} />
        </Routes>
      </main>

      <footer className="footer">Foundry · Dự án EXE2</footer>
    </>
  )
}

// Chặn trang cần đăng nhập (hoặc cần quyền admin).
function NeedLogin({ children, admin }: { children: ReactNode; admin?: boolean }) {
  const { user, loading } = useAuth()
  if (loading) return <p>Đang tải...</p>
  if (!user) return <Navigate to="/login" />
  if (admin && user.role !== 'admin') return <p>Chỉ admin mới được vào trang này.</p>
  return children
}
