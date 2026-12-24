package ticket

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/zalshy/tkt/internal/models"
)

// FileOverlaps lists the other tickets in PLANNING, IN_PROGRESS or DONE whose
// Files: lines share a path with t, each as "#3 (path)".
func FileOverlaps(t *models.Ticket, db *sql.DB) ([]string, error) {
	mine := filePaths(t.Description)
	rows, err := db.Query(
		`SELECT id, description FROM tickets
		 WHERE id != ? AND status IN ('PLANNING', 'IN_PROGRESS', 'DONE') AND deleted_at IS NULL
		 ORDER BY id`, t.ID)
	if err != nil {
		return nil, fmt.Errorf("ticket.FileOverlaps: %w", err)
	}
	defer rows.Close()

	var overlaps []string
	for rows.Next() {
		var id int64
		var description string
		if err := rows.Scan(&id, &description); err != nil {
			return nil, fmt.Errorf("ticket.FileOverlaps: scan: %w", err)
		}
		if path, ok := sharedPath(mine, filePaths(description)); ok {
			overlaps = append(overlaps, fmt.Sprintf("#%d (%s)", id, path))
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ticket.FileOverlaps: %w", err)
	}
	return overlaps, nil
}

func filePaths(description string) []string {
	var paths []string
	for line := range strings.Lines(description) {
		list, ok := strings.CutPrefix(line, "Files:")
		if !ok {
			continue
		}
		for p := range strings.SplitSeq(list, ",") {
			p = strings.Trim(strings.TrimSpace(p), "`")
			p = strings.TrimRight(strings.TrimPrefix(p, "./"), "/")
			if p != "" {
				paths = append(paths, p)
			}
		}
	}
	return paths
}

// sharedPath returns the first path of a that equals, contains or lies inside one of b.
func sharedPath(a, b []string) (string, bool) {
	for _, x := range a {
		for _, y := range b {
			// The added slash makes only whole path parts match.
			if strings.HasPrefix(x+"/", y+"/") || strings.HasPrefix(y+"/", x+"/") {
				return x, true
			}
		}
	}
	return "", false
}
