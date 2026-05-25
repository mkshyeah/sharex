package repository

import (
	"context"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type storyRepo struct{ db *pgxpool.Pool }

func NewStoryRepository(db *pgxpool.Pool) StoryRepository { return &storyRepo{db: db} }

func (r *storyRepo) Create(ctx context.Context, userID int64, mediaURL, mediaType string) (*domain.Story, error) {
	s := &domain.Story{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO stories (user_id, media_url, media_type)
		 VALUES ($1, $2, $3)
		 RETURNING id, user_id, media_url, media_type, expires_at, created_at`,
		userID, mediaURL, mediaType,
	).Scan(&s.ID, &s.UserID, &s.MediaURL, &s.MediaType, &s.ExpiresAt, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow(ctx,
		`SELECT username, avatar_url FROM users WHERE id = $1`, userID,
	).Scan(&s.Username, &s.AvatarURL)
	return s, err
}

// ListActive возвращает истории людей, на которых подписан viewerID, плюс собственные.
// Только активные (expires_at > NOW()), сгруппированные по пользователю (берём последнюю).
func (r *storyRepo) ListActive(ctx context.Context, viewerID int64) ([]domain.Story, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT ON (s.user_id)
		       s.id, s.user_id, u.username, u.avatar_url,
		       s.media_url, s.media_type,
		       (SELECT COUNT(*) FROM story_views sv WHERE sv.story_id = s.id) AS view_count,
		       EXISTS(SELECT 1 FROM story_views sv2 WHERE sv2.story_id = s.id AND sv2.user_id = $1) AS viewed_by_me,
		       s.expires_at, s.created_at
		FROM   stories s
		JOIN   users   u ON u.id = s.user_id
		WHERE  s.expires_at > NOW()
		  AND (s.user_id = $1
		       OR s.user_id IN (SELECT following_id FROM follows WHERE follower_id = $1))
		ORDER  BY s.user_id, s.created_at DESC`,
		viewerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stories []domain.Story
	for rows.Next() {
		var s domain.Story
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.Username, &s.AvatarURL,
			&s.MediaURL, &s.MediaType,
			&s.ViewCount, &s.ViewedByMe,
			&s.ExpiresAt, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		stories = append(stories, s)
	}
	return stories, rows.Err()
}

func (r *storyRepo) MarkViewed(ctx context.Context, storyID, userID int64) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO story_views (story_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		storyID, userID,
	)
	return err
}

func (r *storyRepo) ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Story, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.user_id, u.username, u.avatar_url,
		       s.media_url, s.media_type,
		       (SELECT COUNT(*) FROM story_views sv WHERE sv.story_id = s.id) AS view_count,
		       EXISTS(SELECT 1 FROM story_views sv2 WHERE sv2.story_id = s.id AND sv2.user_id = $2) AS viewed_by_me,
		       s.expires_at, s.created_at
		FROM   stories s
		JOIN   users   u ON u.id = s.user_id
		WHERE  s.user_id = $1 AND s.expires_at > NOW()
		ORDER  BY s.created_at DESC`,
		userID, viewerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stories []domain.Story
	for rows.Next() {
		var s domain.Story
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.Username, &s.AvatarURL,
			&s.MediaURL, &s.MediaType,
			&s.ViewCount, &s.ViewedByMe,
			&s.ExpiresAt, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		stories = append(stories, s)
	}
	return stories, rows.Err()
}
