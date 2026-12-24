package models

import "time"

// UsageEntry maps to the ticket_usage table.
type UsageEntry struct {
	ID          int64
	TicketID    int64
	SessionName string
	Tokens      int
	Tools       int
	DurationMs  int
	Agent       string
	Label       string
	Model       string // empty when not known
	Turns       *int   // nil when not known, as are Input and Output
	Input       *int
	Output      *int
	DoneFor     string // "implementer" or "architect"
	CreatedAt   time.Time
	DeletedAt   *time.Time
}
