package models

import "time"

type CreateReportRequest struct {
	Reason  string `json:"reason"`
	Details string `json:"details"`
}

type Report struct {
	ID               string     `json:"id"`
	CommunityID      string     `json:"communityId"`
	ReporterUsername string     `json:"reporterUsername"`
	TargetType       string     `json:"targetType"`
	TargetID         string     `json:"targetId"`
	PostID           string     `json:"postId"`
	TargetExcerpt    string     `json:"targetExcerpt"`
	Reason           string     `json:"reason"`
	Details          string     `json:"details"`
	Status           string     `json:"status"`
	Resolution       string     `json:"resolution"`
	CreatedAt        time.Time  `json:"createdAt"`
	ResolvedAt       *time.Time `json:"resolvedAt,omitempty"`
}

type ResolveReportRequest struct {
	Action string `json:"action"`
	Note   string `json:"note"`
}

type ModAction struct {
	ID                string    `json:"id"`
	ModeratorUsername string    `json:"moderatorUsername"`
	Action            string    `json:"action"`
	TargetType        string    `json:"targetType"`
	TargetID          string    `json:"targetId"`
	Note              string    `json:"note"`
	CreatedAt         time.Time `json:"createdAt"`
}

type ModerationTarget struct {
	Type        string
	ID          string
	PostID      string
	CommunityID string
	Slug        string
	AuthorID    string
	Excerpt     string
}

type Notification struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Link      string    `json:"link"`
	IsRead    bool      `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
}

type SendMessageRequest struct {
	Recipient string `json:"recipient"`
	Body      string `json:"body"`
}

type DirectMessage struct {
	ID        string    `json:"id"`
	SenderID  string    `json:"senderId"`
	Sender    string    `json:"senderUsername"`
	Body      string    `json:"body"`
	IsRead    bool      `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
}

type Conversation struct {
	PeerID          string    `json:"peerId"`
	PeerUsername    string    `json:"peerUsername"`
	PeerDisplayName string    `json:"peerDisplayName"`
	LastMessage     string    `json:"lastMessage"`
	LastAt          time.Time `json:"lastAt"`
	Unread          int       `json:"unread"`
}
