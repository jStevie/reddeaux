package models

import "time"

type Community struct {
	ID          string    `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Visibility  string    `json:"visibility"`
	MemberCount int       `json:"memberCount"`
	Joined      bool      `json:"joined"`
	Role        string    `json:"role,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type CreateCommunityRequest struct {
	Slug        string        `json:"slug"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Visibility  string        `json:"visibility"`
	Rules       []RuleRequest `json:"rules"`
}

type CommunityRule struct {
	ID          string `json:"id"`
	CommunityID string `json:"-"`
	Position    int    `json:"position"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type RuleRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Flair struct {
	ID          string `json:"id"`
	CommunityID string `json:"-"`
	Kind        string `json:"kind"`
	Label       string `json:"label"`
	Color       string `json:"color"`
	Position    int    `json:"position"`
}

type CreateFlairRequest struct {
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	Color    string `json:"color"`
	Position int    `json:"position"`
}

type RoutingConfig struct {
	CommunityPrefix string `json:"communityPrefix"`
	UserPrefix      string `json:"userPrefix"`
}
