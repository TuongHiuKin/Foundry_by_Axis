import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { STATUS_LABELS, api, post, type Feedback, type FeedbackStatus } from '../api'
import { useAuth } from '../auth'
import Badges from './Badges'

type Props = {
  f: Feedback
  productAuthorId: number
  onChanged: () => void // tải lại danh sách góp ý sau khi trả lời
  onReport: () => void
}

// Một góp ý kèm cuộc hội thoại giữa tác giả sản phẩm và người viết góp ý.
export default function FeedbackItem({ f, productAuthorId, onChanged, onReport }: Props) {
  const { user } = useAuth()
  const [reply, setReply] = useState('')
  const [error, setError] = useState('')
  const [sending, setSending] = useState(false)

  // Chỉ 2 người trong cuộc hội thoại mới thấy ô trả lời.
  const canReply = !!user && (user.id === productAuthorId || user.id === f.user_id)
  // Tác giả sản phẩm (hoặc admin) đổi được trạng thái góp ý.
  const canSetStatus = !!user && (user.id === productAuthorId || user.role === 'admin')

  async function changeStatus(status: FeedbackStatus) {
    setError('')
    try {
      await api(`/feedbacks/${f.id}/status`, { method: 'PUT', body: JSON.stringify({ status }) })
      onChanged()
    } catch (err) {
      setError((err as Error).message)
    }
  }

  async function sendReply(e: FormEvent) {
    e.preventDefault()
    setSending(true)
    setError('')
    try {
      await post(`/feedbacks/${f.id}/replies`, { content: reply })
      setReply('')
      onChanged()
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setSending(false)
    }
  }

  return (
    <div className="box feedback">
      <div className="row between">
        <div className="row">
          <Link to={`/u/${f.user_id}`}><strong>{f.user_name}</strong></Link>
          <Badges list={f.user_badges} />
          <span className={`status status-${f.status}`}>{STATUS_LABELS[f.status]}</span>
        </div>
        <span className="muted small">{'★'.repeat(f.rating)} · {f.section}</span>
      </div>
      <p className="pre">{f.content}</p>

      {f.replies.length > 0 && (
        <div className="replies">
          {f.replies.map((r) => (
            <div key={r.id} className={r.is_author ? 'reply reply-author' : 'reply'}>
              <div className="small">
                <Link to={`/u/${r.user_id}`}><strong>{r.user_name}</strong></Link>
                {r.is_author && <span className="badge">Tác giả</span>}
              </div>
              <p className="pre">{r.content}</p>
            </div>
          ))}
        </div>
      )}

      {canReply && (
        <form className="reply-form" onSubmit={sendReply}>
          <input
            aria-label={`Trả lời góp ý của ${f.user_name}`}
            placeholder="Viết câu trả lời..."
            value={reply}
            maxLength={2000}
            onChange={(e) => setReply(e.target.value)}
          />
          <button className="btn-ghost" disabled={sending || !reply.trim()}>Trả lời</button>
        </form>
      )}
      {canSetStatus && (
        <label className="row small">
          Trạng thái
          <select
            aria-label={`Trạng thái góp ý của ${f.user_name}`}
            value={f.status}
            onChange={(e) => changeStatus(e.target.value as FeedbackStatus)}
          >
            {Object.entries(STATUS_LABELS).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </select>
        </label>
      )}
      {error && <p className="error small">{error}</p>}
      {user && <button className="link small" onClick={onReport}>Báo cáo góp ý này</button>}
    </div>
  )
}
