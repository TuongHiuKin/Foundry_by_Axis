import type { Badge } from '../api'

const ICONS: Record<Badge['code'], string> = { active: '💬', sharp_eye: '🔍', top3_week: '🏆' }

// Huy hiệu nhỏ cạnh tên người dùng.
export default function Badges({ list }: { list?: Badge[] }) {
  if (!list || list.length === 0) return null
  return (
    <>
      {list.map((b) => (
        <span key={b.code} className="badge" title={b.label}>{ICONS[b.code]} {b.label}</span>
      ))}
    </>
  )
}
