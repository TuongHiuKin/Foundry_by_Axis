import { useEffect, useState, type FormEvent } from 'react'
import { api, type Profile } from '../api'
import { useAuth } from '../auth'
import ImageField from './ImageField'

// Form sửa hồ sơ công khai, đặt trong Dashboard.
export default function ProfileForm() {
  const { user } = useAuth()
  const [form, setForm] = useState({ name: '', bio: '', avatar_url: '' })
  const [msg, setMsg] = useState('')
  const [loaded, setLoaded] = useState(false)

  useEffect(() => {
    if (!user) return
    api<Profile>(`/users/${user.id}`).then((p) => {
      setForm({ name: p.name, bio: p.bio, avatar_url: p.avatar_url })
      setLoaded(true)
    })
  }, [user])

  async function save(e: FormEvent) {
    e.preventDefault()
    try {
      const saved = await api<typeof form>('/me/profile', { method: 'PUT', body: JSON.stringify(form) })
      setForm(saved)
      setMsg('Đã lưu hồ sơ.')
    } catch (err) {
      setMsg((err as Error).message)
    }
  }

  // Chờ tải xong hồ sơ rồi mới hiện form, để dữ liệu cũ không ghi đè chữ đang gõ.
  if (!loaded) return null

  return (
    <form className="box" onSubmit={save} style={{ marginTop: 24 }}>
      <h2>Hồ sơ công khai</h2>
      <label>Tên hiển thị<input required maxLength={50} value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></label>
      <label>Giới thiệu<textarea maxLength={500} value={form.bio} onChange={(e) => setForm({ ...form, bio: e.target.value })} /></label>
      <ImageField label="Ảnh đại diện" value={form.avatar_url} onChange={(v) => setForm({ ...form, avatar_url: v })} />
      <button className="btn">Lưu hồ sơ</button>
      {msg && <p className="muted">{msg}</p>}
    </form>
  )
}
