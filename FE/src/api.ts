// Hàm gọi API dùng chung cho cả web.
// Tự gắn token đăng nhập (nếu có) và báo lỗi bằng câu tiếng Việt từ server.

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
  user_badges: Badge[] // huy hiệu của người viết góp ý
}

export type FeedbackStatus = 'new' | 'acknowledged' | 'in_progress' | 'done' | 'wont_do'

// Tên tiếng Việt của từng trạng thái góp ý, theo đúng thứ tự xử lý.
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

export type Notification = {
  id: number
  type: 'feedback' | 'reply' | 'status' | 'hidden' | 'mission'
  message: string
  link: string // đường dẫn trên web, ví dụ /products/5
  is_read: boolean
  created_at: string
}

export type NotificationList = { items: Notification[]; unread: number }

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
  points: number // điểm uy tín
  badges: Badge[]
}

// Giống BE (normalizeImageURL): đổi link chia sẻ Google Drive sang link ảnh xem được, để xem trước trên form.
export function driveImageUrl(link: string) {
  const raw = link.trim()
  if (!raw.startsWith('https://drive.google.com/')) return raw
  const url = new URL(raw)
  const id = /^\/file\/d\/([\w-]+)/.exec(url.pathname)?.[1] ?? url.searchParams.get('id')
  return id && /^[\w-]+$/.test(id) ? `https://drive.google.com/thumbnail?id=${id}&sz=w800` : raw
}

export function getToken() {
  return localStorage.getItem('token')
}

export async function api<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = getToken()
  const res = await fetch('/api' + path, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: 'Bearer ' + token } : {}),
      ...options.headers,
    },
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || 'Có lỗi xảy ra')
  return data as T
}

export const post = <T,>(path: string, body: unknown) =>
  api<T>(path, { method: 'POST', body: JSON.stringify(body) })

// Một phiên bản trong nhật ký cập nhật của sản phẩm.
export type Version = {
  id: number
  version: string
  notes: string
  created_at: string
  feedbacks: { id: number; user_id: number; user_name: string; content: string }[]
  avg_rating: number // điểm trung bình các góp ý viết sau bản này
  feedback_count: number
}

export type Badge = { code: 'active' | 'sharp_eye' | 'top3_week'; label: string }

// Bảng xếp hạng sản phẩm theo tuần (tuần bắt đầu thứ Hai 00:00 giờ Việt Nam).
export type WeekLeaderboard = {
  week: string // ví dụ 2026-W49
  starts_at: string
  ends_at: string
  prev_week: string
  next_week: string
  is_current: boolean
  items: { rank: number; week_votes: number; votes_hidden: boolean; product: Product }[]
}

export type Contributor = { user_id: number; name: string; points: number; feedback_count: number; badges: Badge[] }

// Nhiệm vụ dùng thử do tác giả đặt (tối đa 3).
export type Mission = {
  id: number
  position: number
  title: string
  question: string
  answer_count: number // số người đã làm
  my_answer: string // câu trả lời của tôi, rỗng nếu chưa làm
}

export type MissionAnswer = {
  mission_id: number
  mission_title: string
  user_id: number
  user_name: string
  answer: string
  created_at: string
}

// Bản tóm tắt góp ý bằng AI (lưu sẵn trên server).
export type AISummary = {
  strengths: string[]
  weaknesses: string[]
  suggestions: string[]
  feedback_count: number // số góp ý lúc tóm tắt
  created_at: string
}

export type AISummaryState = {
  enabled: boolean // server đã cấu hình dịch vụ AI chưa
  current_feedback_count: number
  summary: AISummary | null
}

// Đoạn mã nhúng huy hiệu "Featured on Foundry" vào README (Markdown) hoặc web/CV (HTML).
// origin là địa chỉ trang Foundry, ví dụ https://foundry.onrender.com
export function badgeSnippets(origin: string, productId: number) {
  const img = `${origin}/api/products/${productId}/badge.svg`
  const page = `${origin}/products/${productId}`
  return {
    img,
    markdown: `[![Featured on Foundry](${img})](${page})`,
    html: `<a href="${page}" target="_blank" rel="noopener"><img src="${img}" alt="Featured on Foundry" height="20"></a>`,
  }
}
