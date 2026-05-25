package repository

import (
	"context"
	"fmt"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postRepo struct{ db *pgxpool.Pool }

func NewPostRepository(db *pgxpool.Pool) PostRepository { return &postRepo{db: db} }

// postCols is the common SELECT column list — used by all list queries.
// Caller must provide $viewer as the first or second parameter depending on query shape.
// Column order must match scanPosts().
const postCols = `
	p.id,
	p.user_id,
	u.username,
	p.content,
	p.image_url,
	COUNT(DISTINCT l.user_id)                      AS like_count,
	COALESCE(BOOL_OR(l.user_id = %s), false)       AS liked_by_me,
	COUNT(DISTINCT c.id)                            AS comment_count,
	EXISTS(SELECT 1 FROM bookmarks WHERE post_id = p.id AND user_id = %s) AS bookmarked_by_me,
	p.created_at`

const postJoins = `
	FROM posts p
	JOIN  users    u ON u.id     = p.user_id
	LEFT JOIN likes    l ON l.post_id = p.id
	LEFT JOIN comments c ON c.post_id = p.id`

// buildPostSelect returns SELECT ... FROM ... LEFT JOINs with viewer param substituted.
func buildPostSelect(viewerParam string) string {
	return "SELECT " + fmt.Sprintf(postCols, viewerParam, viewerParam) + postJoins
}

func (r *postRepo) Create(ctx context.Context, userID int64, content, imageURL string) (*domain.Post, error) {
	p := &domain.Post{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO posts (user_id, content, image_url)
		 VALUES ($1, $2, $3)
		 RETURNING id, user_id, content, image_url, created_at`,
		userID, content, imageURL,
	).Scan(&p.ID, &p.UserID, &p.Content, &p.ImageURL, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow(ctx, `SELECT username FROM users WHERE id = $1`, userID).Scan(&p.Username)
	return p, err
}

func (r *postRepo) List(ctx context.Context, viewerID int64) ([]domain.Post, error) {
	q := buildPostSelect("$1") + `
		GROUP BY p.id, u.username
		ORDER BY p.created_at DESC`
	rows, err := r.db.Query(ctx, q, viewerID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func (r *postRepo) ListFollowing(ctx context.Context, viewerID int64) ([]domain.Post, error) {
	q := buildPostSelect("$1") + `
		WHERE p.user_id IN (SELECT following_id FROM follows WHERE follower_id = $1)
		   OR p.user_id = $1
		GROUP BY p.id, u.username
		ORDER BY p.created_at DESC`
	rows, err := r.db.Query(ctx, q, viewerID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func (r *postRepo) ListTrending(ctx context.Context, viewerID int64) ([]domain.Post, error) {
	q := buildPostSelect("$1") + `
		WHERE p.created_at > NOW() - INTERVAL '48 hours'
		GROUP BY p.id, u.username
		ORDER BY (COUNT(DISTINCT l.user_id) * 2 + COUNT(DISTINCT c.id)) DESC, p.created_at DESC
		LIMIT 50`
	rows, err := r.db.Query(ctx, q, viewerID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func (r *postRepo) ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Post, error) {
	q := buildPostSelect("$2") + `
		WHERE p.user_id = $1
		GROUP BY p.id, u.username
		ORDER BY p.created_at DESC`
	rows, err := r.db.Query(ctx, q, userID, viewerID)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func (r *postRepo) ListByHashtag(ctx context.Context, tag string, viewerID int64) ([]domain.Post, error) {
	q := buildPostSelect("$1") + `
		WHERE p.content ILIKE $2
		GROUP BY p.id, u.username
		ORDER BY p.created_at DESC`
	rows, err := r.db.Query(ctx, q, viewerID, "%#"+tag+"%")
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func (r *postRepo) Search(ctx context.Context, query string, viewerID int64) ([]domain.Post, error) {
	q := buildPostSelect("$1") + `
		WHERE p.content ILIKE $2
		GROUP BY p.id, u.username
		ORDER BY p.created_at DESC
		LIMIT 50`
	rows, err := r.db.Query(ctx, q, viewerID, "%"+query+"%")
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func (r *postRepo) TopByLikes(ctx context.Context, viewerID int64, limit int) ([]domain.Post, error) {
	q := buildPostSelect("$1") + `
		GROUP BY p.id, u.username
		ORDER BY COUNT(DISTINCT l.user_id) DESC, p.created_at DESC
		LIMIT $2`
	rows, err := r.db.Query(ctx, q, viewerID, limit)
	if err != nil {
		return nil, err
	}
	return scanPosts(rows)
}

func (r *postRepo) ToggleLike(ctx context.Context, postID, userID int64) (bool, int, error) {
	var exists bool
	if err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM likes WHERE post_id = $1 AND user_id = $2)`,
		postID, userID,
	).Scan(&exists); err != nil {
		return false, 0, err
	}

	var liked bool
	var err error
	if exists {
		_, err = r.db.Exec(ctx,
			`DELETE FROM likes WHERE post_id = $1 AND user_id = $2`, postID, userID)
	} else {
		_, err = r.db.Exec(ctx,
			`INSERT INTO likes (post_id, user_id) VALUES ($1, $2)`, postID, userID)
		liked = true

		// Уведомление автора поста (если не сам себе)
		var authorID int64
		if r.db.QueryRow(ctx, `SELECT user_id FROM posts WHERE id = $1`, postID).Scan(&authorID) == nil {
			if authorID != userID {
				r.db.Exec(ctx, //nolint:errcheck
					`INSERT INTO notifications (user_id, actor_id, type, post_id)
					 VALUES ($1, $2, 'like', $3)
					 ON CONFLICT (user_id, actor_id, post_id) WHERE type = 'like' DO NOTHING`,
					authorID, userID, postID)
			}
		}
	}
	if err != nil {
		return false, 0, err
	}

	var count int
	err = r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM likes WHERE post_id = $1`, postID,
	).Scan(&count)
	return liked, count, err
}

// scanPosts scans rows from any post list query.
// Column order: id, user_id, username, content, image_url,
//               like_count, liked_by_me, comment_count, bookmarked_by_me, created_at
func scanPosts(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close()
}) ([]domain.Post, error) {
	defer rows.Close()
	var posts []domain.Post
	for rows.Next() {
		var p domain.Post
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.Username, &p.Content, &p.ImageURL,
			&p.LikeCount, &p.LikedByMe, &p.CommentCount, &p.BookmarkedByMe,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}
