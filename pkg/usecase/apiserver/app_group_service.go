package apiserver

import (
	"context"

	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/web"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

func (s *Service) CreateApplicationGroup(ctx context.Context, name string) (*domain.ApplicationGroup, error) {
	group := domain.NewApplicationGroup(name, []string{web.GetUser(ctx).ID})
	if err := group.Validate(); err != nil {
		return nil, domain.NewError(domain.ErrorTypeBadRequest, "invalid application group", err)
	}
	if err := s.groupRepo.CreateApplicationGroup(ctx, group); err != nil {
		return nil, err
	}
	return group, nil
}

type GetAppGroupScope int

const (
	GetAppGroupScopeMine GetAppGroupScope = iota
	GetAppGroupScopeAll
)

func (s *Service) GetApplicationGroups(ctx context.Context, scope GetAppGroupScope) ([]*domain.ApplicationGroup, error) {
	var cond domain.GetApplicationGroupCondition
	switch scope {
	case GetAppGroupScopeMine:
		cond.UserID = optional.From(web.GetUser(ctx).ID)
	case GetAppGroupScopeAll:
	default:
		return nil, oops.New("unexpected scope type")
	}
	return s.groupRepo.GetApplicationGroups(ctx, cond)
}

func (s *Service) GetApplicationGroup(ctx context.Context, id string) (*domain.ApplicationGroup, error) {
	return s.groupRepo.GetApplicationGroup(ctx, id)
}

func (s *Service) UpdateApplicationGroup(ctx context.Context, id string, args *domain.UpdateApplicationGroupArgs) error {
	group, err := s.groupRepo.GetApplicationGroup(ctx, id)
	if err != nil {
		return err
	}
	if err = checkGroupOwner(ctx, group); err != nil {
		return err
	}
	group.Apply(args)
	if err = group.Validate(); err != nil {
		return domain.NewError(domain.ErrorTypeBadRequest, "invalid application group", err)
	}
	return s.groupRepo.UpdateApplicationGroup(ctx, id, args)
}

// DeleteApplicationGroup deletes the group. Applications in the group have to be moved or deleted first.
func (s *Service) DeleteApplicationGroup(ctx context.Context, id string) error {
	group, err := s.groupRepo.GetApplicationGroup(ctx, id)
	if err != nil {
		return err
	}
	if err = checkGroupOwner(ctx, group); err != nil {
		return err
	}
	apps, err := s.appRepo.GetApplications(ctx, domain.GetApplicationCondition{GroupID: optional.From(id)})
	if err != nil {
		return err
	}
	if len(apps) > 0 {
		return domain.NewError(domain.ErrorTypeBadRequest, "all applications in the group must be moved or deleted first", nil)
	}
	return s.groupRepo.DeleteApplicationGroup(ctx, id)
}

// MoveApplication moves the application into the group of groupID,
// or makes it standalone when groupID is not given.
// The user has to own the application, and the destination group when one is given.
// An application leaving a group is owned by the owners of the group it left.
// Websites of the application are checked again for conflicts in the destination;
// its ref and domains are not checked, so an application whose ref is gone can still be moved.
func (s *Service) MoveApplication(ctx context.Context, appID string, groupID optional.Of[string]) error {
	app, ownership, err := s.getOwnedApplication(ctx, appID)
	if err != nil {
		return err
	}
	from := app.GroupID
	if from == groupID {
		return nil
	}

	if groupID.Valid {
		dest, err := s.groupRepo.GetApplicationGroup(ctx, groupID.V)
		if err != nil {
			return err
		}
		if err = checkGroupOwner(ctx, dest); err != nil {
			return err
		}
		app.JoinGroup(dest.ID)
	} else {
		app.LeaveGroup(ownership.OwnerIDs())
	}

	if err = s.validateConflicts(ctx, app); err != nil {
		return err
	}
	return s.appRepo.SetApplicationGroup(ctx, app, from)
}
