import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { STATUS_LABELS, api, type FeedbackStatus, type Product } from '../api'
import ProfileForm from './ProfileForm'

type DashboardData = {
  products: Product[]
  total_products: number
  total_views: number
  total_feedbacks: number
  status_counts: Record<FeedbackStatus, number>
  given_feedbacks: number // số sản phẩm của người khác tôi đã góp ý
  needed_feedbacks: number
  unlocked: boolean // sản phẩm của tôi đã được lên trang chủ
  suggestions: Product[] // sản phẩm ít góp ý nhất để tôi góp ý
}

export default function Dashboard() {
  const [data, setData] = useState<DashboardData | null>(null)

  useEffect(() => {
    api<DashboardData>('/me/dashboard').then(setData)
  }, [])

  if (!data) return <p className="muted">Đang tải...</p>

  return (
    <>
      <div className="row between">
        <h1>Dashboard tác giả</h1>
        <Link to="/products/new" className="btn">+ Đăng sản phẩm</Link>
      </div>
      {!data.unlocked && (
        <div className="box unlock">
          <b>
            Bạn đã góp ý {data.given_feedbacks}/{data.needed_feedbacks} sản phẩm để sản phẩm của bạn lên trang chủ
          </b>
          <p className="muted small">Trong lúc chờ, sản phẩm vẫn mở được bằng link và tìm thấy khi tìm theo tên.</p>
          {data.suggestions.length > 0 && (
            <ul className="small">
              {data.suggestions.map((p) => (
                <li key={p.id}>
                  <Link to={`/products/${p.id}`}>{p.title}</Link> <span className="muted">· {p.feedback_count} góp ý</span>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
      <div className="stats">
        <Stat label="Sản phẩm" value={data.total_products} />
        <Stat label="Lượt xem" value={data.total_views} />
        <Stat label="Góp ý" value={data.total_feedbacks} />
      </div>
      <h2>Góp ý theo trạng thái</h2>
      <div className="stats">
        {(Object.keys(STATUS_LABELS) as FeedbackStatus[]).map((s) => (
          <Stat key={s} label={STATUS_LABELS[s]} value={data.status_counts[s] ?? 0} />
        ))}
      </div>
      <table>
        <thead>
          <tr><th>Sản phẩm</th><th>Lượt xem</th><th>Góp ý</th><th>Điểm</th><th>Trạng thái</th></tr>
        </thead>
        <tbody>
          {data.products.map((p) => (
            <tr key={p.id}>
              <td><Link to={`/products/${p.id}`}>{p.title}</Link></td>
              <td>{p.views}</td>
              <td>{p.feedback_count}</td>
              <td>★ {p.avg_rating.toFixed(1)}</td>
              <td>{p.hidden ? 'Bị ẩn' : 'Đang hiện'}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {data.products.length === 0 && <p className="muted">Bạn chưa đăng sản phẩm nào.</p>}
      <ProfileForm />
    </>
  )
}

export function Stat({ label, value }: { label: string; value: number }) {
  return (
    <div className="stat">
      <div className="stat-value">{value}</div>
      <div className="muted small">{label}</div>
    </div>
  )
}
