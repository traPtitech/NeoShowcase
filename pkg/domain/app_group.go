package domain

import (
	"unicode/utf8"

	"github.com/samber/lo"
	"github.com/samber/oops"
)

// ApplicationGroup is a set of applications that share owners and may nest their websites with each other.
// Applications refer to their group by ID; an application does not have to belong to a group.
type ApplicationGroup struct {
	ID       string
	Name     string
	OwnerIDs []string
}

func NewApplicationGroup(name string, ownerIDs []string) *ApplicationGroup {
	return &ApplicationGroup{
		ID:       NewID(),
		Name:     name,
		OwnerIDs: ownerIDs,
	}
}

// maxApplicationGroupNameLength is the length of the name column in characters.
const maxApplicationGroupNameLength = 100

func (g *ApplicationGroup) Validate() error {
	if g.Name == "" {
		return oops.New("name is required")
	}
	if utf8.RuneCountInString(g.Name) > maxApplicationGroupNameLength {
		return oops.Errorf("name must be at most %d characters", maxApplicationGroupNameLength)
	}
	if len(g.OwnerIDs) == 0 {
		return oops.New("owner_ids cannot be empty")
	}
	return nil
}

func (g *ApplicationGroup) IsOwner(user *User) bool {
	return user.Admin || lo.Contains(g.OwnerIDs, user.ID)
}
