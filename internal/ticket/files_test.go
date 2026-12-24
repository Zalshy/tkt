package ticket

import (
	"slices"
	"testing"

	"github.com/zalshy/tkt/internal/models"
)

func TestFileOverlaps(t *testing.T) {
	tests := []struct {
		name, mine, other, status string
		want                      []string
	}{
		{name: "equal", mine: "Files: a/b.go", other: "Files: x, a/b.go", want: []string{"#2 (a/b.go)"}},
		{name: "contains", mine: "Files: internal", other: "Files: internal/api", want: []string{"#2 (internal)"}},
		{name: "inside", mine: "Files: internal/api/x.go", other: "Files: internal/api", want: []string{"#2 (internal/api/x.go)"}},
		{name: "whole parts only", mine: "Files: internal/api", other: "Files: internal/apiv2"},
		{name: "longer file name", mine: "Files: cmd/log.go.bak", other: "Files: cmd/log.go"},
		{name: "longer directory name", mine: "Files: internal/abc", other: "Files: internal/ab"},
		{name: "file in the directory", mine: "Files: internal/ab", other: "Files: internal/ab/x.go", want: []string{"#2 (internal/ab)"}},
		{name: "cleaned", mine: "text\r\nFiles: `./cmd/`\r\n", other: "Files: y\nFiles: cmd", want: []string{"#2 (cmd)"}},
		{name: "other lines", mine: "files: cmd\n Files: cmd\nTests: cmd", other: "Files: cmd"},
		{name: "not started", mine: "Files: cmd", other: "Files: cmd", status: "TODO"},
		{name: "verified", mine: "Files: cmd", other: "Files: cmd", status: "VERIFIED"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, db := setupDB(t)
			actor := &models.Session{Name: "s"}
			var tickets []*models.Ticket
			for _, d := range []string{tc.mine, tc.other} {
				tk, err := Create("t", d, "standard", actor, db, "", 0)
				if err != nil {
					t.Fatal(err)
				}
				tickets = append(tickets, tk)
			}
			if tc.status == "" {
				tc.status = "IN_PROGRESS"
			}
			if _, err := db.Exec(`UPDATE tickets SET status = ? WHERE id = ?`, tc.status, tickets[1].ID); err != nil {
				t.Fatal(err)
			}
			got, err := FileOverlaps(tickets[0], db)
			if err != nil || !slices.Equal(got, tc.want) {
				t.Fatalf("FileOverlaps = %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}
