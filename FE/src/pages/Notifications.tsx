import { useEffect, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { api, post, type Notification, type NotificationList } from '../api'

// Hỏi lại server mỗi 60 giây (không dùng WebSocket cho đơn giản).
const POLL_MS = 60_000

// Chuông trên thanh điều hướng: hiện số thông báo chưa đọc.
export function NotificationBell() {
  const [unread, setUnread] = useState(0)
  const location = useLocation()

  useEffect(() => {
    const load = () => api<NotificationList>('/notifications').then((d) => setUnread(d.unread)).catch(() => {})
    load()
    const timer = setInterval(load, POLL_MS)
    return () => clearInterval(timer)
  }, [location.pathname]) // chuyển trang cũng tải lại

  return (
    <Link to="/notifications" className="bell" aria-label={`Thông báo (${unread} chưa đọc)`}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M6 8a6 6 0 1 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
        <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
      </svg>
      {unread > 0 && <span className="bell-count">{unread}</span>}
    </Link>
  )
}

export default function Notifications() {
  const [data, setData] = useState<NotificationList | null>(null)
  const [error, setError] = useState('')
  const navigate = useNavigate()

  function load() {
    api<NotificationList>('/notifications').then(setData).catch((e) => setError(e.message))
  }
  useEffect(load, [])

  async function open(n: Notification) {
    if (!n.is_read) await post(`/notifications/${n.id}/read`, {}).catch(() => {})
    if (n.link) navigate(n.link)
    else load()
  }

  async function readAll() {
    await post('/notifications/read-all', {})
    load()
  }

  if (error) return <p className="error">{error}</p>
  if (!data) return <p className="muted">Đang tải...</p>

  return (
    <>
      <div className="row between">
        <h1>Thông báo</h1>
        {data.unread > 0 && <button className="btn-ghost" onClick={readAll}>Đánh dấu đã đọc tất cả</button>}
      </div>
      {data.items.length === 0 && <p className="muted">Bạn chưa có thông báo nào.</p>}
      {data.items.map((n) => (
        <button key={n.id} className={n.is_read ? 'box notification' : 'box notification unread'} onClick={() => open(n)}>
          <span>{n.message}</span>
          <span className="muted small">{new Date(n.created_at).toLocaleString('vi-VN')}</span>
        </button>
      ))}
    </>
  )
}
