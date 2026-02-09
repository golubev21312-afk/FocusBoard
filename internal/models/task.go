package models

import "time"

type Task struct {
	ID               string     `json:"id"`
	ProjectID        string     `json:"project_id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Status           string     `json:"status"`
	Priority         string     `json:"priority"`
	EstimatedMinutes *int       `json:"estimated_minutes"`
	DueDate          *time.Time `json:"due_date"`
	CreatedAt        time.Time  `json:"created_at"`
	CompletedAt      *time.Time `json:"completed_at"`
}

var ValidStatuses = map[string]bool{
	"backlog": true, "todo": true, "in_progress": true,
	"done": true, "cancelled": true,
}

var ValidPriorities = map[string]bool{
	"low": true, "medium": true, "high": true, "critical": true,
}
