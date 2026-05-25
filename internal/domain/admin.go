package domain

import "time"

type AdminStats struct {
	TotalUsers    int
	TotalPosts    int
	TotalLikes    int
	TotalComments int
	NewUsersToday int
	TotalChats    int
	TotalMessages int
}

type DayCount struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

type HashtagStat struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

type UserAdmin struct {
	ID            int64
	Username      string
	Email         string
	AvatarURL     string
	IsAdmin       bool
	IsBlocked     bool
	PostCount     int
	FollowerCount int
	CreatedAt     time.Time
}

type PostAdmin struct {
	ID           int64
	UserID       int64
	Username     string
	AvatarURL    string
	Content      string
	ImageURL     string
	LikeCount    int
	CommentCount int
	CreatedAt    time.Time
}
