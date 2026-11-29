// Nhiệm vụ dùng thử: người thử làm và trả lời ngay trên màn sản phẩm.
import { useState } from 'react'
import { Text, View } from 'react-native'
import { Button, Card, Field, colors, styles } from '@/components/ui'
import { post, type Mission } from '@/lib/api'
import { useApi } from '@/lib/use-api'

export default function Missions({ productId, canAnswer }: { productId: number; canAnswer: boolean }) {
  const { data, reload } = useApi<Mission[]>(`/products/${productId}/missions`)
  if (!data || data.length === 0) return null
  return (
    <View style={{ gap: 8 }}>
      <Text style={styles.h2}>Nhiệm vụ dùng thử</Text>
      {data.map((m) => (
        <MissionCard key={m.id} m={m} canAnswer={canAnswer} onAnswered={reload} />
      ))}
    </View>
  )
}

function MissionCard({ m, canAnswer, onAnswered }: { m: Mission; canAnswer: boolean; onAnswered: () => void }) {
  const [answer, setAnswer] = useState(m.my_answer)
  const [msg, setMsg] = useState('')
  const [sending, setSending] = useState(false)

  async function send() {
    if (!answer.trim()) {
      setMsg('Hãy viết vài chữ về lúc bạn làm nhiệm vụ')
      return
    }
    setSending(true)
    try {
      await post(`/missions/${m.id}/answers`, { answer: answer.trim() })
      setMsg('Đã gửi, cảm ơn bạn!')
      onAnswered()
    } catch (e) {
      setMsg((e as Error).message)
    } finally {
      setSending(false)
    }
  }

  return (
    <Card>
      <Text style={{ fontWeight: '700', color: colors.text }}>
        {m.my_answer ? '✓ ' : ''}{m.position}. {m.title}
      </Text>
      <Text style={[styles.muted, styles.small, { textAlign: 'left' }]}>{m.answer_count} người đã làm</Text>
      {m.question ? <Text style={styles.text}>{m.question}</Text> : null}
      {canAnswer && (
        <>
          <Field label={`Trả lời nhiệm vụ ${m.title}`} value={answer} onChangeText={setAnswer} maxLength={1000} multiline />
          <Button title={m.my_answer ? 'Cập nhật' : 'Đã làm xong'} onPress={send} loading={sending} />
        </>
      )}
      {msg ? <Text style={[styles.muted, { textAlign: 'left' }]}>{msg}</Text> : null}
    </Card>
  )
}
