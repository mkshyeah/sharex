package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type postService struct{ posts repository.PostRepository }

func NewPostService(posts repository.PostRepository) Post { return &postService{posts: posts} }

func (s *postService) Create(ctx context.Context, userID int64, content, imageURL string) (*domain.Post, error) {
	return s.posts.Create(ctx, userID, content, imageURL)
}

func (s *postService) List(ctx context.Context, viewerID int64) ([]domain.Post, error) {
	return s.posts.List(ctx, viewerID)
}

func (s *postService) ListFollowing(ctx context.Context, viewerID int64) ([]domain.Post, error) {
	return s.posts.ListFollowing(ctx, viewerID)
}

func (s *postService) ListTrending(ctx context.Context, viewerID int64) ([]domain.Post, error) {
	return s.posts.ListTrending(ctx, viewerID)
}

func (s *postService) ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Post, error) {
	return s.posts.ListByUser(ctx, userID, viewerID)
}

func (s *postService) ListByHashtag(ctx context.Context, tag string, viewerID int64) ([]domain.Post, error) {
	return s.posts.ListByHashtag(ctx, tag, viewerID)
}

func (s *postService) Search(ctx context.Context, query string, viewerID int64) ([]domain.Post, error) {
	return s.posts.Search(ctx, query, viewerID)
}

func (s *postService) ToggleLike(ctx context.Context, postID, userID int64) (bool, int, error) {
	return s.posts.ToggleLike(ctx, postID, userID)
}

func (s *postService) TopByLikes(ctx context.Context, viewerID int64, limit int) ([]domain.Post, error) {
	return s.posts.TopByLikes(ctx, viewerID, limit)
}
