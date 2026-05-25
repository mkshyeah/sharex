package repository

import (
	"context"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepo struct{ db *pgxpool.Pool }

func NewUserRepository(db *pgxpool.Pool) UserRepository { return &userRepo{db: db} }

func (r *userRepo) Create(ctx context.Context, username, email, passwordHash string) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO users (username, email, password_hash)
		 VALUES ($1, $2, $3)
		 RETURNING id, username, email, created_at`,
		username, email, passwordHash,
	).Scan(&u.ID, &u.Username, &u.Email, &u.CreatedAt)
	return u, err
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, username, email, password_hash, bio, avatar_url, created_at
		 FROM users WHERE email = $1`, email,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Bio, &u.AvatarURL, &u.CreatedAt)
	return u, err
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, username, email, password_hash, bio, avatar_url, is_admin, is_blocked, created_at
		 FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Bio, &u.AvatarURL,
		&u.IsAdmin, &u.IsBlocked, &u.CreatedAt)
	return u, err
}

func (r *userRepo) GetProfile(ctx context.Context, username string, viewerID int64) (*domain.UserProfile, error) {
	p := &domain.UserProfile{}
	err := r.db.QueryRow(ctx, `
		SELECT
			u.id,
			u.username,
			u.bio,
			u.avatar_url,
			(SELECT COUNT(*) FROM follows WHERE following_id = u.id) AS follower_count,
			(SELECT COUNT(*) FROM follows WHERE follower_id  = u.id) AS following_count,
			(SELECT COUNT(*) FROM posts   WHERE user_id      = u.id) AS post_count,
			EXISTS(
				SELECT 1 FROM follows
				WHERE follower_id = $2 AND following_id = u.id
			) AS is_following,
			u.created_at
		FROM users u
		WHERE u.username = $1`,
		username, viewerID,
	).Scan(
		&p.ID, &p.Username, &p.Bio, &p.AvatarURL,
		&p.FollowerCount, &p.FollowingCount, &p.PostCount,
		&p.IsFollowing, &p.CreatedAt,
	)
	return p, err
}

func (r *userRepo) Search(ctx context.Context, query string, viewerID int64) ([]domain.UserProfile, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			u.id,
			u.username,
			u.bio,
			u.avatar_url,
			(SELECT COUNT(*) FROM follows WHERE following_id = u.id) AS follower_count,
			EXISTS(
				SELECT 1 FROM follows
				WHERE follower_id = $2 AND following_id = u.id
			) AS is_following
		FROM users u
		WHERE u.username ILIKE $1 OR u.bio ILIKE $1
		ORDER BY u.username
		LIMIT 20`,
		"%"+query+"%", viewerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.UserProfile
	for rows.Next() {
		var p domain.UserProfile
		if err := rows.Scan(
			&p.ID, &p.Username, &p.Bio, &p.AvatarURL,
			&p.FollowerCount, &p.IsFollowing,
		); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (r *userRepo) UpdateProfile(ctx context.Context, userID int64, bio, avatarURL string) error {
	if avatarURL != "" {
		_, err := r.db.Exec(ctx,
			`UPDATE users SET bio = $2, avatar_url = $3 WHERE id = $1`,
			userID, bio, avatarURL)
		return err
	}
	_, err := r.db.Exec(ctx,
		`UPDATE users SET bio = $2 WHERE id = $1`,
		userID, bio)
	return err
}
