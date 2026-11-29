import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { api, type Profile as ProfileData } from '../api'
import { Stat } from './Dashboard'
import ProductCard from './ProductCard'
import Badges from './Badges'

// Trang hồ sơ công khai /u/:id
export default function Profile() {
  const { id } = useParams()
  const [p, setP] = useState<ProfileData | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api<ProfileData>(`/users/${id}`).then(setP).catch((e) => setError(e.message))
  }, [id])

  if (error) return <p className="error">{error}</p>
  if (!p) return <p className="muted">Đang tải...</p>

  return (
    <>
      <div className="profile-head">
        {p.avatar_url ? (
          <img className="avatar" src={p.avatar_url} alt="" onError={(e) => (e.currentTarget.style.display = 'none')} />
        ) : (
          <div className="avatar avatar-placeholder">{p.name[0]}</div>
        )}
        <div>
          <h1>{p.name}</h1>
          <p><span className="points">{p.points} điểm uy tín</span> <Badges list={p.badges} /></p>
          <p className="muted small">Tham gia {new Date(p.created_at).toLocaleDateString('vi-VN')}</p>
          {p.bio && <p className="pre">{p.bio}</p>}
        </div>
      </div>
      <div className="stats">
        <Stat label="Sản phẩm" value={p.products.length} />
        <Stat label="Góp ý đã viết" value={p.feedback_count} />
        <Stat label="Góp ý được sửa" value={p.fixed_feedback_count} />
      </div>
      <h2>Sản phẩm</h2>
      {p.products.length === 0 ? (
        <p className="muted">Chưa đăng sản phẩm nào.</p>
      ) : (
        <div className="grid">
          {p.products.map((x) => <ProductCard key={x.id} p={x} />)}
        </div>
      )}
    </>
  )
}
