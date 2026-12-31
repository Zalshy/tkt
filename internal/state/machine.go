package state

import (
	"errors"
	"fmt"
	"strings"

	"github.com/zalshy/tkt/internal/models"
)

// Transition defines a valid state machine edge.
// AllowedRoles == nil (or empty) means any role is permitted.
// RequiresDifferentSession == true means the acting session must differ from
// the session that submitted the ticket to its current state.
type Transition struct {
	From                     models.Status
	To                       models.Status
	AllowedRoles             []models.Role // nil/empty = any role
	RequiresDifferentSession bool
}

// transitions is the authoritative state machine table (§5).
// "any role" entries use nil for AllowedRoles — NOT an explicit list of current roles,
// so that adding a third role in the future does not silently break these entries.
var transitions = []Transition{
	{models.StatusTodo, models.StatusPlanning, nil, false},
	{models.StatusTodo, models.StatusInProgress, nil, false},
	{models.StatusTodo, models.StatusCanceled, nil, false},
	{models.StatusPlanning, models.StatusInProgress, []models.Role{models.RoleArchitect}, true},
	{models.StatusPlanning, models.StatusCanceled, nil, false},
	{models.StatusInProgress, models.StatusDone, []models.Role{models.RoleImplementer}, false},
	{models.StatusInProgress, models.StatusCanceled, nil, false},
	{models.StatusDone, models.StatusVerified, []models.Role{models.RoleArchitect}, true},
	{models.StatusDone, models.StatusInProgress, []models.Role{models.RoleArchitect}, false},
	{models.StatusVerified, models.StatusArchived, nil, false},
	{models.StatusCanceled, models.StatusTodo, nil, false},
	{models.StatusCanceled, models.StatusArchived, nil, false},
}

// ForceWarning is returned (instead of a hard error) when force==true and one or more
// validation rules would otherwise block the transition. Callers use errors.As to
// distinguish it from a hard error.
type ForceWarning struct {
	Message string
}

func (w *ForceWarning) Error() string { return w.Message }

// containsRole reports whether r appears in roles.
func containsRole(roles []models.Role, r models.Role) bool {
	for _, role := range roles {
		if role == r {
			return true
		}
	}
	return false
}

// ValidateTransition checks whether the actor may move a ticket from → to.
// tier is the ticket's tier; "critical" tickets may not skip PLANNING.
// submitter is the session that last advanced the ticket (used for isolation checks).
// When force is true, rule violations become a *ForceWarning instead of a hard error.
func ValidateTransition(
	from, to models.Status,
	tier string,
	actor *models.Session,
	submitter *models.Session,
	force bool,
) error {
	// Step 1: find a matching transition.
	var found *Transition
	for i := range transitions {
		if transitions[i].From == from && transitions[i].To == to {
			found = &transitions[i]
			break
		}
	}
	if found == nil {
		return fmt.Errorf("invalid transition %s → %s", from, to)
	}

	// Step 2: collect violations.
	var violations []string

	// Role check — skipped when AllowedRoles is nil/empty (any role).
	if len(found.AllowedRoles) > 0 && !containsRole(found.AllowedRoles, actor.EffectiveRole) {
		roleStrs := make([]string, len(found.AllowedRoles))
		for i, r := range found.AllowedRoles {
			roleStrs[i] = string(r)
		}
		allowedStr := strings.Join(roleStrs, "/")
		violations = append(violations, fmt.Sprintf(
			"transition %s → %s requires role '%s', session %s has role '%s' (effective: '%s')",
			from, to, allowedStr, actor.Name, actor.Role, actor.EffectiveRole,
		))
	}

	// Isolation check.
	if found.RequiresDifferentSession {
		if submitter == nil {
			violations = append(violations, fmt.Sprintf(
				"transition %s → %s requires a different session than the one that submitted (Submitted by: unknown, cannot verify)",
				from, to,
			))
		} else if actor.Name == submitter.Name {
			violations = append(violations, fmt.Sprintf(
				"transition %s → %s requires a different session than the one that submitted (Submitted by: %s, you)",
				from, to, submitter.Name,
			))
		}
	}

	if from == models.StatusTodo && to == models.StatusInProgress && tier == tierCritical {
		violations = append(violations, "tier 'critical' needs an approved plan: advance it to PLANNING first")
	}

	// Step 3: return.
	if len(violations) == 0 {
		return nil
	}
	if force {
		return &ForceWarning{Message: strings.Join(violations, "\n")}
	}
	return errors.New(strings.Join(violations, "; "))
}

const tierCritical = "critical"

// NextState returns the natural forward next state for a ticket of this tier in from.
// For states with a forward path, the forward direction is returned.
// Returns an error for terminal states (VERIFIED, CANCELED) that have no natural next.
func NextState(from models.Status, tier string) (models.Status, error) {
	switch from {
	case models.StatusTodo:
		if tier == tierCritical {
			return models.StatusPlanning, nil
		}
		return models.StatusInProgress, nil
	case models.StatusPlanning:
		return models.StatusInProgress, nil
	case models.StatusInProgress:
		return models.StatusDone, nil
	case models.StatusDone:
		return models.StatusVerified, nil
	case models.StatusVerified:
		return models.StatusVerified, fmt.Errorf("no natural next state for %s", from)
	case models.StatusCanceled:
		return models.StatusCanceled, fmt.Errorf("no natural next state for %s", from)
	case models.StatusArchived:
		return models.StatusArchived, fmt.Errorf("no natural next state for %s", from)
	default:
		return models.StatusTodo, fmt.Errorf("unknown status: %s", from)
	}
}
