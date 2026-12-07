package domain

import (
	"context"

	"github.com/samber/lo"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

// ApplicationOwnership is the set of users who own an application:
// the owners of the application when it is standalone, or the owners of its group when it is in a group.
// It is derived from the application and its group, and is not stored.
type ApplicationOwnership struct {
	ownerIDs []string
}

// NewApplicationOwnership returns the ownership of app, whose group has to be given as group when app is in a group.
// It fails when group is not the group of app: given for a standalone app, missing for an app in a group, or another group.
func NewApplicationOwnership(app *Application, group optional.Of[*ApplicationGroup]) (ApplicationOwnership, error) {
	switch {
	case !app.GroupID.Valid && !group.Valid:
		return ApplicationOwnership{ownerIDs: app.OwnerIDs}, nil
	case app.GroupID.Valid && group.Valid && group.V.ID == app.GroupID.V:
		return ApplicationOwnership{ownerIDs: group.V.OwnerIDs}, nil
	default:
		return ApplicationOwnership{}, oops.With("app_id", app.ID).Errorf("the group given is not the group of the application")
	}
}

// IsOwner reports whether user may operate the application. Admins may operate every application.
func (o ApplicationOwnership) IsOwner(user *User) bool {
	return user.Admin || lo.Contains(o.ownerIDs, user.ID)
}

// OwnerIDs returns the IDs of the users who own the application, not including admins.
func (o ApplicationOwnership) OwnerIDs() []string {
	return o.ownerIDs
}

// GetApplicationOwnerships returns the ownership of each application of apps, in the same order,
// reading the groups of the applications in groups from groupRepo.
func GetApplicationOwnerships(ctx context.Context, groupRepo ApplicationGroupRepository, apps []*Application) ([]ApplicationOwnership, error) {
	groupIDs := lo.Uniq(lo.FilterMap(apps, func(app *Application, _ int) (string, bool) { return app.GroupID.V, app.GroupID.Valid }))
	groupsByID := make(map[string]*ApplicationGroup, len(groupIDs))
	if len(groupIDs) > 0 {
		groups, err := groupRepo.GetApplicationGroups(ctx, GetApplicationGroupCondition{IDIn: optional.From(groupIDs)})
		if err != nil {
			return nil, oops.Wrapf(err, "getting application groups")
		}
		for _, g := range groups {
			groupsByID[g.ID] = g
		}
	}
	ownerships := make([]ApplicationOwnership, len(apps))
	for i, app := range apps {
		group := optional.None[*ApplicationGroup]()
		if g, ok := groupsByID[app.GroupID.V]; ok && app.GroupID.Valid {
			group = optional.From(g)
		}
		ownership, err := NewApplicationOwnership(app, group)
		if err != nil {
			return nil, err
		}
		ownerships[i] = ownership
	}
	return ownerships, nil
}
