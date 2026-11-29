// Hàm gọi API dùng chung cho app mobile.
// Giống FE/src/api.ts nhưng gọi URL đầy đủ (server trên Render) và lấy token từ SecureStore.
import { getToken } from './token'

// Kiểu dữ liệu: chép từ FE/src/api.ts, phải giữ giống JSON của BE.
export type User = { id: number; email: string; name: string; role: 'user' | 'admin' }

export type Product = {
  id: number
  author_id: number
  author_name: string
  title: string
  description: string
  link: string
  image_url: string
  tags: string
  views: number
  hidden: boolean
  avg_rating: number
  feedback_count: number
  votes: number
  voted: boolean // người đang xem đã vote chưa
  created_at: string
}

export type Reply = {
  id: number
  feedback_id: number
  user_id: number
  user_name: string
  is_author: boolean // người trả lời là tác giả sản phẩm
  content: string
  created_at: string
}

export type Feedback = {
  id: number
  product_id: number
  user_id: number
  user_name: string
  section: string
  rating: number
  content: string
  status: FeedbackStatus
  created_at: string
  replies: Reply[]
  user_badges: Badge[]
}

export type FeedbackStatus = 'new' | 'acknowledged' | 'in_progress' | 'done' | 'wont_do'

// Giống web: tên tiếng Việt của từng trạng thái góp ý, theo thứ tự xử lý.
export const STATUS_LABELS: Record<FeedbackStatus, string> = {
  new: 'Mới',
  acknowledged: 'Đã ghi nhận',
  in_progress: 'Đang làm',
  done: 'Đã sửa',
  wont_do: 'Không làm',
}

// Số góp ý tác giả đã xử lý (mọi trạng thái khác "Mới").
export function handledCount(list: { status: FeedbackStatus }[]) {
  return list.filter((f) => f.status !== 'new').length
}

export type DashboardData = {
  products: Product[]
  total_products: number
  total_views: number
  total_feedbacks: number
  status_counts: Record<FeedbackStatus, number>
  given_feedbacks: number
  needed_feedbacks: number
  unlocked: boolean
  suggestions: Product[]
}

export type Notification = {
  id: number
  type: 'feedback' | 'reply' | 'status' | 'hidden' | 'mission'
  message: string
  link: string // đường dẫn trên web, ví dụ /products/5
  is_read: boolean
  created_at: string
}

export type NotificationList = { items: Notification[]; unread: number }

// Link thông báo là đường dẫn web "/products/5" -> lấy id 5 để mở màn sản phẩm trên app.
export function productIdFromLink(link: string): string | null {
  const m = /^\/products\/(\d+)$/.exec(link)
  return m ? m[1] : null
}

// Hồ sơ công khai (không có email).
export type Profile = {
  id: number
  name: string
  bio: string
  avatar_url: string
  created_at: string
  products: Product[]
  feedback_count: number
  fixed_feedback_count: number
  points: number
  badges: Badge[]
}

// Một phiên bản trong nhật ký cập nhật (giống web).
export type Version = {
  id: number
  version: string
  notes: string
  created_at: string
  feedbacks: { id: number; user_id: number; user_name: string; content: string }[]
  avg_rating: number
  feedback_count: number
}

export type Badge = { code: 'active' | 'sharp_eye' | 'top3_week'; label: string }

export type WeekLeaderboard = {
  week: string
  starts_at: string
  ends_at: string
  prev_week: string
  next_week: string
  is_current: boolean
  items: { rank: number; week_votes: number; votes_hidden: boolean; product: Product }[]
}

export type Contributor = { user_id: number; name: string; points: number; feedback_count: number; badges: Badge[] }

// Nhiệm vụ dùng thử (giống web). Tác giả đặt nhiệm vụ trên web.
export type Mission = {
  id: number
  position: number
  title: string
  question: string
  answer_count: number
  my_answer: string
}

export type AuthResponse = { token: string; user: User }

// Giống web: tag gợi ý ở trang chủ và các mục góp ý.
export const TAGS = ['web', 'app', 'game', 'ai', 'tool']
export const SECTIONS = ['chung', 'giao diện', 'tính năng', 'hiệu năng', 'lỗi']

export const API_URL = (process.env.EXPO_PUBLIC_API_URL || 'https://foundry-md04.onrender.com/api').replace(/\/+$/, '')

// Render bản miễn phí ngủ khi không ai dùng: lần gọi đầu có thể mất 30–50 giây.
export const TIMEOUT_MS = 60_000

export async function api<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = await getToken()
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), TIMEOUT_MS)
  let res: Response
  try {
    res = await fetch(API_URL + path, {
      ...options,
      signal: controller.signal,
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: 'Bearer ' + token } : {}),
        ...(options.headers as Record<string, string> | undefined),
      },
    })
  } catch {
    throw new Error('Không kết nối được máy chủ, kiểm tra mạng rồi thử lại')
  } finally {
    clearTimeout(timer)
  }
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || 'Có lỗi xảy ra')
  return data as T
}

export const post = <T,>(path: string, body: unknown) =>
  api<T>(path, { method: 'POST', body: JSON.stringify(body) })

// Tạo đường dẫn danh sách sản phẩm có tìm kiếm theo tên và lọc theo tag.
export function productsPath(q: string, tag: string) {
  return `/products?q=${encodeURIComponent(q.trim())}&tag=${encodeURIComponent(tag)}`
}

// "web, ai,,game" -> ["web", "ai", "game"]
export function splitTags(tags: string) {
  return tags.split(',').map((t) => t.trim()).filter(Boolean)
}
