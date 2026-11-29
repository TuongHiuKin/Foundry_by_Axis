// Nhật ký cập nhật của sản phẩm (chỉ xem; tác giả đăng phiên bản trên web).
import { Text, View } from 'react-native'
import { Card, colors, styles } from '@/components/ui'
import type { Version } from '@/lib/api'
import { useApi } from '@/lib/use-api'

export default function Changelog({ productId }: { productId: number }) {
  const { data } = useApi<Version[]>(`/products/${productId}/versions`)
  if (!data || data.length === 0) return null
  return (
    <View style={{ gap: 8 }}>
      <Text style={styles.h2}>Nhật ký cập nhật</Text>
      {data.map((v) => (
        <Card key={v.id}>
          <Text style={{ fontWeight: '700', color: colors.text }}>{v.version}</Text>
          {v.notes ? <Text style={styles.text}>{v.notes}</Text> : null}
          <View style={{ height: 6, borderRadius: 6, backgroundColor: colors.primarySoft, overflow: 'hidden' }}>
            <View style={{ height: 6, width: `${(v.avg_rating / 5) * 100}%`, backgroundColor: colors.primary }} />
          </View>
          <Text style={[styles.muted, { textAlign: 'left' }]}>
            {v.feedback_count > 0 ? `★ ${v.avg_rating.toFixed(1)} từ ${v.feedback_count} góp ý sau bản này` : 'Chưa có góp ý sau bản này'}
          </Text>
          {v.feedbacks.map((f) => (
            <Text key={f.id} style={styles.text}>✓ Đã sửa góp ý của {f.user_name}: {f.content}</Text>
          ))}
        </Card>
      ))}
    </View>
  )
}
