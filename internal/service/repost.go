package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type repostService struct{ repo repository.RepostRepository }

func NewRepostService(repo repository.RepostRepository) Repost {
	return &repostService{repo: repo}
}

func (s *repostService) Toggle(ctx context.Context, userID, postID int64) (bool, error) {
	return s.repo.Toggle(ctx, userID, postID)
}

func (s *repostService) ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Post, error) {
	return s.repo.ListByUser(ctx, userID, viewerID)
}

func (s *repostService) IsReposted(ctx context.Context, userID, postID int64) (bool, error) {
	return s.repo.IsReposted(ctx, userID, postID)
}
