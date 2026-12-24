package state

import (
	"errors"
	"testing"

	"github.com/zalshy/tkt/internal/models"
)

// helper builds a session with a given ID and role.
// For built-in roles (architect, implementer), EffectiveRole equals Role.
func sess(id string, role models.Role) *models.Session {
	return &models.Session{ID: id, Name: id, Role: role, EffectiveRole: role}
}

func TestValidateTransition_AllValid(t *testing.T) {
	arch := sess("arch-alice-1111", models.RoleArchitect)
	impl := sess("impl-bob-2222", models.RoleImplementer)
	// submitter is always a different session from the actor.
	otherArch := sess("arch-carol-3333", models.RoleArchitect)
	otherImpl := sess("impl-dave-4444", models.RoleImplementer)

	tests := []struct {
		from      models.Status
		to        models.Status
		actor     *models.Session
		submitter *models.Session
	}{
		{models.StatusTodo, models.StatusPlanning, arch, otherImpl},
		{models.StatusTodo, models.StatusPlanning, impl, otherArch},
		{models.StatusTodo, models.StatusCanceled, arch, otherImpl},
		{models.StatusTodo, models.StatusCanceled, impl, otherArch},
		{models.StatusPlanning, models.StatusInProgress, arch, otherImpl}, // arch, different session
		{models.StatusPlanning, models.StatusCanceled, arch, otherImpl},
		{models.StatusPlanning, models.StatusCanceled, impl, otherArch},
		{models.StatusInProgress, models.StatusDone, impl, otherArch},
		{models.StatusInProgress, models.StatusCanceled, arch, otherImpl},
		{models.StatusInProgress, models.StatusCanceled, impl, otherArch},
		{models.StatusDone, models.StatusVerified, arch, otherImpl}, // arch, different session
		{models.StatusDone, models.StatusInProgress, arch, otherImpl},
		{models.StatusCanceled, models.StatusTodo, arch, otherImpl},
		{models.StatusCanceled, models.StatusTodo, impl, otherArch},
	}

	for _, tt := range tests {
		err := ValidateTransition(tt.from, tt.to, "standard", tt.actor, tt.submitter, false)
		if err != nil {
			t.Errorf("ValidateTransition(%s→%s, role=%s) unexpected error: %v",
				tt.from, tt.to, tt.actor.Role, err)
		}
	}
}

func TestValidateTransition_InvalidPair(t *testing.T) {
	actor := sess("arch-alice-1111", models.RoleArchitect)
	err := ValidateTransition(models.StatusTodo, models.StatusDone, "standard", actor, nil, false)
	if err == nil {
		t.Fatal("expected error for invalid TODO→DONE transition, got nil")
	}
}

func TestValidateTransition_RoleViolation(t *testing.T) {
	// IN_PROGRESS → DONE requires implementer; supply architect.
	arch := sess("arch-alice-1111", models.RoleArchitect)
	impl := sess("impl-bob-2222", models.RoleImplementer)

	// Without force: hard error.
	err := ValidateTransition(models.StatusInProgress, models.StatusDone, "standard", arch, impl, false)
	if err == nil {
		t.Fatal("expected role violation error, got nil")
	}
	// Must not be a ForceWarning.
	var fw *ForceWarning
	if errors.As(err, &fw) {
		t.Fatalf("expected hard error, got ForceWarning: %v", err)
	}

	// With force: ForceWarning, not a hard error.
	err = ValidateTransition(models.StatusInProgress, models.StatusDone, "standard", arch, impl, true)
	if err == nil {
		t.Fatal("expected ForceWarning, got nil")
	}
	if !errors.As(err, &fw) {
		t.Fatalf("expected ForceWarning, got %T: %v", err, err)
	}
}

func TestValidateTransition_IsolationViolation(t *testing.T) {
	// DONE → VERIFIED requires different session; supply same ID.
	arch := sess("arch-alice-1111", models.RoleArchitect)
	sameSession := sess("arch-alice-1111", models.RoleArchitect) // same ID

	// Without force: hard error.
	err := ValidateTransition(models.StatusDone, models.StatusVerified, "standard", arch, sameSession, false)
	if err == nil {
		t.Fatal("expected isolation violation error, got nil")
	}
	var fw *ForceWarning
	if errors.As(err, &fw) {
		t.Fatalf("expected hard error, got ForceWarning: %v", err)
	}

	// With force: ForceWarning.
	err = ValidateTransition(models.StatusDone, models.StatusVerified, "standard", arch, sameSession, true)
	if err == nil {
		t.Fatal("expected ForceWarning, got nil")
	}
	if !errors.As(err, &fw) {
		t.Fatalf("expected ForceWarning, got %T: %v", err, err)
	}
}

func TestValidateTransition_OrchestratorBypass(t *testing.T) {
	orch := sess("orch-main-0001", models.RoleOrchestrator)
	same := sess("orch-main-0001", models.RoleOrchestrator) // same name — isolation would normally block

	tests := []struct {
		name      string
		from      models.Status
		to        models.Status
		actor     *models.Session
		submitter *models.Session
		wantErr   bool
	}{
		{
			name:      "orchestrator PLANNING→IN_PROGRESS (normally architect-only)",
			from:      models.StatusPlanning,
			to:        models.StatusInProgress,
			actor:     orch,
			submitter: same,
			wantErr:   true,
		},
		{
			name:      "orchestrator IN_PROGRESS→DONE (normally implementer-only)",
			from:      models.StatusInProgress,
			to:        models.StatusDone,
			actor:     orch,
			submitter: same,
			wantErr:   true,
		},
		{
			name:      "orchestrator DONE→VERIFIED same session (isolation bypass)",
			from:      models.StatusDone,
			to:        models.StatusVerified,
			actor:     orch,
			submitter: same,
			wantErr:   true,
		},
		{
			name:      "orchestrator invalid edge TODO→VERIFIED still errors",
			from:      models.StatusTodo,
			to:        models.StatusVerified,
			actor:     orch,
			submitter: nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTransition(tt.from, tt.to, "standard", tt.actor, tt.submitter, false)
			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestNextState_AllForwardPaths(t *testing.T) {
	tests := []struct {
		from models.Status
		tier string
		want models.Status
	}{
		{models.StatusTodo, "critical", models.StatusPlanning},
		{models.StatusTodo, "standard", models.StatusInProgress},
		{models.StatusTodo, "low", models.StatusInProgress},
		{models.StatusTodo, "", models.StatusInProgress},
		{models.StatusPlanning, "standard", models.StatusInProgress},
		{models.StatusInProgress, "critical", models.StatusDone},
		{models.StatusDone, "critical", models.StatusVerified},
	}
	for _, tt := range tests {
		got, err := NextState(tt.from, tt.tier)
		if err != nil {
			t.Errorf("NextState(%s, %q) unexpected error: %v", tt.from, tt.tier, err)
			continue
		}
		if got != tt.want {
			t.Errorf("NextState(%s, %q) = %s, want %s", tt.from, tt.tier, got, tt.want)
		}
	}
}

func TestValidateTransition_TodoToInProgressByTier(t *testing.T) {
	impl := sess("impl-bob-2222", models.RoleImplementer)
	for _, tt := range []struct {
		tier    string
		force   bool
		refused bool
		forced  bool
	}{
		{tier: "standard"},
		{tier: "low"},
		{tier: ""},
		{tier: "critical", refused: true},
		{tier: "critical", force: true, forced: true},
	} {
		err := ValidateTransition(models.StatusTodo, models.StatusInProgress, tt.tier, impl, impl, tt.force)
		var warn *ForceWarning
		if errors.As(err, &warn) != tt.forced || (err != nil && !tt.forced) != tt.refused {
			t.Errorf("tier %q, force %t: got %v", tt.tier, tt.force, err)
		}
	}
}

func TestNextState_TerminalStates(t *testing.T) {
	for _, s := range []models.Status{models.StatusVerified, models.StatusCanceled} {
		_, err := NextState(s, "standard")
		if err == nil {
			t.Errorf("NextState(%s) expected error, got nil", s)
		}
	}
}
