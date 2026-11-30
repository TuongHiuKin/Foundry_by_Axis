import { useState } from 'react'
import { Pressable, ScrollView, Text, View } from 'react-native'
import { router } from 'expo-router'
import Badges from '@/components/badges'
import { Button, Card, ErrorView, Loading, colors, styles } from '@/components/ui'
import type { Contributor, WeekLeaderboard } from '@/lib/api'
import { useApi } from '@/lib/use-api'

const MEDALS = ['🥇', '🥈', '🥉']

// Bảng xếp hạng: sản phẩm của tuần và người góp ý hàng đầu 30 ngày qua.
export default function Top() {
  const [tab, setTab] = useState<'products' | 'contributors'>('products')
  const [week, setWeek] = useState('')
  const board = useApi<WeekLeaderboard>(`/leaderboard/products${week ? `?week=${week}` : ''}`)
  const people = useApi<Contributor[]>(tab === 'contributors' ? '/leaderboard/contributors' : null)

  const tabButton = (key: typeof tab, title: string) => (
    <View style={{ flex: 1 }}>
      <Button title={title} variant={tab === key ? 'primary' : 'ghost'} onPress={() => setTab(key)} />
    </View>
  )

  return (
    <ScrollView style={styles.screen} contentContainerStyle={styles.content}>
      <View style={[styles.row, { flexWrap: 'nowrap' }]}>
        {tabButton('products', 'Sản phẩm của tuần')}
        {tabButton('contributors', 'Người góp ý')}
      </View>

      {tab === 'products' && (
        <>
          {board.loading && !board.data && <Loading />}
          {board.error ? <ErrorView message={board.error} onRetry={board.reload} /> : null}
          {board.data && (
            <>
              <View style={[styles.row, styles.between]}>
                <Pressable accessibilityRole="button" onPress={() => setWeek(board.data!.prev_week)} hitSlop={10}>
                  <Text style={{ color: colors.primary, fontWeight: '700' }}>← Tuần trước</Text>
                </Pressable>
                <Text style={{ fontWeight: '700', color: colors.text }}>{board.data.is_current ? 'Tuần này' : board.data.week}</Text>
                <Pressable
                  accessibilityRole="button"
                  disabled={board.data.is_current}
                  onPress={() => setWeek(board.data!.next_week)}
                  hitSlop={10}
                >
                  <Text style={{ color: board.data.is_current ? colors.muted : colors.primary, fontWeight: '700' }}>Tuần sau →</Text>
                </Pressable>
              </View>
              {board.data.items.length === 0 && <Text style={styles.muted}>Chưa có sản phẩm nào được vote trong tuần này.</Text>}
              {board.data.items.map((it) => (
                <Pressable
                  key={it.product.id}
                  accessibilityRole="link"
                  onPress={() => router.push({ pathname: '/products/[id]', params: { id: String(it.product.id) } })}
                >
                  <Card>
                    <View style={[styles.row, { flexWrap: 'nowrap' }]}>
                      <Text style={{ fontSize: 20, minWidth: 32 }}>{MEDALS[it.rank - 1] ?? `#${it.rank}`}</Text>
                      <View style={{ flex: 1 }}>
                        <Text style={{ fontWeight: '700', color: colors.text }}>{it.product.title}</Text>
                        <Text style={[styles.muted, styles.small, { textAlign: 'left' }]}>bởi {it.product.author_name}</Text>
                      </View>
                      <Text style={{ fontWeight: '700', color: colors.primary }}>{it.votes_hidden ? 'Mới đăng' : `▲ ${it.week_votes}`}</Text>
                    </View>
                  </Card>
                </Pressable>
              ))}
            </>
          )}
        </>
      )}

      {tab === 'contributors' && (
        <>
          {people.loading && !people.data && <Loading />}
          {people.error ? <ErrorView message={people.error} onRetry={people.reload} /> : null}
          {people.data?.length === 0 && <Text style={styles.muted}>Chưa có ai góp ý trong 30 ngày qua.</Text>}
          {people.data?.map((u, i) => (
            <Pressable
              key={u.user_id}
              accessibilityRole="link"
              onPress={() => router.push({ pathname: '/users/[id]', params: { id: String(u.user_id) } })}
            >
              <Card>
                <View style={[styles.row, { flexWrap: 'nowrap' }]}>
                  <Text style={{ fontSize: 20, minWidth: 32 }}>{MEDALS[i] ?? `#${i + 1}`}</Text>
                  <View style={{ flex: 1, gap: 4 }}>
                    <Text style={{ fontWeight: '700', color: colors.text }}>{u.name}</Text>
                    <View style={styles.row}><Badges list={u.badges} /></View>
                  </View>
                  <Text style={{ fontWeight: '700', color: colors.primary }}>{u.points} điểm</Text>
                </View>
              </Card>
            </Pressable>
          ))}
        </>
      )}
    </ScrollView>
  )
}
