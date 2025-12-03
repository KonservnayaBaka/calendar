package models

import "errors"

var (
	ErrEventNotFound    = errors.New("event not found")
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidEventData = errors.New("invalid event data")
)
