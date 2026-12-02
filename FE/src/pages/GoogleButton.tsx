import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, post, type User } from '../api'
import { useAuth } from '../auth'

// Phần nhỏ của thư viện Google Identity Services mà web dùng tới.
type GoogleId = {
  initialize(o: { client_id: string; callback: (r: { credential: string }) => void }): void
  renderButton(el: HTMLElement, o: Record<string, unknown>): void
}
declare global {
  interface Window { google?: { accounts: { id: GoogleId } } }
}

const SCRIPT_URL = 'https://accounts.google.com/gsi/client'

// Nạp script của Google một lần duy nhất.
let scriptPromise: Promise<void> | null = null
function loadGoogleScript() {
  scriptPromise ??= new Promise((resolve, reject) => {
    const s = document.createElement('script')
    s.src = SCRIPT_URL
    s.async = true
    s.onload = () => resolve()
    s.onerror = () => { scriptPromise = null; reject(new Error('Không tải được Google')) }
    document.head.appendChild(s)
  })
  return scriptPromise
}

// Nút "Đăng nhập bằng Google". Server chưa cấu hình GOOGLE_CLIENT_ID thì không hiện gì.
export function GoogleButton({ register }: { register?: boolean }) {
  const { saveLogin } = useAuth()
  const navigate = useNavigate()
  const box = useRef<HTMLDivElement>(null)
  const [clientId, setClientId] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    api<{ client_id: string }>('/auth/google/config')
      .then((r) => setClientId(r.client_id))
      .catch(() => {})
  }, [])

  useEffect(() => {
    if (!clientId) return
    loadGoogleScript()
      .then(() => {
        const g = window.google?.accounts.id
        if (!g || !box.current) return
        g.initialize({
          client_id: clientId,
          callback: async ({ credential }) => {
            setError('')
            try {
              const res = await post<{ token: string; user: User }>('/auth/google', { credential })
              saveLogin(res.token, res.user)
              navigate('/')
            } catch (err) {
              setError((err as Error).message)
            }
          },
        })
        g.renderButton(box.current, {
          theme: 'outline',
          size: 'large',
          shape: 'pill',
          text: register ? 'signup_with' : 'signin_with',
          locale: 'vi',
          width: box.current.clientWidth || 320,
        })
      })
      .catch((err: Error) => setError(err.message))
  }, [clientId, register, saveLogin, navigate])

  if (!clientId) return null
  return (
    <>
      <p className="divider muted small">hoặc</p>
      <div ref={box} className="google-btn" />
      {error && <p className="error">{error}</p>}
    </>
  )
}
