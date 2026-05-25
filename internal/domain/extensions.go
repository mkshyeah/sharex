package domain

import "time"

type Story struct {
	ID         int64
	UserID     int64
	Username   string
	AvatarURL  string
	MediaURL   string
	MediaType  string
	ViewCount  int
	ViewedByMe bool
	ExpiresAt  time.Time
	CreatedAt  time.Time
}

type Repost struct {
	ID           int64
	UserID       int64
	Username     string
	OriginalPost Post
	CreatedAt    time.Time
}

type Chat struct {
	ID          int64
	OtherUserID int64
	OtherUser   string
	OtherAvatar string
	LastMessage string
	LastSender  string
	UpdatedAt   time.Time
	Unread      int
}

type ChatMessage struct {
	ID           int64
	ChatID       int64
	SenderID     int64
	SenderName   string
	Content      string
	MediaURL     string
	MediaType    string // '' | 'image' | 'audio' | 'post_share'
	SharedPostID *int64
	SharedPost   *Post
	CreatedAt    time.Time
}
