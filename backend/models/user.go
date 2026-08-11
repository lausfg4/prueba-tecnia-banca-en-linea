package models

import "time"

// User represents the user entity in PostgreSQL
type User struct {
	ID                   string     `json:"id"`
	FullName             string     `json:"full_name"`
	Email                string     `json:"email"`
	PasswordHash         string     `json:"-"`
	TigerBeetleAccountID *string    `json:"tigerbeetle_account_id,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// RegisterRequest defines the expected payload for registration
type RegisterRequest struct {
	FullName string `json:"full_name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginRequest defines the expected payload for login
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse defines the payload returned upon successful auth
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
