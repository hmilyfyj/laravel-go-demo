package models

import "time"

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

type Task struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title" search:"text,weight=3"`
	Notes       *string    `json:"notes" search:"fulltext"`
	Priority    Priority   `json:"priority" db:",default" search:"filterable"`
	Completed   bool       `json:"completed" db:",default" search:"filterable"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at" search:"filterable,sortable"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Comments []TaskComment `json:"comments,omitzero" model:"has_many"`
}
