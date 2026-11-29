import { useState, type FormEvent } from 'react'
import { post, type Feedback } from '../api'
import { useAuth } from '../auth'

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
        <strong>{f.user_name}</strong>
        <span className="muted small">{'★'.repeat(f.rating)} · {f.section}</span>
      </div>
      <p className="pre">{f.content}</p>

      {f.replies.length > 0 && (
        <div className="replies">
          {f.replies.map((r) => (
            <div key={r.id} className={r.is_author ? 'reply reply-author' : 'reply'}>
              <div className="small">
                <strong>{r.user_name}</strong>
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
      {error && <p className="error small">{error}</p>}
      {user && <button className="link small" onClick={onReport}>Báo cáo góp ý này</button>}
    </div>
  )
}
