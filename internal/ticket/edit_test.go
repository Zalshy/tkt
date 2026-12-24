package ticket

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strconv"
	"strings"
	"testing"

	"github.com/zalshy/tkt/internal/project"
)

// beginHook connects like the real driver and runs before at the start of every transaction.
type beginHook struct {
	drv    driver.Driver
	path   string
	before func()
}

func (h beginHook) Connect(context.Context) (driver.Conn, error) {
	c, err := h.drv.Open(h.path)
	return hookedConn{c, h.before}, err
}

func (h beginHook) Driver() driver.Driver { return h.drv }

type hookedConn struct {
	driver.Conn
	before func()
}

func (c hookedConn) Begin() (driver.Tx, error) {
	c.before()
	return c.Conn.Begin() //nolint:staticcheck
}

// Edit reads the ticket, then opens its transaction: starting the ticket at that
// point makes the race certain.
func TestEdit_StartedMeanwhile(t *testing.T) {
	root, db := setupDB(t)
	tk, err := Create("before", "", "standard", makeActor(), db, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	racing := sql.OpenDB(beginHook{db.Driver(), project.DBPath(root), func() {
		setStatus(t, db, tk.ID, "PLANNING")
	}})
	defer racing.Close()

	title := "after"
	_, _, err = Edit(strconv.FormatInt(tk.ID, 10), &title, nil, makeActor(), racing)
	if err == nil || !strings.Contains(err.Error(), "no longer TODO") {
		t.Errorf("Edit error = %v, want \"no longer TODO\"", err)
	}
	var got string
	var entries int
	if err := db.QueryRow(`SELECT title, (SELECT COUNT(*) FROM ticket_log) FROM tickets WHERE id = ?`, tk.ID).Scan(&got, &entries); err != nil {
		t.Fatal(err)
	}
	if got != "before" || entries != 0 {
		t.Errorf("title = %q, log entries = %d, want the ticket untouched", got, entries)
	}
}
