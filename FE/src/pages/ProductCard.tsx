import { Link } from 'react-router-dom'
import type { Product } from '../api'
import VoteButton from './VoteButton'

export default function ProductCard({ p }: { p: Product }) {
  const tags = p.tags.split(',').map((t) => t.trim()).filter(Boolean)

  return (
    <Link to={`/products/${p.id}`} className="card">
      {p.image_url ? (
        // Ảnh lỗi (ví dụ file Drive đã bị xoá) thì ẩn đi.
        <img src={p.image_url} alt="" onError={(e) => (e.currentTarget.style.display = 'none')} />
      ) : (
        <div className={`img-placeholder v${p.id % 3}`}>{p.title[0]}</div>
      )}
      <div className="card-body">
        {tags.length > 0 && <span className="cat">{tags.join(' · ')}</span>}
        <div className="row between">
          <h3>{p.title}</h3>
          <VoteButton key={`${p.votes}-${p.voted}`} productId={p.id} votes={p.votes} voted={p.voted} />
        </div>
        <p className="clamp">{p.description}</p>
        <div className="card-foot">
          <span className="initial sm" aria-hidden="true">{p.author_name[0]}</span>
          <span>bởi {p.author_name}</span>
          <span className="meta">
            <span>👁 {p.views}</span>
            <span>★ {p.avg_rating.toFixed(1)}</span>
            <span>💬 {p.feedback_count}</span>
          </span>
        </div>
      </div>
    </Link>
  )
}
