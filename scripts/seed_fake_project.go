//go:build ignore

// seed_fake_project creates a demo project with invented tickets, sessions and
// token usage, with times relative to now. Run from the repository root:
//
//	go run scripts/seed_fake_project.go <folder>
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/zalshy/tkt/internal/config"
	"github.com/zalshy/tkt/internal/db"
)

const (
	opus = "architect-opus"
	pay  = "architect-pay"
	docs = "architect-docs"
	web  = "architect-web" // its session has ended
)

// ticket holds how many minutes ago each step was reached; 0 means not yet.
type ticket struct {
	id                               int
	title, tier, arch, impl          string
	started, approved, done, checked int
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run scripts/seed_fake_project.go <folder>")
	}
	root := os.Args[1]
	tktDir := filepath.Join(root, ".tkt")
	if _, err := os.Stat(tktDir); err == nil {
		log.Fatalf("%s already has a .tkt", root)
	}
	if err := os.MkdirAll(tktDir, 0o700); err != nil {
		log.Fatal(err)
	}
	database, err := db.Open(root)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
	if err := config.WriteProject(root, &config.ProjectConfig{Name: "demo-shop", CreatedAt: time.Now().UTC().Format(time.RFC3339)}); err != nil {
		log.Fatal(err)
	}
	seed(database)
	fmt.Println("created demo project in", root)
}

func seed(database *sql.DB) {
	exec := func(q string, args ...any) {
		if _, err := database.Exec(q, args...); err != nil {
			log.Fatal(err)
		}
	}
	ago := func(minutes int) string { return fmt.Sprintf("-%d minutes", minutes) }

	// session adds a session; idle is the minutes since it was last active.
	session := func(name, role string, age, idle int) {
		exec(`INSERT OR IGNORE INTO sessions (id, role, name, created_at, last_active)
			VALUES (?, ?, ?, datetime('now', ?), datetime('now', ?))`, "demo-"+name, role, name, ago(age), ago(idle))
	}
	session(opus, "architect", 600, 0)
	session(pay, "architect", 500, 7)
	session(docs, "architect", 400, 42)
	session(web, "architect", 700, 90)
	exec(`UPDATE sessions SET expired_at = datetime('now') WHERE name = ?`, web)

	tickets := []ticket{
		{41, "Pagination for the order list", "standard", opus, "impl-41", 15, 12, 0, 0},
		{42, "Fix session timeout", "standard", opus, "impl-42", 30, 26, 0, 0},
		{48, "Replace the old cart API", "critical", opus, "impl-42", 19, 0, 0, 0},
		{39, "Validate postal codes", "low", opus, "impl-39", 40, 38, 18, 0},
		{37, "Email receipts", "standard", pay, "impl-37", 54, 50, 13, 7},
		{36, "Update tax rates", "standard", opus, "impl-36", 100, 95, 70, 60},
		{35, "Faster start page", "standard", opus, "impl-35", 230, 225, 190, 180},
		{34, "Rename categories", "standard", pay, "impl-34", 350, 345, 310, 300},
		{33, "Fix footer links", "low", pay, "impl-33", 410, 405, 370, 360},
		{51, "Validate coupon codes", "standard", opus, "impl-51", 36, 33, 22, 0},
		{52, "Track parcel delivery", "standard", pay, "impl-52", 34, 31, 21, 0},
		{53, "Cache product images", "standard", opus, "impl-53", 25, 14, 0, 0},
		{46, "Rate limit the login", "critical", pay, "", 0, 0, 0, 0},
		{45, "Export orders as CSV", "standard", web, "", 0, 0, 0, 0},
		{47, "Dark mode for invoices", "standard", web, "", 0, 0, 0, 0},
		{49, "Sort by price", "standard", web, "", 0, 0, 0, 0},
		{50, "Gift cards", "standard", web, "", 0, 0, 0, 0},
	}
	older := []string{
		"Add product search", "Show stock levels", "Save the cart", "Resize product images",
		"Add a wishlist", "Format prices", "Log failed payments", "Add shipping options",
		"Fix the mobile menu", "Send password resets", "Add order history", "Set up the shop",
	}
	for i, title := range older {
		id, at := 32-i, 420+i*60
		tickets = append(tickets, ticket{id, title, "standard", []string{docs, opus, pay}[i%3],
			fmt.Sprintf("impl-%d", id), at + 50, at + 45, at + 10, at})
	}

	for _, t := range tickets {
		status, created := "TODO", 120+t.id
		if t.started > 0 {
			created += t.started
		}
		exec(`INSERT INTO tickets (id, title, tier, created_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, datetime('now', ?), datetime('now', ?))`,
			t.id, t.title, t.tier, t.arch, ago(created), ago(created))
		for _, step := range []struct {
			at           int
			by, to, note string
		}{
			{t.started, t.impl, "PLANNING", "started by " + t.arch},
			{t.approved, t.arch, "IN_PROGRESS", "approved"},
			{t.done, t.impl, "DONE", "finished"},
			{t.checked, t.arch, "VERIFIED", "verified"},
		} {
			if step.at == 0 {
				continue
			}
			session(t.impl, "implementer", t.started, step.at)
			exec(`INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state, created_at)
				VALUES (?, ?, 'transition', ?, ?, ?, datetime('now', ?))`,
				t.id, step.by, step.note, status, step.to, ago(step.at))
			status = step.to
			exec(`UPDATE tickets SET status = ?, updated_at = datetime('now', ?) WHERE id = ?`, status, ago(step.at), t.id)
		}
	}

	// Two tickets were sent back from review.
	for _, b := range []struct {
		ticket int
		by     string
		at     int
	}{{51, opus, 16}, {52, pay, 12}} {
		exec(`INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state, created_at)
			VALUES (?, ?, 'transition', 'sent back', 'DONE', 'IN_PROGRESS', datetime('now', ?))`, b.ticket, b.by, ago(b.at))
		exec(`UPDATE tickets SET status = 'IN_PROGRESS', updated_at = datetime('now', ?) WHERE id = ?`, ago(b.at), b.ticket)
	}

	// What implementers said at milestones; 42, 51 and 53 have nothing to say.
	for _, c := range []struct {
		ticket, age int
		by, body    string
	}{
		{41, 4, "impl-41", "Pages load, adding the tests"},
		{52, 3, "impl-52", "Fixed the date format, rerunning tests"},
	} {
		exec(`INSERT INTO ticket_log (ticket_id, session_name, kind, body, created_at)
			VALUES (?, ?, 'message', ?, datetime('now', ?))`, c.ticket, c.by, c.body, ago(c.age))
	}

	// A queued ticket waits for an open one.
	exec(`INSERT INTO ticket_dependencies (ticket_id, depends_on) VALUES (46, 42)`)

	// Recorded now, so that it counts as today's; one older entry does not.
	for _, u := range []struct {
		ticket, tokens, age int
		by, doneFor         string
	}{
		{41, 110_000, 0, "impl-41", "implementer"},
		{42, 40_000, 0, "impl-42", "implementer"},
		{39, 80_000, 0, "impl-39", "implementer"},
		{37, 150_000, 0, "impl-37", "implementer"},
		{41, 200_000, 0, opus, "architect"},
		{39, 300_000, 0, opus, "architect"},
		{42, 190_000, 0, opus, "architect"},
		{36, 50_000, 30 * 60, opus, "architect"},
		{37, 130_000, 0, pay, "architect"},
		{32, 20_000, 0, docs, "architect"},
	} {
		exec(`INSERT INTO ticket_usage (ticket_id, session_name, tokens, done_for, created_at)
			VALUES (?, ?, ?, ?, datetime('now', ?))`, u.ticket, u.by, u.tokens, u.doneFor, ago(u.age))
	}
}
