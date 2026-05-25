package repository

import (
	"context"
	"sharex/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	Create(ctx context.Context, username, email, passwordHash string) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id int64) (*domain.User, error)
	GetProfile(ctx context.Context, username string, viewerID int64) (*domain.UserProfile, error)
	Search(ctx context.Context, query string, viewerID int64) ([]domain.UserProfile, error)
	UpdateProfile(ctx context.Context, userID int64, bio, avatarURL string) error
}

type PostRepository interface {
	Create(ctx context.Context, userID int64, content, imageURL string) (*domain.Post, error)
	List(ctx context.Context, viewerID int64) ([]domain.Post, error)
	ListFollowing(ctx context.Context, viewerID int64) ([]domain.Post, error)
	ListTrending(ctx context.Context, viewerID int64) ([]domain.Post, error)
	ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Post, error)
	ListByHashtag(ctx context.Context, tag string, viewerID int64) ([]domain.Post, error)
	Search(ctx context.Context, query string, viewerID int64) ([]domain.Post, error)
	ToggleLike(ctx context.Context, postID, userID int64) (liked bool, likeCount int, err error)
	TopByLikes(ctx context.Context, viewerID int64, limit int) ([]domain.Post, error)
}

type FollowRepository interface {
	Toggle(ctx context.Context, followerID, followingID int64) (bool, error)
	ListFollowers(ctx context.Context, userID int64) ([]domain.UserProfile, error)
	ListFollowing(ctx context.Context, userID int64) ([]domain.UserProfile, error)
}

type CommentRepository interface {
	Create(ctx context.Context, postID, userID int64, content string) (*domain.Comment, error)
	ListByPost(ctx context.Context, postID int64) ([]domain.Comment, error)
	AttachMedia(ctx context.Context, commentID int64, mediaURL, mediaType string) error
}

type StoryRepository interface {
	Create(ctx context.Context, userID int64, mediaURL, mediaType string) (*domain.Story, error)
	ListActive(ctx context.Context, viewerID int64) ([]domain.Story, error)
	ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Story, error)
	MarkViewed(ctx context.Context, storyID, userID int64) error
}

type RepostRepository interface {
	Toggle(ctx context.Context, userID, postID int64) (bool, error)
	ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Post, error)
	IsReposted(ctx context.Context, userID, postID int64) (bool, error)
}

type ChatRepository interface {
	GetOrCreate(ctx context.Context, userA, userB int64) (int64, error)
	ListForUser(ctx context.Context, userID int64) ([]domain.Chat, error)
	GetByID(ctx context.Context, chatID, userID int64) (*domain.Chat, error)
	ListMessages(ctx context.Context, chatID int64) ([]domain.ChatMessage, error)
	SendMessage(ctx context.Context, chatID, senderID int64, content, mediaURL, mediaType string, sharedPostID *int64) (*domain.ChatMessage, error)
}

type AdminRepository interface {
	Stats(ctx context.Context) (*domain.AdminStats, error)
	RegistrationsPerDay(ctx context.Context, days int) ([]domain.DayCount, error)
	PostsPerDay(ctx context.Context, days int) ([]domain.DayCount, error)
	LikesPerDay(ctx context.Context, days int) ([]domain.DayCount, error)
	TopHashtags(ctx context.Context, limit int) ([]domain.HashtagStat, error)
	ListUsers(ctx context.Context) ([]domain.UserAdmin, error)
	ToggleBlock(ctx context.Context, userID int64) (bool, error)
	ToggleAdmin(ctx context.Context, userID int64) (bool, error)
	ListPosts(ctx context.Context) ([]domain.PostAdmin, error)
	DeletePost(ctx context.Context, postID int64) error
}

type BookmarkRepository interface {
	Toggle(ctx context.Context, userID, postID int64) (bool, error)
	ListByUser(ctx context.Context, userID int64) ([]domain.Post, error)
}

type NotificationRepository interface {
	List(ctx context.Context, userID int64, limit int) ([]domain.Notification, error)
	UnreadCount(ctx context.Context, userID int64) (int, error)
	MarkAllRead(ctx context.Context, userID int64) error
}

type Repositories struct {
	User         UserRepository
	Post         PostRepository
	Follow       FollowRepository
	Comment      CommentRepository
	Bookmark     BookmarkRepository
	Notification NotificationRepository
	Story        StoryRepository
	Repost       RepostRepository
	Chat         ChatRepository
	Admin        AdminRepository
}

func NewRepositories(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		User:         NewUserRepository(db),
		Post:         NewPostRepository(db),
		Follow:       NewFollowRepository(db),
		Comment:      NewCommentRepository(db),
		Bookmark:     NewBookmarkRepository(db),
		Notification: NewNotificationRepository(db),
		Story:        NewStoryRepository(db),
		Repost:       NewRepostRepository(db),
		Chat:         NewChatRepository(db),
		Admin:        NewAdminRepository(db),
	}
}
