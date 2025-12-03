package models

import "time"

type Event struct {
	ID      uint64    `json:"id"`
	UserID  uint64    `json:"user_id"`
	Date    string    `json:"date"`
	Text    string    `json:"event"`
	Created time.Time `json:"created,omitempty"`
	Updated time.Time `json:"updated,omitempty"`
}
