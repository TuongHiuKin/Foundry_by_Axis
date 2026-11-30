// Huy hiệu nhỏ cạnh tên người dùng (giống web).
import { Text } from 'react-native'
import { colors } from '@/components/ui'
import type { Badge } from '@/lib/api'

const ICONS: Record<Badge['code'], string> = { active: '💬', sharp_eye: '🔍', top3_week: '🏆' }

export default function Badges({ list }: { list?: Badge[] }) {
  if (!list || list.length === 0) return null
  return (
    <>
      {list.map((b) => (
        <Text
          key={b.code}
          style={{ fontSize: 11, fontWeight: '600', color: colors.primary, backgroundColor: colors.primarySoft, paddingHorizontal: 6, borderRadius: 6 }}
        >
          {ICONS[b.code]} {b.label}
        </Text>
      ))}
    </>
  )
}
