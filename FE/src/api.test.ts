import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, badgeSnippets, post } from './api'

// localStorage giả lập (Vitest chạy trong Node, không có trình duyệt).
function fakeStorage(initial: Record<string, string> = {}) {
  const data = { ...initial }
  return {
    getItem: (k: string) => data[k] ?? null,
    setItem: (k: string, v: string) => { data[k] = v },
    removeItem: (k: string) => { delete data[k] },
  }
}

function mockFetch(status: number, body: unknown) {
  const fn = vi.fn().mockResolvedValue({ ok: status < 400, status, json: () => Promise.resolve(body) })
  vi.stubGlobal('fetch', fn)
  return fn
}

describe('api', () => {
  beforeEach(() => vi.stubGlobal('localStorage', fakeStorage()))
  afterEach(() => vi.unstubAllGlobals())

  it('prefixes path with /api and returns JSON', async () => {
    const fetchFn = mockFetch(200, [{ id: 1 }])
    const data = await api<{ id: number }[]>('/products')
    expect(fetchFn).toHaveBeenCalledWith('/api/products', expect.anything())
    expect(data).toEqual([{ id: 1 }])
  })

  it('adds bearer token when logged in', async () => {
    vi.stubGlobal('localStorage', fakeStorage({ token: 'abc' }))
    const fetchFn = mockFetch(200, {})
    await api('/auth/me')
    const headers = fetchFn.mock.calls[0][1].headers
    expect(headers.Authorization).toBe('Bearer abc')
  })

  it('sends no Authorization header when logged out', async () => {
    const fetchFn = mockFetch(200, {})
    await api('/products')
    expect(fetchFn.mock.calls[0][1].headers.Authorization).toBeUndefined()
  })

  it('throws the server error message', async () => {
    mockFetch(401, { error: 'Bạn cần đăng nhập' })
    await expect(api('/me/dashboard')).rejects.toThrow('Bạn cần đăng nhập')
  })

  it('throws a default message when server sends no error text', async () => {
    mockFetch(500, {})
    await expect(api('/products')).rejects.toThrow('Có lỗi xảy ra')
  })

  it('post sends JSON body with POST method', async () => {
    const fetchFn = mockFetch(201, { id: 7 })
    const res = await post<{ id: number }>('/products', { title: 'X' })
    const options = fetchFn.mock.calls[0][1]
    expect(options.method).toBe('POST')
    expect(JSON.parse(options.body)).toEqual({ title: 'X' })
    expect(res.id).toBe(7)
  })
})

describe('feedback status helpers', () => {
  it('has a Vietnamese label for every status', async () => {
    const { STATUS_LABELS } = await import('./api')
    expect(STATUS_LABELS.done).toBe('Đã sửa')
    expect(Object.keys(STATUS_LABELS)).toEqual(['new', 'acknowledged', 'in_progress', 'done', 'wont_do'])
  })

  it('counts every status except new as handled', async () => {
    const { handledCount } = await import('./api')
    expect(handledCount([{ status: 'new' }, { status: 'done' }, { status: 'wont_do' }, { status: 'in_progress' }])).toBe(3)
    expect(handledCount([])).toBe(0)
  })
})

describe('driveImageUrl', () => {
  it('turns a Drive share link into a thumbnail link', async () => {
    const { driveImageUrl } = await import('./api')
    const thumb = 'https://drive.google.com/thumbnail?id=1AbC_d-9&sz=w800'
    expect(driveImageUrl('https://drive.google.com/file/d/1AbC_d-9/view?usp=sharing')).toBe(thumb)
    expect(driveImageUrl('https://drive.google.com/open?id=1AbC_d-9')).toBe(thumb)
  })

  it('keeps other links as they are', async () => {
    const { driveImageUrl } = await import('./api')
    expect(driveImageUrl(' https://i.imgur.com/a.png ')).toBe('https://i.imgur.com/a.png')
    expect(driveImageUrl('')).toBe('')
  })
})

describe('badgeSnippets', () => {
  it('tạo mã nhúng Markdown và HTML trỏ về trang sản phẩm', () => {
    const s = badgeSnippets('https://foundry.example', 7)
    expect(s.img).toBe('https://foundry.example/api/products/7/badge.svg')
    expect(s.markdown).toBe(
      '[![Featured on Foundry](https://foundry.example/api/products/7/badge.svg)](https://foundry.example/products/7)',
    )
    expect(s.html).toContain('href="https://foundry.example/products/7"')
    expect(s.html).toContain('src="https://foundry.example/api/products/7/badge.svg"')
  })
})
