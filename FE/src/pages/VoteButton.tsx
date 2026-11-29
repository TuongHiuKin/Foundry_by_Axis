import { useState, type MouseEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { post } from '../api'
import { useAuth } from '../auth'

type VoteResult = { voted: boolean; votes: number }

// Nút upvote: bấm lần nữa để bỏ vote. Chưa đăng nhập thì chuyển sang trang đăng nhập.
export default function VoteButton({ productId, votes, voted }: { productId: number } & VoteResult) {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [state, setState] = useState<VoteResult>({ votes, voted })
  const [busy, setBusy] = useState(false)

  async function toggle(e: MouseEvent) {
    // Nút nằm trong thẻ sản phẩm (là một link), chặn để không mở trang chi tiết.
    e.preventDefault()
    e.stopPropagation()
    if (!user) {
      navigate('/login')
      return
    }
    setBusy(true)
    try {
      setState(await post<VoteResult>(`/products/${productId}/vote`, {}))
    } catch (err) {
      alert((err as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <button
      type="button"
      className={state.voted ? 'vote voted' : 'vote'}
      onClick={toggle}
      disabled={busy}
      aria-pressed={state.voted}
      aria-label={state.voted ? 'Bỏ vote' : 'Vote'}
    >
      ▲ {state.votes}
    </button>
  )
}
