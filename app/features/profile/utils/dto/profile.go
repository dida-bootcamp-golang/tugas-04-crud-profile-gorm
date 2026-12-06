package dto

import "time"

type ProfileRequest struct {
	Name    string `json:"name" binding:"required,min=3,max=255"`
	Email   string `json:"email" binding:"required,email"`
	Phone   string `json:"phone" binding:"omitempty,numeric,min=10,max=15"`
	Address string `json:"address"`
	Gender  string `json:"gender" binding:"required,oneof=L P"`
}

type ProfileResponse struct {
	Id        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	Gender    string    `json:"gender"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
