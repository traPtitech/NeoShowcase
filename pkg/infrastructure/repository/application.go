package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/samber/lo"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/models"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/repoconvert"
	"github.com/traPtitech/neoshowcase/pkg/util/ds"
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
	if cond.UserID.Valid {
		mods = append(mods,
			qm.InnerJoin(fmt.Sprintf(
				"%s ON %s.application_id = %s",
				models.TableNames.ApplicationOwners,
				models.TableNames.ApplicationOwners,
				models.ApplicationTableColumns.ID,
			)),
			qm.Where(fmt.Sprintf("%s.user_id = ?", models.TableNames.ApplicationOwners), cond.UserID.V),
		)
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

	err = r.setOwners(ctx, tx, ma, app.OwnerIDs)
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
		err = r.setOwners(ctx, tx, app, args.OwnerIDs.V)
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

func (r *applicationRepository) BulkUpdateState(ctx context.Context, states []*domain.Container) error {
	if len(states) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return oops.Wrapf(err, "starting transaction")
	}
	defer tx.Rollback()

	// Each statement costs a round trip to the DB, so update many apps per statement.
	// UPDATE is used instead of INSERT ... ON DUPLICATE KEY UPDATE so that apps deleted meanwhile are not re-created.
	for _, chunk := range lo.Chunk(states, bulkUpdateStateChunkSize) {
		query, args := bulkUpdateStateQuery(chunk)
		if _, err = tx.ExecContext(ctx, query, args...); err != nil {
			return oops.Wrapf(err, "updating container state")
		}
	}

	if err = tx.Commit(); err != nil {
		return oops.Wrapf(err, "committing transaction")
	}
	return nil
}

// bulkUpdateStateChunkSize keeps each statement at 5 placeholders per row, well under MySQL's limit of 65535.
const bulkUpdateStateChunkSize = 500

// bulkUpdateStateQuery builds one UPDATE that sets container and container_message of each given app.
// IDs without a row are ignored; no row is inserted.
func bulkUpdateStateQuery(states []*domain.Container) (string, []any) {
	var containerCase, messageCase, inList strings.Builder
	args := make([]any, 0, len(states)*5)
	containerArgs := make([]any, 0, len(states)*2)
	messageArgs := make([]any, 0, len(states)*2)
	idArgs := make([]any, 0, len(states))
	for i, state := range states {
		containerCase.WriteString(" WHEN ? THEN ?")
		containerArgs = append(containerArgs, state.ApplicationID, repoconvert.ContainerStateMapper.FromMust(state.State))
		messageCase.WriteString(" WHEN ? THEN ?")
		messageArgs = append(messageArgs, state.ApplicationID, state.Message)
		if i > 0 {
			inList.WriteString(", ")
		}
		inList.WriteString("?")
		idArgs = append(idArgs, state.ApplicationID)
	}
	args = append(args, containerArgs...)
	args = append(args, messageArgs...)
	args = append(args, idArgs...)

	query := fmt.Sprintf(
		"UPDATE `%s` SET `%s` = CASE `%s`%s END, `%s` = CASE `%s`%s END WHERE `%s` IN (%s)",
		models.TableNames.Applications,
		models.ApplicationColumns.Container, models.ApplicationColumns.ID, containerCase.String(),
		models.ApplicationColumns.ContainerMessage, models.ApplicationColumns.ID, messageCase.String(),
		models.ApplicationColumns.ID, inList.String(),
	)
	return query, args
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

func (r *applicationRepository) setOwners(ctx context.Context, ex boil.ContextExecutor, app *models.Application, ownerIDs []string) error {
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
