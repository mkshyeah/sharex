package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type notificationService struct{ notifs repository.NotificationRepository }

func NewNotificationService(notifs repository.NotificationRepository) Notification {
	return &notificationService{notifs: notifs}
}

func (s *notificationService) List(ctx context.Context, userID int64) ([]domain.Notification, error) {
	return s.notifs.List(ctx, userID, 50)
}

func (s *notificationService) UnreadCount(ctx context.Context, userID int64) (int, error) {
	return s.notifs.UnreadCount(ctx, userID)
}

func (s *notificationService) MarkAllRead(ctx context.Context, userID int64) error {
	return s.notifs.MarkAllRead(ctx, userID)
}
