package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type adminService struct{ repo repository.AdminRepository }

func NewAdminService(repo repository.AdminRepository) Admin { return &adminService{repo: repo} }

func (s *adminService) Stats(ctx context.Context) (*domain.AdminStats, error) {
	return s.repo.Stats(ctx)
}
func (s *adminService) RegistrationsPerDay(ctx context.Context, days int) ([]domain.DayCount, error) {
	return s.repo.RegistrationsPerDay(ctx, days)
}
func (s *adminService) PostsPerDay(ctx context.Context, days int) ([]domain.DayCount, error) {
	return s.repo.PostsPerDay(ctx, days)
}
func (s *adminService) LikesPerDay(ctx context.Context, days int) ([]domain.DayCount, error) {
	return s.repo.LikesPerDay(ctx, days)
}
func (s *adminService) TopHashtags(ctx context.Context, limit int) ([]domain.HashtagStat, error) {
	return s.repo.TopHashtags(ctx, limit)
}
func (s *adminService) ListUsers(ctx context.Context) ([]domain.UserAdmin, error) {
	return s.repo.ListUsers(ctx)
}
func (s *adminService) ToggleBlock(ctx context.Context, userID int64) (bool, error) {
	return s.repo.ToggleBlock(ctx, userID)
}
func (s *adminService) ToggleAdmin(ctx context.Context, userID int64) (bool, error) {
	return s.repo.ToggleAdmin(ctx, userID)
}
func (s *adminService) ListPosts(ctx context.Context) ([]domain.PostAdmin, error) {
	return s.repo.ListPosts(ctx)
}
func (s *adminService) DeletePost(ctx context.Context, postID int64) error {
	return s.repo.DeletePost(ctx, postID)
}
