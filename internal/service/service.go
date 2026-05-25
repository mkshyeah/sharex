package service

import (
	"context"
	"sharex/internal/domain"
	"sharex/internal/repository"
)

type Auth interface {
	Register(ctx context.Context, username, email, password string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (string, error)
	ValidateToken(token string) (int64, error)
}

type User interface {
	FindByID(ctx context.Context, id int64) (*domain.User, error)
	GetProfile(ctx context.Context, username string, viewerID int64) (*domain.UserProfile, error)
	Search(ctx context.Context, query string, viewerID int64) ([]domain.UserProfile, error)
	UpdateProfile(ctx context.Context, userID int64, bio, avatarURL string) error
}

type Post interface {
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

type Follow interface {
	Toggle(ctx context.Context, followerID, followingID int64) (bool, error)
	ListFollowers(ctx context.Context, userID int64) ([]domain.UserProfile, error)
	ListFollowing(ctx context.Context, userID int64) ([]domain.UserProfile, error)
}

type Comment interface {
	Create(ctx context.Context, postID, userID int64, content string) (*domain.Comment, error)
	AttachMedia(ctx context.Context, commentID int64, mediaURL, mediaType string) error
	List(ctx context.Context, postID int64) ([]domain.Comment, error)
}

type Story interface {
	Create(ctx context.Context, userID int64, mediaURL, mediaType string) (*domain.Story, error)
	ListActive(ctx context.Context, viewerID int64) ([]domain.Story, error)
	ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Story, error)
	MarkViewed(ctx context.Context, storyID, userID int64) error
}

type Repost interface {
	Toggle(ctx context.Context, userID, postID int64) (bool, error)
	ListByUser(ctx context.Context, userID, viewerID int64) ([]domain.Post, error)
	IsReposted(ctx context.Context, userID, postID int64) (bool, error)
}

type Chat interface {
	GetOrCreate(ctx context.Context, userA, userB int64) (int64, error)
	ListForUser(ctx context.Context, userID int64) ([]domain.Chat, error)
	GetByID(ctx context.Context, chatID, userID int64) (*domain.Chat, error)
	ListMessages(ctx context.Context, chatID int64) ([]domain.ChatMessage, error)
	SendMessage(ctx context.Context, chatID, senderID int64, content, mediaURL, mediaType string, sharedPostID *int64) (*domain.ChatMessage, error)
}

type Admin interface {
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

type Bookmark interface {
	Toggle(ctx context.Context, userID, postID int64) (bool, error)
	List(ctx context.Context, userID int64) ([]domain.Post, error)
}

type Notification interface {
	List(ctx context.Context, userID int64) ([]domain.Notification, error)
	UnreadCount(ctx context.Context, userID int64) (int, error)
	MarkAllRead(ctx context.Context, userID int64) error
}

type Services struct {
	Auth         Auth
	User         User
	Post         Post
	Follow       Follow
	Comment      Comment
	Bookmark     Bookmark
	Notification Notification
	Story        Story
	Repost       Repost
	Chat         Chat
	Admin        Admin
	Ollama       *OllamaService
}

func NewServices(repos *repository.Repositories, jwtSecret, ollamaURL, ollamaModel string) *Services {
	return &Services{
		Auth:         NewAuthService(repos.User, jwtSecret),
		User:         NewUserService(repos.User),
		Post:         NewPostService(repos.Post),
		Follow:       NewFollowService(repos.Follow),
		Comment:      NewCommentService(repos.Comment),
		Bookmark:     NewBookmarkService(repos.Bookmark),
		Notification: NewNotificationService(repos.Notification),
		Story:        NewStoryService(repos.Story),
		Repost:       NewRepostService(repos.Repost),
		Chat:         NewChatService(repos.Chat),
		Admin:        NewAdminService(repos.Admin),
		Ollama:       NewOllamaService(ollamaURL, ollamaModel),
	}
}
