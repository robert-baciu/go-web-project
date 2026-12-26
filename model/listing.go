package model

import "time"

type Listing struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	Condition   string    `json:"condition"`
	CreatedAt   time.Time `json:"created_at"`
	UserID      int       `json:"user_id"`
}
