import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { STATUS_LABELS, api, handledCount, post, type Feedback, type Product } from '../api'
import { useAuth } from '../auth'
import VoteButton from './VoteButton'
import FeedbackItem from './FeedbackItem'
import Changelog from './Changelog'
import Missions from './Missions'
import AISummary from './AISummary'
import EmbedBadge from './EmbedBadge'

const SECTIONS = ['chung', 'giao diện', 'tính năng', 'hiệu năng', 'lỗi']

export default function ProductDetail() {
  const { id } = useParams()
  const { user } = useAuth()
  const navigate = useNavigate()
  const [product, setProduct] = useState<Product | null>(null)
  const [feedbacks, setFeedbacks] = useState<Feedback[]>([])
  const [error, setError] = useState('')

  // Form góp ý
  const [section, setSection] = useState('chung')
  const [rating, setRating] = useState(5)
  const [content, setContent] = useState('')
  const [msg, setMsg] = useState('')
  const [statusFilter, setStatusFilter] = useState('')

  function loadFeedbacks() {
    api<Feedback[]>(`/products/${id}/feedbacks`).then(setFeedbacks)
  }

  useEffect(() => {
    api<Product>(`/products/${id}`).then(setProduct).catch((e) => setError(e.message))
    api<Feedback[]>(`/products/${id}/feedbacks`).then(setFeedbacks)
  }, [id])

  async function sendFeedback(e: FormEvent) {
    e.preventDefault()
    try {
      await post(`/products/${id}/feedbacks`, { section, rating, content })
      setContent('')
      setMsg('Cảm ơn bạn đã góp ý!')
      loadFeedbacks()
    } catch (err) {
      setMsg((err as Error).message)
    }
  }

  async function report(body: { product_id?: number; feedback_id?: number }) {
    const reason = prompt('Lý do báo cáo?')
    if (!reason) return
    try {
      await post('/reports', { ...body, reason })
      alert('Đã gửi báo cáo cho admin.')
    } catch (err) {
      alert((err as Error).message)
    }
  }

  async function remove() {
    if (!confirm('Xoá sản phẩm này?')) return
    await api(`/products/${id}`, { method: 'DELETE' })
    navigate('/dashboard')
  }

  if (error) return <p className="error">{error}</p>
  if (!product) return <p className="muted">Đang tải...</p>

  const isOwner = user && (user.id === product.author_id || user.role === 'admin')

  return (
    <div className="detail">
      <article className="article">
        <Link to="/" className="back">← Quay lại Khám phá</Link>
        {product.tags && <p className="cat">{product.tags.split(',').map((t) => t.trim()).filter(Boolean).join(' · ')}</p>}
        <h1>{product.title}</h1>
        <p className="byline">
          <span className="initial" aria-hidden="true">{product.author_name[0]}</span>
          <span>bởi <b>{product.author_name}</b> · 👁 {product.views} lượt xem · ★ {product.avg_rating.toFixed(1)}</span>
        </p>
        {product.image_url && <img className="media-main" src={product.image_url} alt="" onError={(e) => (e.currentTarget.style.display = 'none')} />}
        <p className="prose">{product.description}</p>

        <Missions productId={product.id} isOwner={!!isOwner} />

        <AISummary productId={product.id} isOwner={!!isOwner} feedbackCount={feedbacks.length} />

        <Changelog productId={product.id} isOwner={!!isOwner} feedbacks={feedbacks} onChanged={loadFeedbacks} />

        <section className="feedbacks">
          <h2>Góp ý ({feedbacks.length})</h2>
          {feedbacks.length > 0 && (
            <p className="muted">Tác giả đã xử lý {handledCount(feedbacks)}/{feedbacks.length} góp ý</p>
          )}
          {user ? (
            <form className="box" onSubmit={sendFeedback}>
              <div className="row">
                <label>Mục
                  <select value={section} onChange={(e) => setSection(e.target.value)}>
                    {SECTIONS.map((s) => <option key={s}>{s}</option>)}
                  </select>
                </label>
                <label>Đánh giá
                  <select value={rating} onChange={(e) => setRating(Number(e.target.value))}>
                    {[5, 4, 3, 2, 1].map((n) => <option key={n} value={n}>{'★'.repeat(n)}</option>)}
                  </select>
                </label>
              </div>
              <textarea required minLength={5} placeholder="Bạn thấy sản phẩm thế nào?" value={content} onChange={(e) => setContent(e.target.value)} />
              <button className="btn">Gửi góp ý</button>
              {msg && <p className="muted">{msg}</p>}
            </form>
          ) : (
            <p className="muted"><Link to="/login">Đăng nhập</Link> để góp ý.</p>
          )}

          {feedbacks.length > 0 && (
            <label className="row small">
              Lọc theo trạng thái
              <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
                <option value="">Tất cả</option>
                {Object.entries(STATUS_LABELS).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
              </select>
            </label>
          )}
          {feedbacks.filter((f) => !statusFilter || f.status === statusFilter).map((f) => (
            <FeedbackItem
              key={f.id}
              f={f}
              productAuthorId={product.author_id}
              onChanged={loadFeedbacks}
              onReport={() => report({ feedback_id: f.id })}
            />
          ))}
        </section>
      </article>

      <aside className="aside">
        <div className="panel">
          <h4>Trải nghiệm</h4>
          {product.link ? (
            <a className="btn" href={product.link} target="_blank" rel="noreferrer">Dùng thử</a>
          ) : (
            <p className="muted small">Tác giả chưa gắn link dùng thử.</p>
          )}
          <div className="row between">
            <span className="muted small">Thấy hay thì vote nhé</span>
            <VoteButton productId={product.id} votes={product.votes} voted={product.voted} />
          </div>
        </div>
        <div className="panel">
          <h4>Người đăng</h4>
          <div className="row">
            <span className="initial" aria-hidden="true">{product.author_name[0]}</span>
            <Link to={`/u/${product.author_id}`}>{product.author_name}</Link>
          </div>
        </div>
        {isOwner && (
          <div className="panel">
            <h4>Quản lý bài</h4>
            <Link className="btn-ghost" to={`/products/${id}/edit`}>Sửa</Link>
            <button className="btn-ghost danger" onClick={remove}>Xoá</button>
          </div>
        )}
        {isOwner && <EmbedBadge productId={product.id} />}
        {user && !isOwner && (
          <div className="panel">
            <h4>Báo cáo</h4>
            <button className="btn-ghost" onClick={() => report({ product_id: product.id })}>Báo cáo</button>
          </div>
        )}
      </aside>
    </div>
  )
}
