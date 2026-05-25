-- Медиа-вложения к комментариям (GIF, стикеры, изображения)
CREATE TABLE IF NOT EXISTS comment_media (
    id         BIGSERIAL    PRIMARY KEY,
    comment_id BIGINT       NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    media_url  VARCHAR(500) NOT NULL,
    media_type VARCHAR(10)  NOT NULL DEFAULT 'image', -- 'image' | 'gif'
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_comment_media_comment ON comment_media(comment_id);
