package models

import "time"

type Comment struct {
	ID                string    `json:"id"`
	PostID            string    `json:"postId"`
	AuthorID          string    `json:"authorId"`
	AuthorUsername    string    `json:"authorUsername"`
	AuthorDisplayName string    `json:"authorDisplayName"`
	ParentID          string    `json:"parentId,omitempty"`
	Body              string    `json:"body"`
	Score             int       `json:"score"`
	Upvotes           int       `json:"upvotes"`
	Downvotes         int       `json:"downvotes"`
	ViewerVote        int       `json:"viewerVote"`
	Depth             int       `json:"depth"`
	IsRemoved         bool      `json:"isRemoved"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
	Children          []Comment `json:"children"`
}

type CreateCommentRequest struct {
	ParentID string `json:"parentId"`
	Body     string `json:"body"`
}

type SearchResult struct {
	Type          string `json:"type"`
	ID            string `json:"id"`
	Title         string `json:"title"`
	Subtitle      string `json:"subtitle"`
	URL           string `json:"url"`
	CommunitySlug string `json:"communitySlug,omitempty"`
}
