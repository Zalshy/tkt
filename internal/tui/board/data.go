// Package board loads and shows what `tkt board`, `tkt lanes` and
// `tkt timeline` display.
package board

import (
	"cmp"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zalshy/tkt/internal/models"
)

// Data is everything the board shows.
type Data struct {
	Architects  []Architect // active sessions, oldest first
	Queue       []Ticket    // TODO, critical first
	Work        []Ticket    // PLANNING and IN_PROGRESS, by ID
	Review      []Ticket    // DONE, by ID
	Verified    []Ticket    // newest first
	Log         []Event     // the last three, newest first
	TokensToday int64
	Names       []string // every name in the ticket history, by first appearance; may repeat
}

// Architect is an active session with base role architect.
type Architect struct {
	Name       string
	Tickets    int // not yet verified
	ToReview   int
	Tokens     int64
	LastActive time.Time
}

// Ticket is one ticket on the board.
type Ticket struct {
	ID                int64
	Title             string
	Tier              string
	Status            models.Status
	Architect         string
	Implementer       string // empty when no implementer has moved the ticket
	ImplementerTokens int64  // the implementer's total over all its tickets
	InStep            time.Duration
	InWork            time.Duration
	InReview          time.Duration
	VerifiedBy        string
	Steps             []Step // oldest first; the running one ends when loaded
	Comment           string // the implementer's latest of the current work period
	CommentAge        time.Duration
	SentBack          int     // times sent back by review
	BlockedBy         []int64 // dependencies that are not verified
}

// Step is the time a ticket spent planning, in work or in review.
type Step struct {
	State      models.Status
	Start, End time.Time
}

// Event is the creation of a ticket or one of its transitions.
type Event struct {
	At       time.Time
	Session  string
	TicketID int64
	Title    string
	From     models.Status // empty for a created ticket
	To       models.Status
}

// ticket is a Ticket with what is only needed while loading.
type ticket struct {
	Ticket
	since     time.Time // when the current step began
	commented time.Time
	moved     bool
}

func (t *ticket) spend(state models.Status, from, to time.Time) {
	switch state {
	case models.StatusPlanning, models.StatusInProgress:
		t.InWork += to.Sub(from)
	case models.StatusDone:
		t.InReview += to.Sub(from)
	default:
		return
	}
	t.Steps = append(t.Steps, Step{state, from, to})
}

// Load reads the board from db, with all durations measured up to now.
func Load(db *sql.DB, now time.Time) (Data, error) {
	var d Data
	var tickets []*ticket
	byID := map[int64]*ticket{}

	err := query(db, `
		SELECT id, title, tier, status, created_by, created_at FROM tickets
		WHERE deleted_at IS NULL AND status NOT IN ('CANCELED', 'ARCHIVED')
		ORDER BY id`, func(scan func(...any) error) error {
		t := &ticket{}
		if err := scan(&t.ID, &t.Title, &t.Tier, &t.Status, &t.Architect, &t.since); err != nil {
			return err
		}
		tickets = append(tickets, t)
		byID[t.ID] = t
		return nil
	})
	if err != nil {
		return Data{}, fmt.Errorf("board.Load: tickets: %w", err)
	}

	// Ended sessions get deleted, and their role with them: a move to DONE by a
	// session with no row is taken to be the implementer's.
	err = query(db, `
		SELECT l.ticket_id, l.session_name, l.kind, l.body,
			COALESCE(l.from_state, ''), COALESCE(l.to_state, ''), l.created_at,
			CASE WHEN s.name IS NULL AND l.to_state = 'DONE' THEN 'implementer' ELSE COALESCE(r.base_role, '') END
		FROM ticket_log l
		LEFT JOIN sessions s ON s.name = l.session_name
		LEFT JOIN roles r ON r.name = s.role
		WHERE l.kind IN ('transition', 'message') AND l.deleted_at IS NULL
		ORDER BY l.created_at, l.id`, func(scan func(...any) error) error {
		var id int64
		var by, kind, body, base string
		var from, to models.Status
		var at time.Time
		if err := scan(&id, &by, &kind, &body, &from, &to, &at, &base); err != nil {
			return err
		}
		t := byID[id]
		if t == nil {
			return nil
		}
		if kind == "message" {
			if models.Role(base) == models.RoleImplementer {
				t.Comment, t.commented = strings.Join(strings.Fields(body), " "), at
			}
			return nil
		}
		// A transition begins a new work period.
		t.Comment = ""
		if from == models.StatusDone && to == models.StatusInProgress {
			t.SentBack++
		}
		if name, ok := strings.CutPrefix(body, "started by "); ok && !t.moved {
			t.Architect = name
		}
		if models.Role(base) == models.RoleImplementer {
			t.Implementer = by
		}
		if to == models.StatusVerified {
			t.VerifiedBy = by
		}
		t.spend(from, t.since, at)
		t.since, t.moved = at, true
		return nil
	})
	if err != nil {
		return Data{}, fmt.Errorf("board.Load: transitions: %w", err)
	}

	architectTokens, implementerTokens := map[string]int64{}, map[string]int64{}
	year, month, day := now.Date()
	err = query(db, `
		SELECT ticket_id, tokens, COALESCE(done_for, 'implementer'), created_at FROM ticket_usage
		WHERE deleted_at IS NULL`, func(scan func(...any) error) error {
		var id, tokens int64
		var doneFor models.Role
		var at time.Time
		if err := scan(&id, &tokens, &doneFor, &at); err != nil {
			return err
		}
		t := byID[id]
		if t == nil {
			return nil
		}
		if y, m, dd := at.In(now.Location()).Date(); y == year && m == month && dd == day {
			d.TokensToday += tokens
		}
		if doneFor == models.RoleArchitect {
			architectTokens[t.Architect] += tokens
		} else if t.Implementer != "" {
			implementerTokens[t.Implementer] += tokens
		}
		return nil
	})
	if err != nil {
		return Data{}, fmt.Errorf("board.Load: usage: %w", err)
	}

	// Every row, deleted ones too: the list must only grow at its end, and
	// sessions are purged. "started by X" is the only trace some X leave.
	err = query(db, `
		SELECT name, body FROM (
			SELECT created_at, 0 AS source, id, created_by AS name, '' AS body FROM tickets
			UNION ALL
			SELECT created_at, 1, id, session_name, CASE kind WHEN 'transition' THEN body ELSE '' END FROM ticket_log
		) ORDER BY created_at, source, id`, func(scan func(...any) error) error {
		var name, body string
		if err := scan(&name, &body); err != nil {
			return err
		}
		if by, ok := strings.CutPrefix(body, "started by "); ok {
			d.Names = append(d.Names, by)
		}
		d.Names = append(d.Names, name)
		return nil
	})
	if err != nil {
		return Data{}, fmt.Errorf("board.Load: names: %w", err)
	}

	err = query(db, `
		SELECT td.ticket_id, td.depends_on FROM ticket_dependencies td
		JOIN tickets dep ON dep.id = td.depends_on
		WHERE dep.status NOT IN ('VERIFIED', 'CANCELED', 'ARCHIVED') AND dep.deleted_at IS NULL
		ORDER BY td.depends_on`, func(scan func(...any) error) error {
		var id, on int64
		if err := scan(&id, &on); err != nil {
			return err
		}
		if t := byID[id]; t != nil {
			t.BlockedBy = append(t.BlockedBy, on)
		}
		return nil
	})
	if err != nil {
		return Data{}, fmt.Errorf("board.Load: dependencies: %w", err)
	}

	// Sorted before the split, so that Verified comes out newest first.
	slices.SortStableFunc(tickets, func(a, b *ticket) int { return b.since.Compare(a.since) })
	for _, t := range tickets {
		t.InStep = now.Sub(t.since)
		if t.Comment != "" {
			t.CommentAge = now.Sub(t.commented)
		}
		t.spend(t.Status, t.since, now)
		t.ImplementerTokens = implementerTokens[t.Implementer]
		switch t.Status {
		case models.StatusTodo:
			d.Queue = append(d.Queue, t.Ticket)
		case models.StatusPlanning, models.StatusInProgress:
			d.Work = append(d.Work, t.Ticket)
		case models.StatusDone:
			d.Review = append(d.Review, t.Ticket)
		case models.StatusVerified:
			d.Verified = append(d.Verified, t.Ticket)
		}
	}
	byTicketID := func(a, b Ticket) int { return cmp.Compare(a.ID, b.ID) }
	slices.SortFunc(d.Work, byTicketID)
	slices.SortFunc(d.Review, byTicketID)
	rank := map[string]int{"critical": 0, "standard": 1, "low": 2}
	slices.SortFunc(d.Queue, func(a, b Ticket) int {
		return cmp.Or(cmp.Compare(rank[a.Tier], rank[b.Tier]), byTicketID(a, b))
	})

	err = query(db, `
		SELECT s.name, s.last_active FROM sessions s
		JOIN roles r ON r.name = s.role
		WHERE r.base_role = 'architect' AND s.expired_at IS NULL
		ORDER BY s.created_at, s.name`, func(scan func(...any) error) error {
		var a Architect
		if err := scan(&a.Name, &a.LastActive); err != nil {
			return err
		}
		a.Tokens = architectTokens[a.Name]
		for _, t := range tickets {
			if t.Architect != a.Name || t.Status == models.StatusVerified {
				continue
			}
			a.Tickets++
			if t.Status == models.StatusDone {
				a.ToReview++
			}
		}
		d.Architects = append(d.Architects, a)
		return nil
	})
	if err != nil {
		return Data{}, fmt.Errorf("board.Load: architects: %w", err)
	}

	err = query(db, `
		SELECT l.created_at, l.session_name, l.ticket_id, t.title, l.from_state, l.to_state
		FROM ticket_log l JOIN tickets t ON t.id = l.ticket_id
		WHERE l.kind = 'transition' AND l.deleted_at IS NULL

		UNION ALL

		SELECT created_at, created_by, id, title, '', 'TODO'
		FROM tickets
		WHERE deleted_at IS NULL

		ORDER BY 1 DESC
		LIMIT 3`, func(scan func(...any) error) error {
		var e Event
		if err := scan(&e.At, &e.Session, &e.TicketID, &e.Title, &e.From, &e.To); err != nil {
			return err
		}
		d.Log = append(d.Log, e)
		return nil
	})
	if err != nil {
		return Data{}, fmt.Errorf("board.Load: log: %w", err)
	}
	return d, nil
}

// query calls row once for each row of q.
func query(db *sql.DB, q string, row func(scan func(...any) error) error) error {
	rows, err := db.Query(q)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := row(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}
