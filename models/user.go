package models

import "time"

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	// CreateUsername string    `json:"create_username"`
	// UpdateUserID   *int      `json:"update_user_id"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type UserResponseReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
