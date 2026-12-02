-- Cấu trúc database của Foundry.
-- File này được chạy mỗi lần server khởi động.
-- Dùng "IF NOT EXISTS" nên chạy nhiều lần cũng không sao.

CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'user', -- 'user' hoặc 'admin'
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Sản phẩm do tác giả (author) đăng lên để mọi người dùng thử và góp ý.
CREATE TABLE IF NOT EXISTS products (
    id          BIGSERIAL PRIMARY KEY,
    author_id   BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    link        TEXT NOT NULL DEFAULT '',  -- link dùng thử sản phẩm
    image_url   TEXT NOT NULL DEFAULT '',
    tags        TEXT NOT NULL DEFAULT '',  -- ví dụ: "game,web,ai"
    views       INT  NOT NULL DEFAULT 0,
    hidden      BOOLEAN NOT NULL DEFAULT false, -- admin ẩn sản phẩm vi phạm
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Góp ý của người dùng cho một sản phẩm.
CREATE TABLE IF NOT EXISTS feedbacks (
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    section    TEXT NOT NULL DEFAULT 'chung', -- góp ý theo mục: giao diện, tính năng, lỗi...
    rating     INT  NOT NULL CHECK (rating BETWEEN 1 AND 5),
    content    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Báo cáo vi phạm (spam, nội dung xấu...) gửi cho admin xử lý.
CREATE TABLE IF NOT EXISTS reports (
    id          BIGSERIAL PRIMARY KEY,
    reporter_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id  BIGINT REFERENCES products(id) ON DELETE CASCADE,
    feedback_id BIGINT REFERENCES feedbacks(id) ON DELETE CASCADE,
    reason      TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'open', -- 'open' hoặc 'resolved'
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Index giúp đếm nhanh khi giới hạn tần suất (chống spam).
CREATE INDEX IF NOT EXISTS idx_feedbacks_user_time ON feedbacks (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_reports_reporter_time ON reports (reporter_id, created_at);
CREATE INDEX IF NOT EXISTS idx_products_author_time ON products (author_id, created_at);

-- Upvote: mỗi người chỉ vote 1 lần cho mỗi sản phẩm (kể cả tác giả).
CREATE TABLE IF NOT EXISTS votes (
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, product_id)
);
CREATE INDEX IF NOT EXISTS idx_votes_product ON votes (product_id);

-- Trả lời qua lại dưới một góp ý: chỉ tác giả sản phẩm và người viết góp ý được trả lời.
CREATE TABLE IF NOT EXISTS feedback_replies (
    id          BIGSERIAL PRIMARY KEY,
    feedback_id BIGINT NOT NULL REFERENCES feedbacks(id) ON DELETE CASCADE,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content     TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_feedback_replies_feedback ON feedback_replies (feedback_id, created_at);

-- Trạng thái xử lý góp ý do tác giả đặt:
-- 'new' (Mới), 'acknowledged' (Đã ghi nhận), 'in_progress' (Đang làm), 'done' (Đã sửa), 'wont_do' (Không làm).
ALTER TABLE feedbacks ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'new';

-- Thông báo trong app (web và mobile hỏi lại định kỳ, không dùng push).
CREATE TABLE IF NOT EXISTS notifications (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type       TEXT NOT NULL,              -- 'feedback', 'reply', 'status', 'hidden', 'mission'
    message    TEXT NOT NULL,
    link       TEXT NOT NULL DEFAULT '',   -- đường dẫn trên web, ví dụ /products/5
    is_read    BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications (user_id, is_read, created_at);

-- Hồ sơ công khai. Ảnh đại diện là link (thường là Google Drive của chính người dùng), Foundry không lưu file.
ALTER TABLE users ADD COLUMN IF NOT EXISTS bio TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url TEXT NOT NULL DEFAULT '';

-- Changelog: tác giả đăng phiên bản mới và gắn các góp ý đã được sửa trong bản đó.
CREATE TABLE IF NOT EXISTS product_versions (
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    version    TEXT NOT NULL,              -- ví dụ "v1.1"
    notes      TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_versions_product ON product_versions (product_id, created_at);
CREATE TABLE IF NOT EXISTS version_feedbacks (
    version_id  BIGINT NOT NULL REFERENCES product_versions(id) ON DELETE CASCADE,
    feedback_id BIGINT NOT NULL REFERENCES feedbacks(id) ON DELETE CASCADE,
    PRIMARY KEY (version_id, feedback_id)
);

-- Góp ý đổi góp ý: sản phẩm chỉ lên trang chủ khi tác giả đã góp ý cho 3 sản phẩm của người khác.
-- Sản phẩm đăng trước khi có luật này được miễn: thêm cột với mặc định true (các dòng cũ nhận true),
-- rồi đổi mặc định sang false cho sản phẩm mới. Chạy lại nhiều lần vẫn an toàn.
ALTER TABLE products ADD COLUMN IF NOT EXISTS feedback_rule_exempt BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE products ALTER COLUMN feedback_rule_exempt SET DEFAULT false;

-- Nhiệm vụ dùng thử: tác giả đặt tối đa 3 việc cụ thể cho người thử làm và trả lời.
CREATE TABLE IF NOT EXISTS product_missions (
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    position   INT    NOT NULL,              -- 1, 2, 3
    title      TEXT   NOT NULL,
    question   TEXT   NOT NULL DEFAULT '',   -- câu hỏi sau khi làm xong
    UNIQUE (product_id, position)
);

-- Mỗi người trả lời mỗi nhiệm vụ một lần; gửi lại thì cập nhật câu trả lời.
CREATE TABLE IF NOT EXISTS mission_answers (
    mission_id BIGINT NOT NULL REFERENCES product_missions(id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    answer     TEXT   NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (mission_id, user_id)
);

-- Bản tóm tắt góp ý bằng AI, mỗi sản phẩm giữ 1 bản mới nhất (làm bộ nhớ đệm).
-- feedback_count: số góp ý lúc tóm tắt, dùng để biết có góp ý mới chưa (chưa có thì không gọi AI lại).
CREATE TABLE IF NOT EXISTS ai_summaries (
    product_id     BIGINT PRIMARY KEY REFERENCES products(id) ON DELETE CASCADE,
    strengths      TEXT[] NOT NULL DEFAULT '{}',
    weaknesses     TEXT[] NOT NULL DEFAULT '{}',
    suggestions    TEXT[] NOT NULL DEFAULT '{}',
    feedback_count INT    NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
