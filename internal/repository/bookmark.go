package repository

import (
	"context"
	"fmt"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type bookmarkRepo struct{ db *pgxpool.Pool }

func NewBookmarkRepository(db *pgxpool.Pool) BookmarkRepository { return &bookmarkRepo{db: db} }

func (r *bookmarkRepo) Toggle(ctx context.Context, userID, postID int64) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM bookmarks WHERE user_id = $1 AND post_id = $2)`,
		userID, postID,
	).Scan(&exists); err != nil {
		return false, err
	}
	if exists {
		_, err := r.db.Exec(ctx,
			`DELETE FROM bookmarks WHERE user_id = $1 AND post_id = $2`, userID, postID)
		return false, err
	}
	_, err := r.db.Exec(ctx,
		`INSERT INTO bookmarks (user_id, post_id) VALUES ($1, $2)`, userID, postID)
	return true, err
}

func (r *bookmarkRepo) ListByUser(ctx context.Context, userID int64) ([]domain.Post, error) {
	// bookmarked_by_me is always true here — no need for an EXISTS subquery
	q := "SELECT " + fmt.Sprintf(postCols, "$1", "$1") + `
		FROM bookmarks bm
		JOIN posts     p ON p.id     = bm.post_id
		JOIN users     u ON u.id     = p.user_id
		LEFT JOIN likes    l ON l.post_id = p.id
		LEFT JOIN comments c ON c.post_id = p.id
		WHERE bm.user_id = $1
		GROUP BY p.id, u.username, bm.created_at
		ORDER BY bm.created_at DESC`

	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}
