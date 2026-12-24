package cmd

import (
	"fmt"

	"github.com/zalshy/tkt/internal/models"
)

// requireArchitect refuses sessions whose base role is not architect.
func requireArchitect(sess *models.Session, prefix string) error {
	if sess.EffectiveRole != models.RoleArchitect {
		return fmt.Errorf("%s: needs an architect session, %s is %s", prefix, sess.Name, sess.Role)
	}
	return nil
}
