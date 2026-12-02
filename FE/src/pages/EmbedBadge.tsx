import { useState } from 'react'
import { badgeSnippets } from '../api'

// Khung cho tác giả lấy mã nhúng huy hiệu "Featured on Foundry" vào README, CV, portfolio.
export default function EmbedBadge({ productId }: { productId: number }) {
  const s = badgeSnippets(window.location.origin, productId)
  const [copied, setCopied] = useState('')

  async function copy(kind: string, text: string) {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(kind)
    } catch {
      setCopied('') // trình duyệt chặn clipboard: người dùng tự bôi đen ô bên dưới để chép
    }
  }

  return (
    <div className="panel embed">
      <h4>Huy hiệu nhúng</h4>
      <img src={s.img} alt="Featured on Foundry" height={20} />
      <p className="muted small">Gắn vào README GitHub, CV hay portfolio để dẫn người xem về trang sản phẩm.</p>
      {([['Markdown', s.markdown], ['HTML', s.html]] as const).map(([kind, text]) => (
        <div key={kind} className="embed-code">
          <div className="row between">
            <span className="small">{kind}</span>
            <button type="button" className="btn-ghost small" onClick={() => copy(kind, text)}>
              {copied === kind ? 'Đã chép' : 'Chép'}
            </button>
          </div>
          <textarea aria-label={`Mã nhúng ${kind}`} readOnly rows={3} value={text} onFocus={(e) => e.currentTarget.select()} />
        </div>
      ))}
    </div>
  )
}
