package models

import "time"

type Reminder struct {
	ID           string    `json:"id"`
	ChatID       int64     `json:"chat_id"`
	Title        string    `json:"title"`
	CreatedAt    time.Time `json:"created_at"`
	ResponseTime time.Time `json:"response_time"`
}
