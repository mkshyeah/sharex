package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type userService struct{ users repository.UserRepository }

func NewUserService(users repository.UserRepository) User { return &userService{users: users} }

func (s *userService) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	return s.users.FindByID(ctx, id)
}

func (s *userService) GetProfile(ctx context.Context, username string, viewerID int64) (*domain.UserProfile, error) {
	return s.users.GetProfile(ctx, username, viewerID)
}

func (s *userService) Search(ctx context.Context, query string, viewerID int64) ([]domain.UserProfile, error) {
	return s.users.Search(ctx, query, viewerID)
}

func (s *userService) UpdateProfile(ctx context.Context, userID int64, bio, avatarURL string) error {
	return s.users.UpdateProfile(ctx, userID, bio, avatarURL)
}
