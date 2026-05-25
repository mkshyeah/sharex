-- Чаты: диалог между двумя пользователями
-- user1_id < user2_id гарантируется на уровне приложения
CREATE TABLE IF NOT EXISTS chats (
    id         BIGSERIAL   PRIMARY KEY,
    user1_id   BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user2_id   BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user1_id, user2_id),
    CHECK (user1_id < user2_id)
);

CREATE INDEX idx_chats_user1 ON chats(user1_id, updated_at DESC);
CREATE INDEX idx_chats_user2 ON chats(user2_id, updated_at DESC);

-- Сообщения: текст, изображение, аудио или шаринг поста
CREATE TABLE IF NOT EXISTS chat_messages (
    id             BIGSERIAL    PRIMARY KEY,
    chat_id        BIGINT       NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    sender_id      BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content        TEXT         NOT NULL DEFAULT '',
    media_url      VARCHAR(500) NOT NULL DEFAULT '',
    media_type     VARCHAR(20)  NOT NULL DEFAULT '', -- '' | 'image' | 'audio' | 'post_share'
    shared_post_id BIGINT       REFERENCES posts(id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_chat_messages_chat ON chat_messages(chat_id, created_at ASC);
