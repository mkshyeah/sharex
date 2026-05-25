package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type storyService struct{ repo repository.StoryRepository }

func NewStoryService(repo repository.StoryRepository) Story {
	return &storyService{repo: repo}
}

func (s *storyService) Create(ctx context.Context, userID int64, mediaURL, mediaType string) (*domain.Story, error) {
	return s.repo.Create(ctx, userID, mediaURL, mediaType)
}

func (s *storyService) ListActive(ctx context.Context, viewerID int64) ([]domain.Story, error) {
	return s.repo.ListActive(ctx, viewerID)
}

func (s *storyService) ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Story, error) {
	return s.repo.ListByUser(ctx, userID, viewerID)
}

func (s *storyService) MarkViewed(ctx context.Context, storyID, userID int64) error {
	return s.repo.MarkViewed(ctx, storyID, userID)
}
