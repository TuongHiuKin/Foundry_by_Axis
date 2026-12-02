import { useEffect, useState } from 'react'
import { api, post, type AISummary as Summary, type AISummaryState } from '../api'

type Props = {
  productId: number
  isOwner: boolean
  feedbackCount: number // để tải lại khi có góp ý mới
}

// Khung "AI tóm tắt góp ý": ai cũng xem bản đã lưu, tác giả bấm để tóm tắt lại.
export default function AISummary({ productId, isOwner, feedbackCount }: Props) {
  const [state, setState] = useState<AISummaryState | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    api<AISummaryState>(`/products/${productId}/ai-summary`).then(setState).catch(() => setState(null))
  }, [productId, feedbackCount])

  async function generate() {
    setLoading(true)
    setError('')
    try {
      const summary = await post<Summary>(`/products/${productId}/ai-summary`, {})
      setState((s) => (s ? { ...s, summary } : s))
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setLoading(false)
    }
  }

  // Server chưa bật AI, hoặc chưa có bản tóm tắt mà người xem không phải tác giả: ẩn hẳn.
  if (!state || !state.enabled) return null
  const { summary, current_feedback_count: current } = state
  if (!summary && !isOwner) return null

  const newCount = summary ? current - summary.feedback_count : 0

  return (
    <section className="ai-summary">
      <h2>AI tóm tắt góp ý</h2>
      {summary ? (
        <div className="ai-groups">
          <Group title="Điểm mạnh" tone="good" items={summary.strengths} />
          <Group title="Điểm yếu" tone="bad" items={summary.weaknesses} />
          <Group title="Nên sửa" tone="todo" items={summary.suggestions} />
        </div>
      ) : (
        <p className="muted small">Chưa có bản tóm tắt. Cần ít nhất 3 góp ý để AI tóm tắt.</p>
      )}
      {summary && (
        <p className="muted small">
          Tóm tắt từ {summary.feedback_count} góp ý lúc {new Date(summary.created_at).toLocaleString('vi-VN')}
          {newCount > 0 && ` · có ${newCount} góp ý mới từ lần trước`}. AI có thể tóm tắt chưa chính xác.
        </p>
      )}
      {isOwner && (!summary || newCount > 0) && (
        <button className="btn-ghost" onClick={generate} disabled={loading}>
          {loading ? 'AI đang đọc góp ý...' : summary ? 'Tóm tắt lại' : 'Tóm tắt bằng AI'}
        </button>
      )}
      {error && <p className="error small">{error}</p>}
    </section>
  )
}

function Group({ title, tone, items }: { title: string; tone: string; items: string[] }) {
  if (items.length === 0) return null
  return (
    <div className={`ai-group ${tone}`}>
      <b>{title}</b>
      <ul>
        {items.map((it, i) => <li key={i}>{it}</li>)}
      </ul>
    </div>
  )
}
