package domain

import (
	"cmp"
	"slices"
	"strings"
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

// NewApplicationGroupForNested returns a new group for apps, a non-empty set of applications whose websites are nested
// as GroupByNestedWebsites gives. The group is named after the application at the shortest path, the name that sorts first
// among those at the same depth, and is owned by all owners of apps. It does not put apps into the group.
func NewApplicationGroupForNested(apps []*Application) *ApplicationGroup {
	ownerIDs := lo.Uniq(lo.FlatMap(apps, func(app *Application, _ int) []string { return app.OwnerIDs }))
	parent := slices.MinFunc(apps, func(a, b *Application) int {
		return cmp.Or(cmp.Compare(a.shortestPathDepth(), b.shortestPathDepth()), strings.Compare(a.Name, b.Name))
	})
	return NewApplicationGroup(parent.Name, ownerIDs)
}

func (a *Application) shortestPathDepth() int {
	return lo.Min(lo.Map(a.Websites, func(w *Website, _ int) int {
		return strings.Count(strings.TrimSuffix(w.PathPrefix, "/"), "/")
	}))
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
