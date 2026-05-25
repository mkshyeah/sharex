-- Stories: 24-часовые медиа-истории пользователей
CREATE TABLE IF NOT EXISTS stories (
    id         BIGSERIAL    PRIMARY KEY,
    user_id    BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    media_url  VARCHAR(500) NOT NULL,
    media_type VARCHAR(10)  NOT NULL DEFAULT 'image', -- 'image'
    expires_at TIMESTAMPTZ  NOT NULL DEFAULT NOW() + INTERVAL '24 hours',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_stories_user    ON stories(user_id);
CREATE INDEX idx_stories_expires ON stories(expires_at);

-- Просмотры историй: один пользователь смотрит одну историю один раз
CREATE TABLE IF NOT EXISTS story_views (
    story_id   BIGINT      NOT NULL REFERENCES stories(id) ON DELETE CASCADE,
    user_id    BIGINT      NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (story_id, user_id)
);

-- Репосты: пользователь репостит чужой пост в свой профиль
CREATE TABLE IF NOT EXISTS reposts (
    user_id    BIGINT      NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    post_id    BIGINT      NOT NULL REFERENCES posts(id)  ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, post_id)
);

CREATE INDEX idx_reposts_user ON reposts(user_id, created_at DESC);
