import { useState } from 'react'
import { Alert, Pressable, Text } from 'react-native'
import { router } from 'expo-router'
import { post } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { colors } from './ui'

type VoteResult = { voted: boolean; votes: number }

// Nút upvote: bấm lần nữa để bỏ vote. Chưa đăng nhập thì chuyển sang màn đăng nhập.
export default function VoteButton({ productId, votes, voted }: { productId: number } & VoteResult) {
  const { user } = useAuth()
  const [state, setState] = useState<VoteResult>({ votes, voted })
  const [busy, setBusy] = useState(false)

  async function toggle() {
    if (!user) {
      router.push('/login')
      return
    }
    setBusy(true)
    try {
      setState(await post<VoteResult>(`/products/${productId}/vote`, {}))
    } catch (e) {
      Alert.alert('Không vote được', (e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={state.voted ? 'Bỏ vote' : 'Vote'}
      accessibilityState={{ selected: state.voted, disabled: busy }}
      onPress={toggle}
      disabled={busy}
      style={{
        borderWidth: 1,
        borderColor: state.voted ? colors.primary : colors.border,
        backgroundColor: state.voted ? colors.primary : colors.card,
        borderRadius: 10,
        paddingHorizontal: 12,
        paddingVertical: 8,
        opacity: busy ? 0.6 : 1,
      }}
    >
      <Text style={{ fontWeight: '700', color: state.voted ? '#fff' : colors.text }}>▲ {state.votes}</Text>
    </Pressable>
  )
}
