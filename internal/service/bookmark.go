package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type bookmarkService struct{ bookmarks repository.BookmarkRepository }

func NewBookmarkService(bookmarks repository.BookmarkRepository) Bookmark {
	return &bookmarkService{bookmarks: bookmarks}
}

func (s *bookmarkService) Toggle(ctx context.Context, userID, postID int64) (bool, error) {
	return s.bookmarks.Toggle(ctx, userID, postID)
}

func (s *bookmarkService) List(ctx context.Context, userID int64) ([]domain.Post, error) {
	return s.bookmarks.ListByUser(ctx, userID)
}
