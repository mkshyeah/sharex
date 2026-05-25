package domain

import "time"

type User struct {
	ID           int64
	Username     string
	Email        string
	PasswordHash string
	Bio          string
	AvatarURL    string
	IsAdmin      bool
	IsBlocked    bool
	CreatedAt    time.Time
}

type UserProfile struct {
	ID             int64
	Username       string
	Bio            string
	AvatarURL      string
	FollowerCount  int
	FollowingCount int
	PostCount      int
	IsFollowing    bool
	IsOwnProfile   bool
	CreatedAt      time.Time
}

type Post struct {
	ID             int64
	UserID         int64
	Username       string
	Content        string
	ImageURL       string
	LikeCount      int
	LikedByMe      bool
	CommentCount   int
	BookmarkedByMe bool
	CreatedAt      time.Time
}

type Comment struct {
	ID        int64
	PostID    int64
	UserID    int64
	Username  string
	Content   string
	MediaURL  string
	MediaType string
	CreatedAt time.Time
}

type Notification struct {
	ID          int64
	UserID      int64
	ActorID     int64
	ActorName   string
	ActorAvatar string
	Type        string // "like" | "comment" | "follow"
	PostID      *int64
	IsRead      bool
	CreatedAt   time.Time
}
