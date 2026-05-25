package repository

import (
	"context"

	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type followRepo struct{ db *pgxpool.Pool }

func NewFollowRepository(db *pgxpool.Pool) FollowRepository { return &followRepo{db: db} }

func (r *followRepo) Toggle(ctx context.Context, followerID, followingID int64) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM follows WHERE follower_id = $1 AND following_id = $2)`,
		followerID, followingID,
	).Scan(&exists); err != nil {
		return false, err
	}

	if exists {
		_, err := r.db.Exec(ctx,
			`DELETE FROM follows WHERE follower_id = $1 AND following_id = $2`,
			followerID, followingID)
		return false, err
	}

	_, err := r.db.Exec(ctx,
		`INSERT INTO follows (follower_id, following_id) VALUES ($1, $2)`,
		followerID, followingID)
	if err != nil {
		return false, err
	}

	// Уведомить того, на кого подписались
	r.db.Exec(ctx, //nolint:errcheck
		`INSERT INTO notifications (user_id, actor_id, type)
		 VALUES ($1, $2, 'follow')`,
		followingID, followerID)

	return true, nil
}

func (r *followRepo) ListFollowers(ctx context.Context, userID int64) ([]domain.UserProfile, error) {
	rows, err := r.db.Query(ctx, `
		SELECT u.id, u.username, COALESCE(u.avatar_url,''), COALESCE(u.bio,''),
		       (SELECT COUNT(*) FROM follows WHERE following_id = u.id),
		       (SELECT COUNT(*) FROM follows WHERE follower_id  = u.id)
		FROM follows f
		JOIN users u ON u.id = f.follower_id
		WHERE f.following_id = $1
		ORDER BY f.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProfiles(rows)
}

func (r *followRepo) ListFollowing(ctx context.Context, userID int64) ([]domain.UserProfile, error) {
	rows, err := r.db.Query(ctx, `
		SELECT u.id, u.username, COALESCE(u.avatar_url,''), COALESCE(u.bio,''),
		       (SELECT COUNT(*) FROM follows WHERE following_id = u.id),
		       (SELECT COUNT(*) FROM follows WHERE follower_id  = u.id)
		FROM follows f
		JOIN users u ON u.id = f.following_id
		WHERE f.follower_id = $1
		ORDER BY f.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProfiles(rows)
}

func scanProfiles(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]domain.UserProfile, error) {
	var result []domain.UserProfile
	for rows.Next() {
		var p domain.UserProfile
		if err := rows.Scan(&p.ID, &p.Username, &p.AvatarURL, &p.Bio,
			&p.FollowerCount, &p.FollowingCount); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
