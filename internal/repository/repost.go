package repository

import (
	"context"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type repostRepo struct{ db *pgxpool.Pool }

func NewRepostRepository(db *pgxpool.Pool) RepostRepository { return &repostRepo{db: db} }

func (r *repostRepo) Toggle(ctx context.Context, userID, postID int64) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM reposts WHERE user_id = $1 AND post_id = $2)`,
		userID, postID,
	).Scan(&exists); err != nil {
		return false, err
	}

	if exists {
		_, err := r.db.Exec(ctx,
			`DELETE FROM reposts WHERE user_id = $1 AND post_id = $2`, userID, postID)
		return false, err
	}
	_, err := r.db.Exec(ctx,
		`INSERT INTO reposts (user_id, post_id) VALUES ($1, $2)`, userID, postID)
	return true, err
}

// ListByUser возвращает посты, которые пользователь репостнул, в формате []domain.Post.
func (r *repostRepo) ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Post, error) {
	q := buildPostSelect("$2") + `
		JOIN reposts rp ON rp.post_id = p.id AND rp.user_id = $1
		GROUP BY p.id, u.username, rp.created_at
		ORDER BY rp.created_at DESC`
	rows, err := r.db.Query(ctx, q, userID, viewerID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

// IsReposted проверяет, репостнул ли userID пост postID.
func (r *repostRepo) IsReposted(ctx context.Context, userID, postID int64) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM reposts WHERE user_id = $1 AND post_id = $2)`,
		userID, postID,
	).Scan(&ok)
	return ok, err
}
