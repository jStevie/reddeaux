package models

import "time"

type Post struct {
	ID                string      `json:"id"`
	CommunityID       string      `json:"communityId"`
	CommunitySlug     string      `json:"communitySlug"`
	CommunityName     string      `json:"communityName"`
	AuthorID          string      `json:"authorId"`
	AuthorUsername    string      `json:"authorUsername"`
	AuthorDisplayName string      `json:"authorDisplayName"`
	PostType          string      `json:"postType"`
	Title             string      `json:"title"`
	Body              string      `json:"body"`
	LinkURL           string      `json:"linkUrl,omitempty"`
	OGTitle           string      `json:"ogTitle,omitempty"`
	OGDescription     string      `json:"ogDescription,omitempty"`
	OGImageURL        string      `json:"ogImageUrl,omitempty"`
	FlairID           string      `json:"flairId,omitempty"`
	FlairLabel        string      `json:"flairLabel,omitempty"`
	FlairColor        string      `json:"flairColor,omitempty"`
	Score             int         `json:"score"`
	Upvotes           int         `json:"upvotes"`
	Downvotes         int         `json:"downvotes"`
	ViewerVote        int         `json:"viewerVote"`
	CommentCount      int         `json:"commentCount"`
	Media             []PostMedia `json:"media"`
	IsPinned          bool        `json:"isPinned"`
	IsLocked          bool        `json:"isLocked"`
	CreatedAt         time.Time   `json:"createdAt"`
	UpdatedAt         time.Time   `json:"updatedAt"`
}

type PostMedia struct {
	ID          string `json:"id"`
	StorageKey  string `json:"storageKey"`
	URL         string `json:"url"`
	ContentType string `json:"contentType"`
	Position    int    `json:"position"`
}

type CreatePostRequest struct {
	CommunitySlug string      `json:"communitySlug"`
	PostType      string      `json:"postType"`
	Title         string      `json:"title"`
	Body          string      `json:"body"`
	LinkURL       string      `json:"linkUrl"`
	FlairID       string      `json:"flairId"`
	Media         []PostMedia `json:"media"`
}

type VoteRequest struct {
	Direction int `json:"direction"`
}

type PostListFilter struct {
	Community string
	Sort      string
	TimeRange string
	Limit     int
	ViewerID  string
}
