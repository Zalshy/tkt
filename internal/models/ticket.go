package models

import "time"

// Status represents the state of a ticket in the state machine.
type Status string

const (
	StatusTodo       Status = "TODO"
	StatusPlanning   Status = "PLANNING"
	StatusInProgress Status = "IN_PROGRESS"
	StatusDone       Status = "DONE"
	StatusVerified   Status = "VERIFIED"
	StatusCanceled   Status = "CANCELED"
	StatusArchived   Status = "ARCHIVED"
)

// Closed reports whether no work is left on a ticket in s. A dependency in a closed state blocks nothing.
func (s Status) Closed() bool {
	return s == StatusVerified || s == StatusCanceled || s == StatusArchived
}

// Ticket maps to the tickets table.
type Ticket struct {
	ID             int64
	Title          string
	Description    string
	Status         Status
	Tier           string // "critical", "standard", "low"
	MainType       string
	AttentionLevel int
	CreatedBy      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}
