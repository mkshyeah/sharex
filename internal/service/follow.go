package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type followService struct{ follows repository.FollowRepository }

func NewFollowService(follows repository.FollowRepository) Follow { return &followService{follows: follows} }

func (s *followService) Toggle(ctx context.Context, followerID, followingID int64) (bool, error) {
	return s.follows.Toggle(ctx, followerID, followingID)
}

func (s *followService) ListFollowers(ctx context.Context, userID int64) ([]domain.UserProfile, error) {
	return s.follows.ListFollowers(ctx, userID)
}

func (s *followService) ListFollowing(ctx context.Context, userID int64) ([]domain.UserProfile, error) {
	return s.follows.ListFollowing(ctx, userID)
}
