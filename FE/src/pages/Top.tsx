import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, type Contributor, type WeekLeaderboard } from '../api'
import Badges from './Badges'

const MEDALS = ['🥇', '🥈', '🥉']

// Trang /top: sản phẩm được vote nhiều nhất trong tuần và người góp ý hàng đầu 30 ngày qua.
export default function Top() {
  const [tab, setTab] = useState<'products' | 'contributors'>('products')
  const [week, setWeek] = useState('') // rỗng = tuần hiện tại
  const [board, setBoard] = useState<WeekLeaderboard | null>(null)
  const [people, setPeople] = useState<Contributor[] | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api<WeekLeaderboard>(`/leaderboard/products${week ? `?week=${week}` : ''}`).then(setBoard).catch((e) => setError(e.message))
  }, [week])
  useEffect(() => {
    if (tab === 'contributors' && !people) api<Contributor[]>('/leaderboard/contributors').then(setPeople).catch((e) => setError(e.message))
  }, [tab, people])

  const day = (s: string) => new Date(s).toLocaleDateString('vi-VN')

  return (
    <>
      <div className="toolbar-head">
        <div>
          <h1>Bảng xếp hạng</h1>
          <p className="sub muted">Tuần tính từ thứ Hai 00:00 giờ Việt Nam.</p>
        </div>
        <div className="tags" role="tablist">
          <button role="tab" aria-selected={tab === 'products'} className={tab === 'products' ? 'tag active' : 'tag'} onClick={() => setTab('products')}>Sản phẩm của tuần</button>
          <button role="tab" aria-selected={tab === 'contributors'} className={tab === 'contributors' ? 'tag active' : 'tag'} onClick={() => setTab('contributors')}>Người góp ý hàng đầu</button>
        </div>
      </div>
      {error && <p className="error">{error}</p>}
      {!error && ((tab === 'products' && !board) || (tab === 'contributors' && !people)) && <p className="muted">Đang tải...</p>}

      {tab === 'products' && board && (
        <section className="board">
          <div className="row between">
            <button className="btn-ghost" onClick={() => setWeek(board.prev_week)}>← Tuần trước</button>
            <b>{board.is_current ? 'Tuần này' : board.week} · {day(board.starts_at)} – {day(new Date(new Date(board.ends_at).getTime() - 1).toISOString())}</b>
            <button className="btn-ghost" disabled={board.is_current} onClick={() => setWeek(board.next_week)}>Tuần sau →</button>
          </div>
          {board.items.length === 0 && <p className="muted">Chưa có sản phẩm nào được vote trong tuần này.</p>}
          <ol className="rank-list">
            {board.items.map((it) => (
              <li key={it.product.id} className="rank-item">
                <span className="rank">{MEDALS[it.rank - 1] ?? `#${it.rank}`}</span>
                <Link to={`/products/${it.product.id}`} className="rank-title">
                  <b>{it.product.title}</b>
                  <span className="muted small">bởi {it.product.author_name}</span>
                </Link>
                <span className="rank-votes">{it.votes_hidden ? 'Mới đăng, ẩn số vote' : `▲ ${it.week_votes}`}</span>
              </li>
            ))}
          </ol>
        </section>
      )}

      {tab === 'contributors' && people && (
        <section className="board">
          <p className="muted small">Điểm từ góp ý viết trong 30 ngày qua: +2 mỗi góp ý, +5 khi được ghi nhận, +10 khi được sửa.</p>
          {people.length === 0 && <p className="muted">Chưa có ai góp ý trong 30 ngày qua.</p>}
          <ol className="rank-list">
            {people.map((u, i) => (
              <li key={u.user_id} className="rank-item">
                <span className="rank">{MEDALS[i] ?? `#${i + 1}`}</span>
                <span className="rank-title">
                  <Link to={`/u/${u.user_id}`}><b>{u.name}</b></Link> <Badges list={u.badges} />
                  <span className="muted small">{u.feedback_count} góp ý</span>
                </span>
                <span className="rank-votes">{u.points} điểm</span>
              </li>
            ))}
          </ol>
        </section>
      )}
    </>
  )
}
