import { useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { api, post, type Feedback, type Version } from '../api'

type Props = {
  productId: number
  isOwner: boolean
  feedbacks: Feedback[]
  onChanged: () => void // tải lại góp ý vì góp ý được gắn sẽ chuyển sang "Đã sửa"
}

// Nhật ký cập nhật: mỗi phiên bản kèm góp ý đã sửa và điểm trung bình sau bản đó.
export default function Changelog({ productId, isOwner, feedbacks, onChanged }: Props) {
  const [versions, setVersions] = useState<Version[]>([])
  const [open, setOpen] = useState(false)
  const [version, setVersion] = useState('')
  const [notes, setNotes] = useState('')
  const [picked, setPicked] = useState<number[]>([])
  const [error, setError] = useState('')

  function load() {
    api<Version[]>(`/products/${productId}/versions`).then(setVersions)
  }
  useEffect(load, [productId])

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError('')
    try {
      await post(`/products/${productId}/versions`, { version, notes, feedback_ids: picked })
      setVersion('')
      setNotes('')
      setPicked([])
      setOpen(false)
      load()
      onChanged()
    } catch (err) {
      setError((err as Error).message)
    }
  }

  function toggle(id: number) {
    setPicked((p) => (p.includes(id) ? p.filter((x) => x !== id) : [...p, id]))
  }

  const pending = feedbacks.filter((f) => f.status !== 'done' && f.status !== 'wont_do')

  return (
    <section className="changelog">
      <h2>Nhật ký cập nhật</h2>
      {isOwner && !open && <button className="btn-ghost" onClick={() => setOpen(true)}>+ Đăng phiên bản mới</button>}
      {isOwner && open && (
        <form className="box" onSubmit={submit}>
          <input aria-label="Tên phiên bản" required maxLength={20} placeholder="Tên phiên bản, ví dụ v1.1" value={version} onChange={(e) => setVersion(e.target.value)} />
          <textarea aria-label="Ghi chú phiên bản" maxLength={2000} placeholder="Bản này thay đổi gì?" value={notes} onChange={(e) => setNotes(e.target.value)} />
          {pending.length > 0 && (
            <fieldset className="pick">
              <legend className="small muted">Góp ý đã sửa trong bản này</legend>
              {pending.map((f) => (
                <label key={f.id} className="row small">
                  <input type="checkbox" checked={picked.includes(f.id)} onChange={() => toggle(f.id)} />
                  <span><b>{f.user_name}:</b> {f.content}</span>
                </label>
              ))}
            </fieldset>
          )}
          <div className="row">
            <button className="btn">Đăng phiên bản</button>
            <button type="button" className="btn-ghost" onClick={() => setOpen(false)}>Huỷ</button>
          </div>
          {error && <p className="error">{error}</p>}
        </form>
      )}
      {versions.length === 0 && <p className="muted small">Chưa có phiên bản nào.</p>}
      <ol className="versions">
        {versions.map((v) => (
          <li key={v.id} className="version">
            <div className="row between">
              <b>{v.version}</b>
              <span className="muted small">{new Date(v.created_at).toLocaleDateString('vi-VN')}</span>
            </div>
            {v.notes && <p className="prose small">{v.notes}</p>}
            <div className="rating-bar" title="Điểm trung bình các góp ý viết sau bản này">
              <span style={{ width: `${(v.avg_rating / 5) * 100}%` }} />
            </div>
            <p className="muted small">
              {v.feedback_count > 0 ? `★ ${v.avg_rating.toFixed(1)} từ ${v.feedback_count} góp ý sau bản này` : 'Chưa có góp ý sau bản này'}
            </p>
            {v.feedbacks.length > 0 && (
              <ul className="fixed small">
                {v.feedbacks.map((f) => (
                  <li key={f.id}>✓ Đã sửa góp ý của <Link to={`/u/${f.user_id}`}>{f.user_name}</Link>: {f.content}</li>
                ))}
              </ul>
            )}
          </li>
        ))}
      </ol>
    </section>
  )
}
