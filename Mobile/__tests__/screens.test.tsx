import { fireEvent, render, screen, waitFor } from '@testing-library/react-native'
import AuthForm from '@/components/auth-form'
import Changelog from '@/components/changelog'
import Top from '@/app/top'
import Dashboard from '@/app/dashboard'
import Missions from '@/components/missions'
import FeedbackForm from '@/components/feedback-form'
import FeedbackItem from '@/components/feedback-item'
import ProductCard from '@/components/product-card'
import VoteButton from '@/components/vote-button'
import { AuthContext, type AuthState } from '@/lib/auth'
import type { Feedback, Product } from '@/lib/api'

const mockRouter = { push: jest.fn(), replace: jest.fn(), back: jest.fn(), canGoBack: jest.fn(() => true) }
jest.mock('expo-router', () => ({
  // getter: jest.mock được đưa lên đầu file, lúc đó mockRouter chưa khởi tạo
  get router() {
    return mockRouter
  },
  Link: ({ children }: { children: React.ReactNode }) => children,
  Redirect: () => null,
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  useFocusEffect: (cb: () => void) => require('react').useEffect(cb, [cb]),
}))

const mockFetch = jest.fn()
globalThis.fetch = mockFetch as unknown as typeof fetch
const reply = (status: number, body: unknown) =>
  Promise.resolve({ ok: status < 400, status, json: () => Promise.resolve(body) })

beforeEach(() => {
  mockFetch.mockReset()
  Object.values(mockRouter).forEach((f) => f.mockClear())
})

const product: Product = {
  id: 7,
  author_id: 2,
  author_name: 'Lan',
  title: 'Sổ tay từ vựng',
  description: 'Học tiếng Anh mỗi ngày',
  link: 'https://a.vn',
  image_url: '',
  tags: 'app,ai',
  views: 10,
  hidden: false,
  avg_rating: 4.5,
  feedback_count: 3,
  votes: 2,
  voted: false,
  created_at: '2026-11-01T00:00:00Z',
}

async function withAuth(ui: React.ReactElement, overrides: Partial<AuthState> = {}) {
  const value: AuthState = { user: null, loading: false, saveLogin: jest.fn(async () => {}), logout: jest.fn(async () => {}), ...overrides }
  await render(<AuthContext.Provider value={value}>{ui}</AuthContext.Provider>)
  return { value }
}

describe('ProductCard', () => {
  it('shows product info and opens detail on press', async () => {
    await render(<ProductCard p={product} />)
    expect(screen.getByText('Sổ tay từ vựng')).toBeTruthy()
    expect(screen.getByText(/bởi Lan · ★ 4.5 · 3 góp ý/)).toBeTruthy()
    expect(screen.getByText('#ai')).toBeTruthy()
    await fireEvent.press(screen.getByLabelText('Xem Sổ tay từ vựng'))
    expect(mockRouter.push).toHaveBeenCalledWith({ pathname: '/products/[id]', params: { id: '7' } })
  })
})

describe('AuthForm', () => {
  it('logs in, saves the token and goes back', async () => {
    const user = { id: 1, email: 'a@b.vn', name: 'An', role: 'user' }
    mockFetch.mockReturnValue(reply(200, { token: 'jwt', user }))
    const { value } = await withAuth(<AuthForm mode="login" />)

    await fireEvent.changeText(screen.getByLabelText('Email'), 'a@b.vn')
    await fireEvent.changeText(screen.getByLabelText('Mật khẩu'), 'secret1')
    await fireEvent.press(screen.getByRole('button', { name: 'Đăng nhập' }))

    await waitFor(() => expect(value.saveLogin).toHaveBeenCalledWith('jwt', user))
    const [url, opts] = mockFetch.mock.calls[0]
    expect(url).toMatch(/\/auth\/login$/)
    expect(JSON.parse(opts.body)).toEqual({ email: 'a@b.vn', password: 'secret1' })
    await waitFor(() => expect(mockRouter.back).toHaveBeenCalled())
  })

  it('shows the server error when login fails', async () => {
    mockFetch.mockReturnValue(reply(401, { error: 'Email hoặc mật khẩu không đúng' }))
    await withAuth(<AuthForm mode="login" />)
    await fireEvent.press(screen.getByRole('button', { name: 'Đăng nhập' }))
    expect(await screen.findByText('Email hoặc mật khẩu không đúng')).toBeTruthy()
  })

  it('register form sends name too', async () => {
    mockFetch.mockReturnValue(reply(201, { token: 't', user: { id: 2, email: 'c@d.vn', name: 'Chi', role: 'user' } }))
    await withAuth(<AuthForm mode="register" />)
    await fireEvent.changeText(screen.getByLabelText('Tên'), 'Chi')
    await fireEvent.changeText(screen.getByLabelText('Email'), 'c@d.vn')
    await fireEvent.changeText(screen.getByLabelText('Mật khẩu'), '123456')
    await fireEvent.press(screen.getByRole('button', { name: 'Đăng ký' }))
    await waitFor(() => expect(mockFetch).toHaveBeenCalled())
    expect(mockFetch.mock.calls[0][0]).toMatch(/\/auth\/register$/)
    expect(JSON.parse(mockFetch.mock.calls[0][1].body)).toEqual({ name: 'Chi', email: 'c@d.vn', password: '123456' })
  })
})

describe('FeedbackForm', () => {
  it('blocks feedback shorter than 5 characters', async () => {
    await render(<FeedbackForm productId={7} onSent={jest.fn()} />)
    await fireEvent.changeText(screen.getByLabelText('Nội dung góp ý'), 'ok')
    await fireEvent.press(screen.getByRole('button', { name: 'Gửi góp ý' }))
    expect(await screen.findByText('Góp ý cần ít nhất 5 ký tự')).toBeTruthy()
    expect(mockFetch).not.toHaveBeenCalled()
  })

  it('sends section, rating and content then calls onSent', async () => {
    mockFetch.mockReturnValue(reply(201, { ok: true }))
    const onSent = jest.fn()
    await render(<FeedbackForm productId={7} onSent={onSent} />)
    await fireEvent.press(screen.getByRole('button', { name: 'giao diện' }))
    await fireEvent.press(screen.getByRole('button', { name: '3★' }))
    await fireEvent.changeText(screen.getByLabelText('Nội dung góp ý'), 'Nút bấm hơi nhỏ')
    await fireEvent.press(screen.getByRole('button', { name: 'Gửi góp ý' }))

    expect(await screen.findByText('Cảm ơn bạn đã góp ý!')).toBeTruthy()
    expect(onSent).toHaveBeenCalled()
    const [url, opts] = mockFetch.mock.calls[0]
    expect(url).toMatch(/\/products\/7\/feedbacks$/)
    expect(JSON.parse(opts.body)).toEqual({ section: 'giao diện', rating: 3, content: 'Nút bấm hơi nhỏ' })
  })

  it('shows the 429 anti-spam message from the server', async () => {
    mockFetch.mockReturnValue(reply(429, { error: 'Bạn vừa góp ý rồi, đợi 1 phút nhé' }))
    await render(<FeedbackForm productId={7} onSent={jest.fn()} />)
    await fireEvent.changeText(screen.getByLabelText('Nội dung góp ý'), 'Góp ý thêm lần nữa')
    await fireEvent.press(screen.getByRole('button', { name: 'Gửi góp ý' }))
    expect(await screen.findByText('Bạn vừa góp ý rồi, đợi 1 phút nhé')).toBeTruthy()
  })
})

describe('VoteButton', () => {
  it('sends a vote and shows the new count', async () => {
    mockFetch.mockReturnValueOnce(reply(200, { voted: true, votes: 3 }))
    await withAuth(<VoteButton productId={7} votes={2} voted={false} />, {
      user: { id: 1, email: 'a@b.vn', name: 'A', role: 'user' },
    })
    await fireEvent.press(screen.getByLabelText('Vote'))
    await waitFor(() => expect(screen.getByText('▲ 3')).toBeTruthy())
    expect(mockFetch.mock.calls[0][0]).toMatch(/\/products\/7\/vote$/)
    expect(screen.getByLabelText('Bỏ vote')).toBeTruthy()
  })

  it('sends guests to login', async () => {
    await withAuth(<VoteButton productId={7} votes={2} voted={false} />)
    await fireEvent.press(screen.getByLabelText('Vote'))
    expect(mockRouter.push).toHaveBeenCalledWith('/login')
    expect(mockFetch).not.toHaveBeenCalled()
  })
})

const feedback: Feedback = {
  id: 5,
  product_id: 7,
  user_id: 3,
  user_name: 'Minh',
  section: 'giao diện',
  rating: 4,
  content: 'Nút đăng nhập hơi khó thấy',
  status: 'new',
  created_at: '2026-11-02T00:00:00Z',
  user_badges: [{ code: 'sharp_eye', label: 'Mắt tinh' }],
  replies: [
    { id: 1, feedback_id: 5, user_id: 2, user_name: 'Lan', is_author: true, content: 'Cảm ơn bạn', created_at: '2026-11-02T01:00:00Z' },
  ],
}

describe('FeedbackItem', () => {
  it('shows replies with the author badge', async () => {
    await withAuth(<FeedbackItem f={feedback} productAuthorId={2} onChanged={jest.fn()} onReport={jest.fn()} />)
    expect(screen.getByText('Cảm ơn bạn')).toBeTruthy()
    expect(screen.getByText('Lan · Tác giả')).toBeTruthy()
    expect(screen.queryByLabelText('Trả lời góp ý của Minh')).toBeNull()
  })

  it('lets the feedback writer reply', async () => {
    mockFetch.mockReturnValueOnce(reply(201, { id: 2 }))
    const onChanged = jest.fn()
    await withAuth(<FeedbackItem f={feedback} productAuthorId={2} onChanged={onChanged} onReport={jest.fn()} />, {
      user: { id: 3, email: 'm@b.vn', name: 'Minh', role: 'user' },
    })
    await fireEvent.changeText(screen.getByLabelText('Trả lời góp ý của Minh'), 'Đổi màu cam nhé')
    await fireEvent.press(screen.getByText('Trả lời'))
    await waitFor(() => expect(onChanged).toHaveBeenCalled())
    expect(mockFetch.mock.calls[0][0]).toMatch(/\/feedbacks\/5\/replies$/)
    expect(JSON.parse(mockFetch.mock.calls[0][1].body)).toEqual({ content: 'Đổi màu cam nhé' })
  })

  it('hides the reply box from other users', async () => {
    await withAuth(<FeedbackItem f={feedback} productAuthorId={2} onChanged={jest.fn()} onReport={jest.fn()} />, {
      user: { id: 9, email: 'x@b.vn', name: 'X', role: 'user' },
    })
    expect(screen.queryByLabelText('Trả lời góp ý của Minh')).toBeNull()
  })
})

describe('FeedbackItem status', () => {
  it('shows the status to everyone', async () => {
    await withAuth(<FeedbackItem f={{ ...feedback, status: 'done' }} productAuthorId={2} onChanged={jest.fn()} onReport={jest.fn()} />)
    expect(screen.getByLabelText('Trạng thái: Đã sửa')).toBeTruthy()
  })

  it('lets the product author change the status', async () => {
    mockFetch.mockReturnValueOnce(reply(200, { ok: true, status: 'in_progress' }))
    const onChanged = jest.fn()
    await withAuth(<FeedbackItem f={feedback} productAuthorId={2} onChanged={onChanged} onReport={jest.fn()} />, {
      user: { id: 2, email: 'lan@b.vn', name: 'Lan', role: 'user' },
    })
    await fireEvent.press(screen.getByText('Đang làm'))
    await waitFor(() => expect(onChanged).toHaveBeenCalled())
    expect(mockFetch.mock.calls[0][0]).toMatch(/\/feedbacks\/5\/status$/)
    expect(mockFetch.mock.calls[0][1]).toMatchObject({ method: 'PUT', body: JSON.stringify({ status: 'in_progress' }) })
  })
})

describe('Changelog', () => {
  it('shows versions with fixed feedbacks and rating after release', async () => {
    mockFetch.mockReturnValueOnce(reply(200, [
      { id: 1, version: 'v1.1', notes: 'Sửa nút đăng nhập', created_at: '2026-11-03T00:00:00Z', avg_rating: 4.5, feedback_count: 2,
        feedbacks: [{ id: 5, user_id: 3, user_name: 'Minh', content: 'Nút đăng nhập hơi khó thấy' }] },
    ]))
    await render(<Changelog productId={7} />)
    await waitFor(() => expect(screen.getByText('v1.1')).toBeTruthy())
    expect(mockFetch.mock.calls[0][0]).toMatch(/\/products\/7\/versions$/)
    expect(screen.getByText('★ 4.5 từ 2 góp ý sau bản này')).toBeTruthy()
    expect(screen.getByText('✓ Đã sửa góp ý của Minh: Nút đăng nhập hơi khó thấy')).toBeTruthy()
  })

  it('renders nothing when there are no versions', async () => {
    mockFetch.mockReturnValueOnce(reply(200, []))
    await render(<Changelog productId={7} />)
    await waitFor(() => expect(mockFetch).toHaveBeenCalled())
    expect(screen.queryByText('Nhật ký cập nhật')).toBeNull()
  })
})

describe('Top', () => {
  it('shows weekly ranking with medals and hides fresh vote counts', async () => {
    mockFetch.mockReturnValueOnce(reply(200, {
      week: '2026-W49', starts_at: '', ends_at: '', prev_week: '2026-W48', next_week: '2026-W50', is_current: true,
      items: [
        { rank: 1, week_votes: 5, votes_hidden: false, product },
        { rank: 2, week_votes: 0, votes_hidden: true, product: { ...product, id: 8, title: 'App mới' } },
      ],
    }))
    await render(<Top />)
    await waitFor(() => expect(screen.getByText('Sổ tay từ vựng')).toBeTruthy())
    expect(screen.getByText('🥇')).toBeTruthy()
    expect(screen.getByText('▲ 5')).toBeTruthy()
    expect(screen.getByText('Mới đăng')).toBeTruthy()
  })

  it('switches to contributors with points and badges', async () => {
    mockFetch.mockReturnValueOnce(reply(200, { week: '2026-W49', starts_at: '', ends_at: '', prev_week: '', next_week: '', is_current: true, items: [] }))
    mockFetch.mockReturnValueOnce(reply(200, [{ user_id: 3, name: 'Minh', points: 24, feedback_count: 5, badges: [{ code: 'active', label: 'Người góp ý tích cực' }] }]))
    await render(<Top />)
    await fireEvent.press(screen.getByText('Người góp ý'))
    await waitFor(() => expect(screen.getByText('24 điểm')).toBeTruthy())
    expect(mockFetch.mock.calls[1][0]).toMatch(/\/leaderboard\/contributors$/)
    expect(screen.getByText('💬 Người góp ý tích cực')).toBeTruthy()
  })
})

describe('Dashboard feedback-for-feedback', () => {
  const dashboard = (over: object) => ({
    products: [], total_products: 0, total_views: 0, total_feedbacks: 0,
    status_counts: { new: 0, acknowledged: 0, in_progress: 0, done: 0, wont_do: 0 },
    given_feedbacks: 1, needed_feedbacks: 3, unlocked: false, suggestions: [product], ...over,
  })
  const user = { id: 1, email: 'a@b.vn', name: 'A', role: 'user' as const }

  it('shows progress and suggestions while locked', async () => {
    mockFetch.mockReturnValue(reply(200, dashboard({})))
    await withAuth(<Dashboard />, { user })
    await waitFor(() => expect(screen.getByText('Bạn đã góp ý 1/3 sản phẩm để sản phẩm của bạn lên trang chủ')).toBeTruthy())
    await fireEvent.press(screen.getByText('Sổ tay từ vựng · 3 góp ý'))
    expect(mockRouter.push).toHaveBeenCalledWith({ pathname: '/products/[id]', params: { id: '7' } })
  })

  it('hides progress once unlocked', async () => {
    mockFetch.mockReturnValue(reply(200, dashboard({ unlocked: true, given_feedbacks: 3, suggestions: [] })))
    await withAuth(<Dashboard />, { user })
    await waitFor(() => expect(screen.getByText('Xin chào, A')).toBeTruthy())
    expect(screen.queryByText(/lên trang chủ/)).toBeNull()
  })
})

describe('Missions', () => {
  const mission = { id: 4, position: 1, title: 'Tạo ghi chú', question: 'Mất bao lâu?', answer_count: 2, my_answer: '' }

  it('lets a tester answer a mission', async () => {
    mockFetch.mockReturnValueOnce(reply(200, [mission]))
    mockFetch.mockReturnValueOnce(reply(200, { answer: '2 phút' }))
    mockFetch.mockReturnValueOnce(reply(200, [{ ...mission, answer_count: 3, my_answer: '2 phút' }]))
    await withAuth(<Missions productId={7} canAnswer />)
    await waitFor(() => expect(screen.getByText('1. Tạo ghi chú')).toBeTruthy())
    await fireEvent.changeText(screen.getByLabelText('Trả lời nhiệm vụ Tạo ghi chú'), '2 phút')
    await fireEvent.press(screen.getByText('Đã làm xong'))
    await waitFor(() => expect(screen.getByText('3 người đã làm')).toBeTruthy())
    expect(mockFetch.mock.calls[1][0]).toMatch(/\/missions\/4\/answers$/)
    expect(JSON.parse(mockFetch.mock.calls[1][1].body)).toEqual({ answer: '2 phút' })
  })

  it('hides the answer box for the author', async () => {
    mockFetch.mockReturnValueOnce(reply(200, [mission]))
    await withAuth(<Missions productId={7} canAnswer={false} />)
    await waitFor(() => expect(screen.getByText('1. Tạo ghi chú')).toBeTruthy())
    expect(screen.queryByText('Đã làm xong')).toBeNull()
  })
})
