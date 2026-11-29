import { FlatList, Pressable, RefreshControl, Text, View } from 'react-native'
import { Redirect, router } from 'expo-router'
import { Button, Card, ErrorView, Loading, colors, styles } from '@/components/ui'
import { post, productIdFromLink, type Notification, type NotificationList } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { useApi } from '@/lib/use-api'

export default function Notifications() {
  const { user, loading: authLoading } = useAuth()
  const { data, error, loading, reload } = useApi<NotificationList>(user ? '/notifications' : null)

  if (authLoading) return <Loading />
  if (!user) return <Redirect href="/login" />
  if (loading && !data) return <Loading />
  if (error && !data) return <ErrorView message={error} onRetry={reload} />

  async function open(n: Notification) {
    if (!n.is_read) await post(`/notifications/${n.id}/read`, {}).catch(() => {})
    const id = productIdFromLink(n.link)
    if (id) router.push({ pathname: '/products/[id]', params: { id } })
    else reload()
  }

  async function readAll() {
    await post('/notifications/read-all', {}).catch(() => {})
    reload()
  }

  return (
    <FlatList
      style={styles.screen}
      contentContainerStyle={styles.content}
      data={data?.items ?? []}
      keyExtractor={(n) => String(n.id)}
      refreshControl={<RefreshControl refreshing={loading} onRefresh={reload} colors={[colors.primary]} />}
      ListHeaderComponent={
        data && data.unread > 0 ? <Button title="Đánh dấu đã đọc tất cả" variant="ghost" onPress={readAll} /> : undefined
      }
      renderItem={({ item: n }) => (
        <Pressable accessibilityRole="button" onPress={() => open(n)}>
          <Card>
            <View style={{ borderLeftWidth: n.is_read ? 0 : 3, borderLeftColor: colors.primary, paddingLeft: n.is_read ? 0 : 8 }}>
              <Text style={[styles.text, { fontWeight: n.is_read ? '400' : '700' }]}>{n.message}</Text>
              <Text style={[styles.muted, styles.small, { textAlign: 'left' }]}>
                {new Date(n.created_at).toLocaleString('vi-VN')}
              </Text>
            </View>
          </Card>
        </Pressable>
      )}
      ListEmptyComponent={<Text style={styles.muted}>Bạn chưa có thông báo nào.</Text>}
    />
  )
}
