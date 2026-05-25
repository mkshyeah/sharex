package repository

import (
	"context"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type notificationRepo struct{ db *pgxpool.Pool }

func NewNotificationRepository(db *pgxpool.Pool) NotificationRepository {
	return &notificationRepo{db: db}
}

func (r *notificationRepo) List(ctx context.Context, userID int64, limit int) ([]domain.Notification, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			n.id,
			n.user_id,
			n.actor_id,
			u.username    AS actor_name,
			u.avatar_url  AS actor_avatar,
			n.type,
			n.post_id,
			n.is_read,
			n.created_at
		FROM notifications n
		JOIN users u ON u.id = n.actor_id
		WHERE n.user_id = $1
		ORDER BY n.created_at DESC
		LIMIT $2`,
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.Notification
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(
			&n.ID, &n.UserID, &n.ActorID, &n.ActorName, &n.ActorAvatar,
			&n.Type, &n.PostID, &n.IsRead, &n.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

func (r *notificationRepo) UnreadCount(ctx context.Context, userID int64) (int, error) {
	var count int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = false`,
		userID,
	).Scan(&count)
	return count, err
}

func (r *notificationRepo) MarkAllRead(ctx context.Context, userID int64) error {
	_, err := r.db.Exec(ctx,
		`UPDATE notifications SET is_read = true WHERE user_id = $1 AND is_read = false`,
		userID)
	return err
}
