package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/zalshy/tkt/internal/ticket"
)

// parseIDs splits a raw comma-separated ID string into a deduplicated,
// ordered slice of trimmed ID strings.
// Returns error if any segment is empty after trimming (e.g. "33,,34").
// idError names the ticket an error is about, unless the message already does.
func idError(id string, err error) string {
	if errors.Is(err, ticket.ErrNotFound) {
		return err.Error()
	}
	return "#" + strings.TrimPrefix(id, "#") + ": " + err.Error()
}

func parseIDs(raw string) ([]string, error) {
	segments := strings.Split(raw, ",")
	seen := make(map[string]bool, len(segments))
	result := make([]string, 0, len(segments))
	for _, s := range segments {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			return nil, fmt.Errorf("empty ticket id in %q", raw)
		}
		if !seen[trimmed] {
			seen[trimmed] = true
			result = append(result, trimmed)
		}
	}
	return result, nil
}
