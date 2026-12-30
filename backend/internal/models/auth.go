package models

import "time"

type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	Roles       []string  `json:"roles"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	User      User      `json:"-"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

type AuthResponse struct {
	User User `json:"user"`
}

type AuthMethodsResponse struct {
	Local        bool   `json:"local"`
	Registration bool   `json:"registration"`
	OIDC         bool   `json:"oidc"`
	OIDCProvider string `json:"oidcProvider,omitempty"`
	GitHub       bool   `json:"github"`
	Ecosystem    bool   `json:"ecosystem"`
}

type EcosystemLoginRequest struct {
	Token string `json:"token"`
}
