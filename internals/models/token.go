package models

import "time"

type TokenStatus string

const (
	TokenWaiting TokenStatus = "waiting"
	TokenCompleted  TokenStatus = "completed"
)

type Tokens struct {
	ID          int
	TokenNumber int
	QueueID     int
	Status	TokenStatus
	CreatedAt time.Time
}