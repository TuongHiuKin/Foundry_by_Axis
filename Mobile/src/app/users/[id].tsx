import { FlatList, Image, Text, View } from 'react-native'
import { Stack, useLocalSearchParams } from 'expo-router'
import Badges from '@/components/badges'
import ProductCard from '@/components/product-card'
import { ErrorView, Loading, colors, styles } from '@/components/ui'
import type { Profile } from '@/lib/api'
import { useApi } from '@/lib/use-api'

// Hồ sơ công khai của một người dùng.
export default function UserProfile() {
  const { id } = useLocalSearchParams<{ id: string }>()
  const { data: p, error, loading, reload } = useApi<Profile>(`/users/${id}`)

  if (loading && !p) return <Loading />
  if (error || !p) return <ErrorView message={error || 'Không tìm thấy người dùng'} onRetry={reload} />

  return (
    <FlatList
      style={styles.screen}
      contentContainerStyle={styles.content}
      data={p.products}
      keyExtractor={(x) => String(x.id)}
      ListHeaderComponent={
        <View style={{ gap: 10 }}>
          <Stack.Screen options={{ title: p.name }} />
          <View style={[styles.row, { flexWrap: 'nowrap', gap: 14 }]}>
            {p.avatar_url ? (
              <Image source={{ uri: p.avatar_url }} style={{ width: 72, height: 72, borderRadius: 36 }} />
            ) : (
              <View style={{ width: 72, height: 72, borderRadius: 36, backgroundColor: colors.primarySoft, alignItems: 'center', justifyContent: 'center' }}>
                <Text style={{ fontSize: 30, fontWeight: '800', color: colors.primary }}>{p.name.slice(0, 1).toUpperCase()}</Text>
              </View>
            )}
            <View style={{ flex: 1 }}>
              <Text style={styles.title}>{p.name}</Text>
              <Text style={{ fontWeight: '700', color: colors.violet }}>{p.points} điểm uy tín</Text>
              <View style={styles.row}><Badges list={p.badges} /></View>
              <Text style={[styles.muted, styles.small, { textAlign: 'left' }]}>
                Tham gia {new Date(p.created_at).toLocaleDateString('vi-VN')}
              </Text>
            </View>
          </View>
          {p.bio ? <Text style={styles.text}>{p.bio}</Text> : null}
          <Text style={[styles.muted, { textAlign: 'left' }]}>
            {p.products.length} sản phẩm · {p.feedback_count} góp ý đã viết · {p.fixed_feedback_count} góp ý được sửa
          </Text>
          <Text style={styles.h2}>Sản phẩm</Text>
        </View>
      }
      renderItem={({ item }) => <ProductCard p={item} />}
      ListEmptyComponent={<Text style={styles.muted}>Chưa đăng sản phẩm nào.</Text>}
    />
  )
}
