package repository

import (
	"context"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type adminRepo struct{ db *pgxpool.Pool }

func NewAdminRepository(db *pgxpool.Pool) AdminRepository { return &adminRepo{db: db} }

func (r *adminRepo) Stats(ctx context.Context) (*domain.AdminStats, error) {
	s := &domain.AdminStats{}
	err := r.db.QueryRow(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM users),
		  (SELECT COUNT(*) FROM posts),
		  (SELECT COUNT(*) FROM likes),
		  (SELECT COUNT(*) FROM comments),
		  (SELECT COUNT(*) FROM users WHERE created_at >= NOW() - INTERVAL '1 day'),
		  (SELECT COUNT(*) FROM chats),
		  (SELECT COUNT(*) FROM chat_messages)
	`).Scan(&s.TotalUsers, &s.TotalPosts, &s.TotalLikes, &s.TotalComments,
		&s.NewUsersToday, &s.TotalChats, &s.TotalMessages)
	return s, err
}

func (r *adminRepo) RegistrationsPerDay(ctx context.Context, days int) ([]domain.DayCount, error) {
	rows, err := r.db.Query(ctx, `
		SELECT TO_CHAR(d.day::date, 'DD.MM') AS day, COALESCE(cnt, 0) AS count
		FROM generate_series(
		       (NOW() - ($1 || ' days')::INTERVAL)::date,
		       NOW()::date,
		       '1 day'::interval
		     ) AS d(day)
		LEFT JOIN (
		  SELECT DATE(created_at) AS day, COUNT(*) AS cnt
		  FROM users
		  WHERE created_at > NOW() - ($1 || ' days')::INTERVAL
		  GROUP BY DATE(created_at)
		) u ON u.day = d.day::date
		ORDER BY d.day`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDayCounts(rows)
}

func (r *adminRepo) PostsPerDay(ctx context.Context, days int) ([]domain.DayCount, error) {
	rows, err := r.db.Query(ctx, `
		SELECT TO_CHAR(d.day::date, 'DD.MM') AS day, COALESCE(cnt, 0) AS count
		FROM generate_series(
		       (NOW() - ($1 || ' days')::INTERVAL)::date,
		       NOW()::date,
		       '1 day'::interval
		     ) AS d(day)
		LEFT JOIN (
		  SELECT DATE(created_at) AS day, COUNT(*) AS cnt
		  FROM posts
		  WHERE created_at > NOW() - ($1 || ' days')::INTERVAL
		  GROUP BY DATE(created_at)
		) p ON p.day = d.day::date
		ORDER BY d.day`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDayCounts(rows)
}

func (r *adminRepo) LikesPerDay(ctx context.Context, days int) ([]domain.DayCount, error) {
	rows, err := r.db.Query(ctx, `
		SELECT TO_CHAR(d.day::date, 'DD.MM') AS day, COALESCE(cnt, 0) AS count
		FROM generate_series(
		       (NOW() - ($1 || ' days')::INTERVAL)::date,
		       NOW()::date,
		       '1 day'::interval
		     ) AS d(day)
		LEFT JOIN (
		  SELECT DATE(created_at) AS day, COUNT(*) AS cnt
		  FROM likes
		  WHERE created_at > NOW() - ($1 || ' days')::INTERVAL
		  GROUP BY DATE(created_at)
		) l ON l.day = d.day::date
		ORDER BY d.day`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDayCounts(rows)
}

func (r *adminRepo) TopHashtags(ctx context.Context, limit int) ([]domain.HashtagStat, error) {
	rows, err := r.db.Query(ctx, `
		SELECT tag, COUNT(*) AS cnt
		FROM (
		  SELECT LOWER(m[1]) AS tag
		  FROM posts,
		       regexp_matches(content, '#([a-zA-Zа-яёА-ЯЁ0-9_]+)', 'g') AS m
		) h
		GROUP BY tag
		ORDER BY cnt DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.HashtagStat
	for rows.Next() {
		var h domain.HashtagStat
		if err := rows.Scan(&h.Tag, &h.Count); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (r *adminRepo) ListUsers(ctx context.Context) ([]domain.UserAdmin, error) {
	rows, err := r.db.Query(ctx, `
		SELECT u.id, u.username, u.email, COALESCE(u.avatar_url,''),
		       u.is_admin, u.is_blocked,
		       (SELECT COUNT(*) FROM posts   WHERE user_id = u.id),
		       (SELECT COUNT(*) FROM follows WHERE following_id = u.id),
		       u.created_at
		FROM users u
		ORDER BY u.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.UserAdmin
	for rows.Next() {
		var u domain.UserAdmin
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.AvatarURL,
			&u.IsAdmin, &u.IsBlocked,
			&u.PostCount, &u.FollowerCount, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *adminRepo) ToggleBlock(ctx context.Context, userID int64) (bool, error) {
	var blocked bool
	err := r.db.QueryRow(ctx,
		`UPDATE users SET is_blocked = NOT is_blocked WHERE id = $1
		 RETURNING is_blocked`, userID,
	).Scan(&blocked)
	return blocked, err
}

func (r *adminRepo) ToggleAdmin(ctx context.Context, userID int64) (bool, error) {
	var admin bool
	err := r.db.QueryRow(ctx,
		`UPDATE users SET is_admin = NOT is_admin WHERE id = $1
		 RETURNING is_admin`, userID,
	).Scan(&admin)
	return admin, err
}

func (r *adminRepo) ListPosts(ctx context.Context) ([]domain.PostAdmin, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.user_id, u.username, COALESCE(u.avatar_url,''),
		       p.content, COALESCE(p.image_url,''),
		       COUNT(DISTINCT l.user_id) AS likes,
		       COUNT(DISTINCT c.id)      AS comments,
		       p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN likes    l ON l.post_id = p.id
		LEFT JOIN comments c ON c.post_id = p.id
		GROUP BY p.id, u.username, u.avatar_url
		ORDER BY p.created_at DESC
		LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PostAdmin
	for rows.Next() {
		var p domain.PostAdmin
		if err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.AvatarURL,
			&p.Content, &p.ImageURL, &p.LikeCount, &p.CommentCount, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *adminRepo) DeletePost(ctx context.Context, postID int64) error {
	_, err := r.db.Exec(ctx, `DELETE FROM posts WHERE id = $1`, postID)
	return err
}

func scanDayCounts(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]domain.DayCount, error) {
	var out []domain.DayCount
	for rows.Next() {
		var d domain.DayCount
		if err := rows.Scan(&d.Day, &d.Count); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
