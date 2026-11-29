import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, type Product } from '../api'
import { useAuth } from '../auth'
import ProductCard from './ProductCard'

const TAGS = ['web', 'app', 'game', 'ai', 'tool']

export default function Home() {
  const { user } = useAuth()
  const [products, setProducts] = useState<Product[]>([])
  const [q, setQ] = useState('')
  const [tag, setTag] = useState('')
  const [sort, setSort] = useState('new')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    // Đợi người dùng gõ xong 300ms rồi mới tìm, đỡ gọi API liên tục.
    const timer = setTimeout(() => {
      setLoading(true)
      api<Product[]>(`/products?q=${encodeURIComponent(q)}&tag=${encodeURIComponent(tag)}&sort=${sort}`)
        .then(setProducts)
        .catch((e) => setError(e.message))
        .finally(() => setLoading(false))
    }, 300)
    return () => clearTimeout(timer)
  }, [q, tag, sort])

  return (
    <>
      <section className="hero">
        <div className="hero-in">
          <div>
            <span className="eyebrow"><b>Foundry</b> Website · App · Game · Ý tưởng công nghệ</span>
            <h1>
              <span className="line">Lắng nghe góc nhìn thật.</span>{' '}
              <span className="line">Tiếp sức cho <em>điều bạn tin</em>.</span>
            </h1>
            <p className="lead">
              Chia sẻ website, ứng dụng, game và ý tưởng công nghệ của bạn. Cùng cộng đồng trải nghiệm và hoàn thiện sản phẩm.
            </p>
            <div className="hero-cta">
              <a href="#products" className="btn">Khám phá sản phẩm</a>
              <Link to={user ? '/products/new' : '/register'} className="btn-ghost">
                {user ? '+ Đăng sản phẩm' : 'Bắt đầu miễn phí'}
              </Link>
            </div>
          </div>
          <HeroArt />
        </div>
      </section>

      <div className="toolbar" id="products">
        <div className="toolbar-head">
          <div>
            <h2>Sản phẩm mới đăng</h2>
            <p className="sub">Mở một bài, trải nghiệm và để lại góp ý cho người làm.</p>
          </div>
          <div className="search">
            <input placeholder="Tìm sản phẩm..." aria-label="Tìm sản phẩm" value={q} onChange={(e) => setQ(e.target.value)} />
            <select aria-label="Sắp xếp" value={sort} onChange={(e) => setSort(e.target.value)}>
              <option value="new">Mới nhất</option>
              <option value="top">Nhiều vote</option>
            </select>
          </div>
        </div>
        <div className="tags chips">
          <button className={tag === '' ? 'tag active' : 'tag'} onClick={() => setTag('')}>Tất cả</button>
          {TAGS.map((t) => (
            <button key={t} className={tag === t ? 'tag active' : 'tag'} onClick={() => setTag(t)}>#{t}</button>
          ))}
        </div>
      </div>

      {error && <p className="error">{error}</p>}
      {loading ? (
        <p className="muted">Đang tải...</p>
      ) : products.length === 0 ? (
        <p className="empty">Chưa có sản phẩm nào.</p>
      ) : (
        <div className="grid">
          {products.map((p) => <ProductCard key={p.id} p={p} />)}
        </div>
      )}
    </>
  )
}

// Hình minh hoạ ở hero: vòng kết nối và ba thẻ sản phẩm nhỏ (chỉ để trang trí).
function HeroArt() {
  const cx = 200
  const cy = 170
  const point = (r: number, deg: number) => [cx + r * Math.cos((deg * Math.PI) / 180), cy + r * Math.sin((deg * Math.PI) / 180)]
  const outer = [-150, -95, -40, 15, 70, 125, 180].map((d) => point(132, d))
  const inner = [-120, -20, 60, 150].map((d) => point(88, d))
  const links = [[0, 0], [0, 1], [1, 2], [1, 3], [2, 4], [2, 5], [3, 5], [3, 6]]

  return (
    <div className="net" aria-hidden="true">
      <svg viewBox="0 0 400 340">
        <defs>
          <linearGradient id="netStroke" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stopColor="#5B8CFF" />
            <stop offset="1" stopColor="#A78BFA" />
          </linearGradient>
        </defs>
        {inner.map(([x, y], i) => <line key={`c${i}`} x1={cx} y1={cy} x2={x} y2={y} stroke="rgba(170,186,255,.3)" />)}
        {links.map(([i, o]) => (
          <line key={`l${i}${o}`} x1={inner[i][0]} y1={inner[i][1]} x2={outer[o][0]} y2={outer[o][1]} stroke="rgba(170,186,255,.3)" />
        ))}
        <circle cx={cx} cy={cy} r={132} fill="none" stroke="url(#netStroke)" strokeWidth={1.2} opacity={0.75} />
        <circle cx={cx} cy={cy} r={88} fill="none" stroke="rgba(196,181,253,.34)" strokeDasharray="2 7" />
        {inner.map(([x, y], i) => <circle key={`i${i}`} cx={x} cy={y} r={2.8} fill="#93B4FF" />)}
        {outer.map(([x, y], i) => <circle key={`o${i}`} cx={x} cy={y} r={3.6} fill="#C4B5FD" />)}
        <circle cx={cx} cy={cy} r={11} fill="url(#netStroke)" />
      </svg>
      {['a', 'b', 'c'].map((k) => (
        <div key={k} className={`net-card ${k}`}>
          <span className="nc-thumb" />
          <span className="nc-line w1" />
          <span className="nc-line" />
          <span className="nc-dot" />
        </div>
      ))}
    </div>
  )
}
