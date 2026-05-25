-- Закладки: пользователь сохраняет пост
CREATE TABLE IF NOT EXISTS bookmarks (
    user_id    BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    post_id    BIGINT      NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, post_id)
);

-- Уведомления
CREATE TABLE IF NOT EXISTS notifications (
    id         BIGSERIAL    PRIMARY KEY,
    user_id    BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE, -- получатель
    actor_id   BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE, -- кто инициировал
    type       VARCHAR(20)  NOT NULL,  -- 'like' | 'comment' | 'follow'
    post_id    BIGINT       REFERENCES posts(id) ON DELETE CASCADE,
    is_read    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Один лайк-нотификация на пост от одного актора
CREATE UNIQUE INDEX IF NOT EXISTS idx_notif_unique_like
    ON notifications(user_id, actor_id, post_id)
    WHERE type = 'like';

CREATE INDEX IF NOT EXISTS idx_notifications_user
    ON notifications(user_id, is_read, created_at DESC);
