package repository

import (
	"context"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type chatRepo struct{ db *pgxpool.Pool }

func NewChatRepository(db *pgxpool.Pool) ChatRepository { return &chatRepo{db: db} }

// GetOrCreate возвращает существующий чат между двумя пользователями или создаёт новый.
// Гарантирует user1_id < user2_id.
func (r *chatRepo) GetOrCreate(ctx context.Context, userA, userB int64) (int64, error) {
	u1, u2 := userA, userB
	if u1 > u2 {
		u1, u2 = u2, u1
	}
	var chatID int64
	err := r.db.QueryRow(ctx,
		`INSERT INTO chats (user1_id, user2_id)
		 VALUES ($1, $2)
		 ON CONFLICT (user1_id, user2_id) DO UPDATE SET updated_at = chats.updated_at
		 RETURNING id`,
		u1, u2,
	).Scan(&chatID)
	return chatID, err
}

// ListForUser возвращает все чаты пользователя, отсортированные по дате последнего сообщения.
func (r *chatRepo) ListForUser(ctx context.Context, userID int64) ([]domain.Chat, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
		    c.id,
		    CASE WHEN c.user1_id = $1 THEN c.user2_id ELSE c.user1_id END AS other_id,
		    CASE WHEN c.user1_id = $1 THEN u2.username   ELSE u1.username   END AS other_user,
		    CASE WHEN c.user1_id = $1 THEN u2.avatar_url ELSE u1.avatar_url END AS other_avatar,
		    COALESCE(
		        (SELECT CASE
		                    WHEN m.media_type = 'audio'      THEN '🎤 Голосовое'
		                    WHEN m.media_type = 'image'      THEN '🖼 Изображение'
		                    WHEN m.media_type = 'post_share' THEN '🔗 Пост'
		                    ELSE m.content
		                END
		         FROM chat_messages m WHERE m.chat_id = c.id ORDER BY m.created_at DESC LIMIT 1),
		        ''
		    ) AS last_message,
		    COALESCE(
		        (SELECT u.username FROM chat_messages m JOIN users u ON u.id = m.sender_id
		         WHERE m.chat_id = c.id ORDER BY m.created_at DESC LIMIT 1),
		        ''
		    ) AS last_sender,
		    c.updated_at
		FROM chats c
		JOIN users u1 ON u1.id = c.user1_id
		JOIN users u2 ON u2.id = c.user2_id
		WHERE c.user1_id = $1 OR c.user2_id = $1
		ORDER BY c.updated_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chats []domain.Chat
	for rows.Next() {
		var c domain.Chat
		if err := rows.Scan(
			&c.ID, &c.OtherUserID, &c.OtherUser, &c.OtherAvatar,
			&c.LastMessage, &c.LastSender, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		chats = append(chats, c)
	}
	return chats, rows.Err()
}

// GetByID проверяет, что пользователь является участником чата, и возвращает чат.
func (r *chatRepo) GetByID(ctx context.Context, chatID, userID int64) (*domain.Chat, error) {
	c := &domain.Chat{}
	err := r.db.QueryRow(ctx, `
		SELECT
		    c.id,
		    CASE WHEN c.user1_id = $2 THEN c.user2_id ELSE c.user1_id END,
		    CASE WHEN c.user1_id = $2 THEN u2.username   ELSE u1.username   END,
		    CASE WHEN c.user1_id = $2 THEN u2.avatar_url ELSE u1.avatar_url END,
		    '', '', c.updated_at
		FROM chats c
		JOIN users u1 ON u1.id = c.user1_id
		JOIN users u2 ON u2.id = c.user2_id
		WHERE c.id = $1 AND (c.user1_id = $2 OR c.user2_id = $2)`,
		chatID, userID,
	).Scan(&c.ID, &c.OtherUserID, &c.OtherUser, &c.OtherAvatar, &c.LastMessage, &c.LastSender, &c.UpdatedAt)
	return c, err
}

func (r *chatRepo) ListMessages(ctx context.Context, chatID int64) ([]domain.ChatMessage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.chat_id, m.sender_id, u.username,
		       m.content, m.media_url, m.media_type,
		       m.shared_post_id, m.created_at
		FROM   chat_messages m
		JOIN   users u ON u.id = m.sender_id
		WHERE  m.chat_id = $1
		ORDER  BY m.created_at ASC`,
		chatID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []domain.ChatMessage
	for rows.Next() {
		var m domain.ChatMessage
		if err := rows.Scan(
			&m.ID, &m.ChatID, &m.SenderID, &m.SenderName,
			&m.Content, &m.MediaURL, &m.MediaType,
			&m.SharedPostID, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

func (r *chatRepo) SendMessage(ctx context.Context, chatID, senderID int64, content, mediaURL, mediaType string, sharedPostID *int64) (*domain.ChatMessage, error) {
	m := &domain.ChatMessage{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO chat_messages (chat_id, sender_id, content, media_url, media_type, shared_post_id)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, chat_id, sender_id, content, media_url, media_type, shared_post_id, created_at`,
		chatID, senderID, content, mediaURL, mediaType, sharedPostID,
	).Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Content, &m.MediaURL, &m.MediaType, &m.SharedPostID, &m.CreatedAt)
	if err != nil {
		return nil, err
	}

	_ = r.db.QueryRow(ctx, `SELECT username FROM users WHERE id = $1`, senderID).Scan(&m.SenderName)

	// Обновляем updated_at чата для правильной сортировки в списке
	r.db.Exec(ctx, `UPDATE chats SET updated_at = NOW() WHERE id = $1`, chatID) //nolint:errcheck

	// Если это шаринг поста — загружаем пост
	if m.SharedPostID != nil {
		post := &domain.Post{}
		_ = r.db.QueryRow(ctx, `
			SELECT p.id, p.user_id, u.username, p.content, p.image_url, p.created_at
			FROM posts p JOIN users u ON u.id = p.user_id
			WHERE p.id = $1`, *m.SharedPostID,
		).Scan(&post.ID, &post.UserID, &post.Username, &post.Content, &post.ImageURL, &post.CreatedAt)
		m.SharedPost = post
	}

	return m, nil
}
