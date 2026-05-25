package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type commentService struct{ comments repository.CommentRepository }

func NewCommentService(comments repository.CommentRepository) Comment {
	return &commentService{comments: comments}
}

func (s *commentService) Create(ctx context.Context, postID, userID int64, content string) (*domain.Comment, error) {
	return s.comments.Create(ctx, postID, userID, content)
}

func (s *commentService) AttachMedia(ctx context.Context, commentID int64, mediaURL, mediaType string) error {
	return s.comments.AttachMedia(ctx, commentID, mediaURL, mediaType)
}

func (s *commentService) List(ctx context.Context, postID int64) ([]domain.Comment, error) {
	return s.comments.ListByPost(ctx, postID)
}
