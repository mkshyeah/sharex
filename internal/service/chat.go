package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type chatService struct{ repo repository.ChatRepository }

func NewChatService(repo repository.ChatRepository) Chat {
	return &chatService{repo: repo}
}

func (s *chatService) GetOrCreate(ctx context.Context, userA, userB int64) (int64, error) {
	return s.repo.GetOrCreate(ctx, userA, userB)
}

func (s *chatService) ListForUser(ctx context.Context, userID int64) ([]domain.Chat, error) {
	return s.repo.ListForUser(ctx, userID)
}

func (s *chatService) GetByID(ctx context.Context, chatID, userID int64) (*domain.Chat, error) {
	return s.repo.GetByID(ctx, chatID, userID)
}

func (s *chatService) ListMessages(ctx context.Context, chatID int64) ([]domain.ChatMessage, error) {
	return s.repo.ListMessages(ctx, chatID)
}

func (s *chatService) SendMessage(ctx context.Context, chatID, senderID int64, content, mediaURL, mediaType string, sharedPostID *int64) (*domain.ChatMessage, error) {
	return s.repo.SendMessage(ctx, chatID, senderID, content, mediaURL, mediaType, sharedPostID)
}
