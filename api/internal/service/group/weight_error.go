package group

import (
	"fmt"
	"strings"

	domaingroup "github.com/pl3lee/chipin/api/internal/domain/group"
)

// MissingDefaultWeightMembersError names the current members a non-empty
// default_weights list left out.
type MissingDefaultWeightMembersError struct {
	Names []string
}

func (e *MissingDefaultWeightMembersError) Error() string {
	return fmt.Sprintf("default_weights must include every current member: missing %s", strings.Join(e.Names, ", "))
}

// Unwrap keeps errors.Is(err, domaingroup.ErrInvalidMember) working.
func (e *MissingDefaultWeightMembersError) Unwrap() error {
	return domaingroup.ErrInvalidMember
}
