package models

import "time"

type Todo struct {
	ID          int       `json:"id" example:"1"`
	Title       string    `json:"title" validate:"required" example:"Alışveriş yap"`
	Explanation string    `json:"explanation" example:"Market listesi hazırla"`
	Status      bool      `json:"status" example:"false"`
	UserID      int       `json:"user_id" example:"1"`
	CreatedAt   time.Time `json:"created_at"`
}

type TodoResponseReq struct {
	Title       string `json:"title" validate:"required" example:"Alışveriş yap"`
	Explanation string `json:"explanation" example:"Market listesi hazırla"`
	Status      bool   `json:"status" example:"false"`
}
