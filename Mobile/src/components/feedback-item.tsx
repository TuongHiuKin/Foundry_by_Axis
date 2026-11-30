import { useState } from 'react'
import { Pressable, Text, TextInput, View } from 'react-native'
import Badges from '@/components/badges'
import { STATUS_LABELS, api, post, type Feedback, type FeedbackStatus } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { Button, Card, Chip, colors, styles } from './ui'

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
  // Tác giả sản phẩm (hoặc admin) đổi được trạng thái góp ý.
  const canSetStatus = !!user && (user.id === productAuthorId || user.role === 'admin')

  async function changeStatus(status: FeedbackStatus) {
    setError('')
    try {
      await api(`/feedbacks/${f.id}/status`, { method: 'PUT', body: JSON.stringify({ status }) })
      onChanged()
    } catch (e) {
      setError((e as Error).message)
    }
  }

  async function sendReply() {
    if (!reply.trim()) return
    setSending(true)
    setError('')
    try {
      await post(`/feedbacks/${f.id}/replies`, { content: reply.trim() })
      setReply('')
      onChanged()
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setSending(false)
    }
  }

  return (
    <Card>
      <View style={[styles.row, styles.between]}>
        <View style={[styles.row, { gap: 6 }]}>
          <Text style={{ fontWeight: '700', color: colors.text }}>{f.user_name}</Text>
          <Badges list={f.user_badges} />
        </View>
        <Text style={[styles.muted, styles.small]}>{'★'.repeat(f.rating)} · {f.section}</Text>
      </View>
      <Text
        accessibilityLabel={`Trạng thái: ${STATUS_LABELS[f.status]}`}
        style={[styles.small, { alignSelf: 'flex-start', fontWeight: '700', color: f.status === 'done' ? '#1e7a3c' : colors.muted }]}
      >
        {STATUS_LABELS[f.status]}
      </Text>
      <Text style={styles.text}>{f.content}</Text>

      {f.replies.map((r) => (
        <View
          key={r.id}
          style={{ marginLeft: 12, paddingLeft: 10, borderLeftWidth: 2, borderLeftColor: r.is_author ? colors.primary : colors.border }}
        >
          <Text style={[styles.small, { fontWeight: '700', color: colors.text }]}>
            {r.user_name}{r.is_author ? ' · Tác giả' : ''}
          </Text>
          <Text style={styles.text}>{r.content}</Text>
        </View>
      ))}

      {canReply && (
        <View style={{ gap: 6 }}>
          <TextInput
            accessibilityLabel={`Trả lời góp ý của ${f.user_name}`}
            placeholder="Viết câu trả lời..."
            placeholderTextColor={colors.muted}
            value={reply}
            maxLength={2000}
            onChangeText={setReply}
            style={[styles.input, { paddingVertical: 8 }]}
          />
          <Button title="Trả lời" variant="ghost" onPress={sendReply} loading={sending} disabled={!reply.trim()} />
        </View>
      )}
      {canSetStatus && (
        <View style={styles.row}>
          {(Object.keys(STATUS_LABELS) as FeedbackStatus[]).map((s) => (
            <Chip key={s} label={STATUS_LABELS[s]} active={f.status === s} onPress={() => changeStatus(s)} />
          ))}
        </View>
      )}
      {error ? <Text style={styles.error}>{error}</Text> : null}
      {user && (
        <Pressable accessibilityRole="button" onPress={onReport} hitSlop={8}>
          <Text style={[styles.small, { color: colors.muted, textDecorationLine: 'underline' }]}>Báo cáo góp ý này</Text>
        </Pressable>
      )}
    </Card>
  )
}
