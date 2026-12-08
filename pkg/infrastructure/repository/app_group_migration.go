package repository

import (
	"context"
	"database/sql"

	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/samber/lo"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/models"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/repoconvert"
	"github.com/traPtitech/neoshowcase/pkg/util/ds"
)

// MigrateApplicationGroups puts standalone applications whose websites are nested, directly or through each other,
// into one group. Before groups, applications sharing an owner could nest their websites;
// now only applications of the same group can.
// Each set gets a group from domain.NewApplicationGroupForNested, owned by all owners of the applications,
// and the applications join it as Application.JoinGroup does. Other standalone applications are left as they are.
// Applications already in a group drop their own owners, which the version before groups may write to them.
//
// It runs in one transaction, and running it again changes nothing
// but the standalone applications nested and the owners written to applications in groups since.
func MigrateApplicationGroups(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return oops.Wrapf(err, "starting transaction")
	}
	defer tx.Rollback()

	mApps, err := models.Applications(
		qm.Load(models.ApplicationRels.Websites),
		qm.Load(models.ApplicationRels.Users),
		qm.OrderBy(models.ApplicationColumns.CreatedAt+", "+models.ApplicationColumns.ID),
		qm.For("UPDATE"),
	).All(ctx, tx)
	if err != nil {
		return oops.Wrapf(err, "getting applications")
	}
	mAppsByID := lo.SliceToMap(mApps, func(ma *models.Application) (string, *models.Application) { return ma.ID, ma })
	apps := ds.Map(mApps, func(ma *models.Application) *domain.Application {
		return &domain.Application{
			ID:       ma.ID,
			Name:     ma.Name,
			GroupID:  repoconvert.ToDomainGroupID(ma.GroupID),
			Websites: ds.Map(ma.R.Websites, repoconvert.ToDomainWebsite),
			OwnerIDs: ds.Map(ma.R.Users, func(u *models.User) string { return u.ID }),
		}
	})

	inGroup, standalone := lo.FilterReject(apps, func(app *domain.Application, _ int) bool { return app.GroupID.Valid })

	for _, app := range inGroup {
		if len(app.OwnerIDs) == 0 {
			continue
		}
		app.JoinGroup(app.GroupID.V)
		if err = setApplicationGroup(ctx, tx, mAppsByID[app.ID], app); err != nil {
			return err
		}
	}

	for _, set := range domain.GroupByNestedWebsites(standalone) {
		if len(set) < 2 {
			continue
		}
		group := domain.NewApplicationGroupForNested(set)
		if err = insertApplicationGroup(ctx, tx, group); err != nil {
			return err
		}
		for _, app := range set {
			app.JoinGroup(group.ID)
			if err = setApplicationGroup(ctx, tx, mAppsByID[app.ID], app); err != nil {
				return err
			}
		}
	}

	if err = tx.Commit(); err != nil {
		return oops.Wrapf(err, "committing transaction")
	}
	return nil
}
