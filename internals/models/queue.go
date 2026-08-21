package models 

import "time"

type QueueStatus string

const (
	QueueOpen  QueueStatus = "open"
	QueueClosed QueueStatus = "closed"
)

type Queue struct {
	ID 		int
	Name 	string
	CurrentToken int
	AverageWaitMin int
	Status 	QueueStatus
	CreatedAt 	time.Time
}