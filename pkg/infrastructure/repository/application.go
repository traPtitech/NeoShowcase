package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/samber/lo"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/models"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/repoconvert"
	"github.com/traPtitech/neoshowcase/pkg/util/ds"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

type applicationRepository struct {
	db *sql.DB
}

func NewApplicationRepository(db *sql.DB) domain.ApplicationRepository {
	return &applicationRepository{
		db: db,
	}
}

func (r *applicationRepository) GetApplications(ctx context.Context, cond domain.GetApplicationCondition) ([]*domain.Application, error) {
	mods := []qm.QueryMod{
		qm.Load(models.ApplicationRels.ApplicationConfig),
		qm.Load(models.ApplicationRels.Repository),
		qm.Load(models.ApplicationRels.Websites),
		qm.Load(models.ApplicationRels.PortPublications),
		qm.Load(models.ApplicationRels.Users),
	}

	if cond.IDIn.Valid {
		mods = append(mods, models.ApplicationWhere.ID.IN(cond.IDIn.V))
	}
	if cond.RepositoryID.Valid {
		mods = append(mods, models.ApplicationWhere.RepositoryID.EQ(cond.RepositoryID.V))
	}
	if cond.GroupID.Valid {
		mods = append(mods, models.ApplicationWhere.GroupID.EQ(null.StringFrom(cond.GroupID.V)))
	}
	if cond.UserID.Valid {
		mods = append(mods, ownedBy(cond.UserID.V))
	}
	if cond.DeployType.Valid {
		mods = append(mods, models.ApplicationWhere.DeployType.EQ(repoconvert.DeployTypeMapper.FromMust(cond.DeployType.V)))
	}
	if cond.Running.Valid {
		mods = append(mods, models.ApplicationWhere.Running.EQ(cond.Running.V))
	}

	applications, err := models.Applications(mods...).All(ctx, r.db)
	if err != nil {
		return nil, oops.Wrapf(err, "getting applications")
	}
	return ds.Map(applications, repoconvert.ToDomainApplication), nil
}

// ownedBy matches the applications the user owns, as domain.ApplicationOwnership judges without regard to admins:
// a standalone application is owned by its own owners, and an application in a group by the owners of the group.
func ownedBy(userID string) qm.QueryMod {
	return qm.Where(fmt.Sprintf(
		"(%[1]s IS NULL AND EXISTS (SELECT 1 FROM %[3]s WHERE %[3]s.application_id = %[2]s AND %[3]s.user_id = ?))"+
			" OR (%[1]s IS NOT NULL AND EXISTS (SELECT 1 FROM %[4]s WHERE %[4]s.group_id = %[1]s AND %[4]s.user_id = ?))",
		models.ApplicationTableColumns.GroupID,
		models.ApplicationTableColumns.ID,
		models.TableNames.ApplicationOwners,
		models.TableNames.ApplicationGroupOwners,
	), userID, userID)
}

func (r *applicationRepository) getApplication(ctx context.Context, id string, forUpdate bool, ex boil.ContextExecutor) (*models.Application, error) {
	mods := []qm.QueryMod{
		models.ApplicationWhere.ID.EQ(id),
		qm.Load(models.ApplicationRels.ApplicationConfig),
		qm.Load(models.ApplicationRels.Repository),
		qm.Load(models.ApplicationRels.Websites),
		qm.Load(models.ApplicationRels.PortPublications),
		qm.Load(models.ApplicationRels.Users),
	}
	if forUpdate {
		mods = append(mods, qm.For("UPDATE"))
	}
	app, err := models.Applications(mods...).One(ctx, ex)
	if err != nil {
		if isNoRowsErr(err) {
			return nil, notFound("application")
		}
		return nil, oops.Wrapf(err, "getting application")
	}
	return app, nil
}

func (r *applicationRepository) GetApplication(ctx context.Context, id string) (*domain.Application, error) {
	app, err := r.getApplication(ctx, id, false, r.db)
	if err != nil {
		return nil, err
	}
	return repoconvert.ToDomainApplication(app), nil
}

func (r *applicationRepository) CreateApplication(ctx context.Context, app *domain.Application, envs []*domain.Environment) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return oops.Wrapf(err, "starting transaction")
	}
	defer tx.Rollback()

	ma := repoconvert.FromDomainApplication(app)
	if err = ma.Insert(ctx, tx, boil.Blacklist()); err != nil {
		return oops.Wrapf(err, "creating application")
	}

	mc := repoconvert.FromDomainApplicationConfig(app.ID, &app.Config)
	err = mc.Insert(ctx, tx, boil.Blacklist())
	if err != nil {
		return oops.Wrapf(err, "creating application config")
	}

	err = r.setWebsites(ctx, tx, ma, app.Websites)
	if err != nil {
		return err
	}

	err = r.setPortPublications(ctx, tx, ma, app.PortPublications)
	if err != nil {
		return err
	}

	err = setApplicationOwners(ctx, tx, ma, app.OwnerIDs)
	if err != nil {
		return err
	}

	for _, env := range envs {
		err = repoconvert.FromDomainEnvironment(env).Insert(ctx, tx, boil.Blacklist())
		if err != nil {
			return oops.Wrapf(err, "creating environment")
		}
	}

	if err = tx.Commit(); err != nil {
		return oops.Wrapf(err, "committing transaction")
	}

	return nil
}

func (r *applicationRepository) UpdateApplication(ctx context.Context, id string, args *domain.UpdateApplicationArgs) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return oops.Wrapf(err, "starting transaction")
	}
	defer tx.Rollback()

	app, err := r.getApplication(ctx, id, true, tx)
	if err != nil {
		return err
	}
	if args.OwnerIDs.Valid && app.GroupID.Valid {
		return domain.NewError(domain.ErrorTypeFailedPrecondition, "owners of an application in a group are managed by the group", nil)
	}

	var cols []string
	if args.Name.Valid {
		app.Name = args.Name.V
		cols = append(cols, models.ApplicationColumns.Name)
	}
	if args.RefName.Valid {
		app.RefName = args.RefName.V
		cols = append(cols, models.ApplicationColumns.RefName)
	}
	if args.Commit.Valid {
		app.Commit = args.Commit.V
		cols = append(cols, models.ApplicationColumns.Commit)
	}
	if args.Config.Valid {
		app.DeployType = repoconvert.DeployTypeMapper.FromMust(
			args.Config.V.BuildConfig.BuildType().DeployType(),
		)
		cols = append(cols, models.ApplicationColumns.DeployType)
	}
	if args.Running.Valid {
		app.Running = args.Running.V
		cols = append(cols, models.ApplicationColumns.Running)
	}
	if args.Container.Valid {
		app.Container = repoconvert.ContainerStateMapper.FromMust(args.Container.V)
		cols = append(cols, models.ApplicationColumns.Container)
	}
	if args.ContainerMessage.Valid {
		app.ContainerMessage = args.ContainerMessage.V
		cols = append(cols, models.ApplicationColumns.ContainerMessage)
	}
	if args.CurrentBuild.Valid {
		app.CurrentBuild = args.CurrentBuild.V
		cols = append(cols, models.ApplicationColumns.CurrentBuild)
	}
	if args.UpdatedAt.Valid {
		app.UpdatedAt = args.UpdatedAt.V
		cols = append(cols, models.ApplicationColumns.UpdatedAt)
	}

	if len(cols) > 0 {
		_, err = app.Update(ctx, tx, boil.Whitelist(cols...))
		if err != nil {
			return oops.Wrapf(err, "updating application")
		}
	}

	if args.Config.Valid {
		mac := repoconvert.FromDomainApplicationConfig(app.ID, &args.Config.V)
		err = mac.Upsert(ctx, tx, boil.Blacklist(), boil.Blacklist())
		if err != nil {
			return oops.Wrapf(err, "updating config")
		}
	}
	if args.Websites.Valid {
		err = r.setWebsites(ctx, tx, app, args.Websites.V)
		if err != nil {
			return err
		}
	}
	if args.PortPublications.Valid {
		err = r.setPortPublications(ctx, tx, app, args.PortPublications.V)
		if err != nil {
			return err
		}
	}
	if args.OwnerIDs.Valid {
		err = setApplicationOwners(ctx, tx, app, args.OwnerIDs.V)
		if err != nil {
			return err
		}
	}

	err = tx.Commit()
	if err != nil {
		return oops.Wrapf(err, "committing transaction")
	}

	return err
}

func (r *applicationRepository) SetApplicationGroup(ctx context.Context, app *domain.Application, fromGroupID optional.Of[string]) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return oops.Wrapf(err, "starting transaction")
	}
	defer tx.Rollback()

	ma, err := r.getApplication(ctx, app.ID, true, tx)
	if err != nil {
		return err
	}
	if repoconvert.ToDomainGroupID(ma.GroupID) != fromGroupID {
		return domain.NewError(domain.ErrorTypeFailedPrecondition, "the application has moved to another group", nil)
	}
	if err = setApplicationGroup(ctx, tx, ma, app); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return oops.Wrapf(err, "committing transaction")
	}
	return nil
}

func (r *applicationRepository) BulkUpdateState(ctx context.Context, states []*domain.Container) error {
	// NOTE: sqlboiler does not support bulk insert/update by default, could use custom templating
	// Run all updates in one transaction: with autocommit, every UPDATE pays a commit and the total grows with the number of apps.
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return oops.Wrapf(err, "starting transaction")
	}
	defer tx.Rollback()

	for _, state := range states {
		ma := models.Application{
			ID:               state.ApplicationID,
			Container:        repoconvert.ContainerStateMapper.FromMust(state.State),
			ContainerMessage: state.Message,
		}
		_, err := ma.Update(ctx, tx, boil.Whitelist(
			models.ApplicationColumns.Container,
			models.ApplicationColumns.ContainerMessage,
		))
		if err != nil {
			return oops.Wrapf(err, "updating container state")
		}
	}

	if err = tx.Commit(); err != nil {
		return oops.Wrapf(err, "committing transaction")
	}
	return nil
}

func (r *applicationRepository) DeleteApplication(ctx context.Context, id string) error {
	app, err := r.getApplication(ctx, id, false, r.db)
	if err != nil {
		return err
	}
	err = app.SetUsers(ctx, r.db, false)
	if err != nil {
		return oops.Wrapf(err, "deleting application owners")
	}
	_, err = app.R.PortPublications.DeleteAll(ctx, r.db)
	if err != nil {
		return oops.Wrapf(err, "deleting port publications")
	}
	_, err = app.R.Websites.DeleteAll(ctx, r.db)
	if err != nil {
		return oops.Wrapf(err, "deleting websites")
	}
	_, err = app.R.ApplicationConfig.Delete(ctx, r.db)
	if err != nil {
		return oops.Wrapf(err, "deleting application config")
	}
	_, err = app.Delete(ctx, r.db)
	if err != nil {
		return oops.Wrapf(err, "deleting application")
	}
	return nil
}

func (r *applicationRepository) setWebsites(ctx context.Context, ex boil.ContextExecutor, app *models.Application, websites []*domain.Website) error {
	if app.R != nil && app.R.Websites != nil {
		_, err := app.R.Websites.DeleteAll(ctx, ex)
		if err != nil {
			return oops.Wrapf(err, "deleting existing app websites")
		}
	}
	for _, w := range websites {
		mw := repoconvert.FromDomainWebsite(app.ID, w)
		err := mw.Insert(ctx, ex, boil.Blacklist())
		if err != nil {
			return oops.Wrapf(err, "inserting website")
		}
	}
	return nil
}

func (r *applicationRepository) setPortPublications(ctx context.Context, ex boil.ContextExecutor, app *models.Application, ports []*domain.PortPublication) error {
	if app.R != nil && app.R.PortPublications != nil {
		_, err := app.R.PortPublications.DeleteAll(ctx, ex)
		if err != nil {
			return oops.Wrapf(err, "deleting existing port publications")
		}
	}
	for _, p := range ports {
		mp := repoconvert.FromDomainPortPublication(app.ID, p)
		err := mp.Insert(ctx, ex, boil.Blacklist())
		if err != nil {
			return oops.Wrapf(err, "inserting port publication")
		}
	}
	return nil
}

// setApplicationGroup stores the group and the owners of app into ma.
func setApplicationGroup(ctx context.Context, ex boil.ContextExecutor, ma *models.Application, app *domain.Application) error {
	ma.GroupID = repoconvert.FromDomainGroupID(app.GroupID)
	if _, err := ma.Update(ctx, ex, boil.Whitelist(models.ApplicationColumns.GroupID)); err != nil {
		return oops.Wrapf(err, "updating application group")
	}
	return setApplicationOwners(ctx, ex, ma, app.OwnerIDs)
}

func setApplicationOwners(ctx context.Context, ex boil.ContextExecutor, app *models.Application, ownerIDs []string) error {
	ownerIDs = lo.Uniq(ownerIDs)
	users, err := models.Users(models.UserWhere.ID.IN(ownerIDs)).All(ctx, ex)
	if err != nil {
		return oops.Wrapf(err, "getting owners")
	}
	if len(users) < len(ownerIDs) {
		return notFound("user")
	}
	err = app.SetUsers(ctx, ex, false, users...)
	if err != nil {
		return oops.Wrapf(err, "adding owners")
	}
	return nil
}
