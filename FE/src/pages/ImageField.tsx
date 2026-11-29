import { driveImageUrl } from '../api'

// Ô nhập link ảnh kèm hướng dẫn dùng Google Drive và ảnh xem trước.
export default function ImageField({ label, value, onChange }: { label: string; value: string; onChange: (v: string) => void }) {
  const preview = driveImageUrl(value)
  return (
    <label>
      {label}
      <input placeholder="https://drive.google.com/file/d/..." value={value} onChange={(e) => onChange(e.target.value)} />
      <span className="muted small">
        Tải ảnh lên Google Drive của bạn, bật chia sẻ "Bất kỳ ai có đường liên kết", rồi dán link vào đây.
      </span>
      {preview.startsWith('https://') && (
        <img key={preview} className="preview" src={preview} alt="Xem trước ảnh" onError={(e) => (e.currentTarget.style.display = 'none')} />
      )}
    </label>
  )
}
