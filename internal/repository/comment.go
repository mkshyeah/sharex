package repository

import (
	"context"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type commentRepo struct{ db *pgxpool.Pool }

func NewCommentRepository(db *pgxpool.Pool) CommentRepository { return &commentRepo{db: db} }

func (r *commentRepo) Create(ctx context.Context, postID, userID int64, content string) (*domain.Comment, error) {
	c := &domain.Comment{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO comments (post_id, user_id, content)
		 VALUES ($1, $2, $3)
		 RETURNING id, post_id, user_id, content, created_at`,
		postID, userID, content,
	).Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow(ctx,
		`SELECT username FROM users WHERE id = $1`, userID,
	).Scan(&c.Username)
	if err != nil {
		return nil, err
	}

	// Уведомить автора поста (если не сам себе)
	var authorID int64
	if r.db.QueryRow(ctx, `SELECT user_id FROM posts WHERE id = $1`, postID).Scan(&authorID) == nil {
		if authorID != userID {
			r.db.Exec(ctx, //nolint:errcheck
				`INSERT INTO notifications (user_id, actor_id, type, post_id)
				 VALUES ($1, $2, 'comment', $3)`,
				authorID, userID, postID)
		}
	}

	return c, nil
}

func (r *commentRepo) AttachMedia(ctx context.Context, commentID int64, mediaURL, mediaType string) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO comment_media (comment_id, media_url, media_type) VALUES ($1, $2, $3)`,
		commentID, mediaURL, mediaType,
	)
	return err
}

func (r *commentRepo) ListByPost(ctx context.Context, postID int64) ([]domain.Comment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.post_id, c.user_id, u.username, c.content,
		       COALESCE(cm.media_url, '')  AS media_url,
		       COALESCE(cm.media_type, '') AS media_type,
		       c.created_at
		FROM   comments c
		JOIN   users    u  ON u.id  = c.user_id
		LEFT JOIN comment_media cm ON cm.comment_id = c.id
		WHERE  c.post_id = $1
		ORDER  BY c.created_at ASC`,
		postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []domain.Comment
	for rows.Next() {
		var c domain.Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Username, &c.Content,
			&c.MediaURL, &c.MediaType, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}
