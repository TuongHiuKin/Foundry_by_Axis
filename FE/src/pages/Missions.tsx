import { useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { api, post, type Mission, type MissionAnswer } from '../api'
import { useAuth } from '../auth'

type Draft = { title: string; question: string }

// Khung "Nhiệm vụ dùng thử": người thử làm và trả lời; tác giả đặt nhiệm vụ và xem câu trả lời.
export default function Missions({ productId, isOwner }: { productId: number; isOwner: boolean }) {
  const { user } = useAuth()
  const [missions, setMissions] = useState<Mission[]>([])
  const [answers, setAnswers] = useState<MissionAnswer[]>([])
  const [editing, setEditing] = useState(false)

  function load() {
    api<Mission[]>(`/products/${productId}/missions`).then(setMissions)
    if (isOwner) api<MissionAnswer[]>(`/products/${productId}/missions/answers`).then(setAnswers)
  }
  useEffect(load, [productId, isOwner, user?.id])

  if (!isOwner && missions.length === 0) return null

  return (
    <section className="missions">
      <h2>Nhiệm vụ dùng thử</h2>
      {isOwner && !editing && (
        <button className="btn-ghost" onClick={() => setEditing(true)}>
          {missions.length ? 'Sửa nhiệm vụ' : '+ Đặt nhiệm vụ cho người thử'}
        </button>
      )}
      {isOwner && editing && (
        <MissionEditor productId={productId} initial={missions} onDone={() => { setEditing(false); load() }} />
      )}
      {!editing && missions.map((m) => (
        <MissionCard key={m.id} m={m} canAnswer={!!user && !isOwner} onAnswered={load} />
      ))}
      {!user && <p className="muted small"><Link to="/login">Đăng nhập</Link> để làm nhiệm vụ.</p>}
      {isOwner && answers.length > 0 && (
        <div className="box">
          <b>Câu trả lời của người thử</b>
          {answers.map((a) => (
            <p key={`${a.mission_id}-${a.user_id}`} className="small">
              <span className="muted">{a.mission_title} · </span>
              <Link to={`/u/${a.user_id}`}>{a.user_name}</Link>: {a.answer}
            </p>
          ))}
        </div>
      )}
    </section>
  )
}

function MissionCard({ m, canAnswer, onAnswered }: { m: Mission; canAnswer: boolean; onAnswered: () => void }) {
  const [answer, setAnswer] = useState(m.my_answer)
  const [msg, setMsg] = useState('')

  async function submit(e: FormEvent) {
    e.preventDefault()
    try {
      await post(`/missions/${m.id}/answers`, { answer })
      setMsg('Đã gửi, cảm ơn bạn!')
      onAnswered()
    } catch (err) {
      setMsg((err as Error).message)
    }
  }

  return (
    <div className="mission">
      <div className="row between">
        <b>{m.my_answer ? '✓ ' : ''}{m.position}. {m.title}</b>
        <span className="muted small">{m.answer_count} người đã làm</span>
      </div>
      {m.question && <p className="small">{m.question}</p>}
      {canAnswer && (
        <form onSubmit={submit} className="row">
          <input
            aria-label={`Trả lời nhiệm vụ ${m.title}`}
            required
            maxLength={1000}
            placeholder={m.question || 'Bạn làm thế nào, gặp khó gì?'}
            value={answer}
            onChange={(e) => setAnswer(e.target.value)}
          />
          <button className="btn">{m.my_answer ? 'Cập nhật' : 'Đã làm xong'}</button>
        </form>
      )}
      {msg && <p className="muted small">{msg}</p>}
    </div>
  )
}

function MissionEditor({ productId, initial, onDone }: { productId: number; initial: Mission[]; onDone: () => void }) {
  const [drafts, setDrafts] = useState<Draft[]>(
    initial.length ? initial.map((m) => ({ title: m.title, question: m.question })) : [{ title: '', question: '' }],
  )
  const [error, setError] = useState('')

  function change(i: number, field: keyof Draft, value: string) {
    setDrafts((d) => d.map((x, j) => (j === i ? { ...x, [field]: value } : x)))
  }

  async function save(e: FormEvent) {
    e.preventDefault()
    setError('')
    try {
      await api(`/products/${productId}/missions`, {
        method: 'PUT',
        body: JSON.stringify({ missions: drafts.filter((d) => d.title.trim()) }),
      })
      onDone()
    } catch (err) {
      setError((err as Error).message)
    }
  }

  return (
    <form className="box" onSubmit={save}>
      <p className="muted small">Tối đa 3 việc cụ thể, ví dụ "Đăng ký và tạo ghi chú đầu tiên". Bỏ trống tên để xoá nhiệm vụ.</p>
      {drafts.map((d, i) => (
        <div key={i} className="mission-edit">
          <input aria-label={`Tên nhiệm vụ ${i + 1}`} maxLength={100} placeholder={`Nhiệm vụ ${i + 1}`} value={d.title} onChange={(e) => change(i, 'title', e.target.value)} />
          <input aria-label={`Câu hỏi nhiệm vụ ${i + 1}`} maxLength={300} placeholder="Câu hỏi sau khi làm (không bắt buộc)" value={d.question} onChange={(e) => change(i, 'question', e.target.value)} />
        </div>
      ))}
      <div className="row">
        {drafts.length < 3 && (
          <button type="button" className="btn-ghost" onClick={() => setDrafts((d) => [...d, { title: '', question: '' }])}>+ Thêm nhiệm vụ</button>
        )}
        <button className="btn">Lưu nhiệm vụ</button>
        <button type="button" className="btn-ghost" onClick={onDone}>Huỷ</button>
      </div>
      {error && <p className="error">{error}</p>}
    </form>
  )
}
