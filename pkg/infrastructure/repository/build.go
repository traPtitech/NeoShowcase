package repository

import (
	"context"
	"database/sql"
	"strings"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/models"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/repoconvert"
	"github.com/traPtitech/neoshowcase/pkg/util/ds"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

type buildRepository struct {
	db *sql.DB
}

func NewBuildRepository(db *sql.DB) domain.BuildRepository {
	return &buildRepository{
		db: db,
	}
}

func (r *buildRepository) buildMods(cond domain.GetBuildCondition) []qm.QueryMod {
	var mods []qm.QueryMod
	if cond.ID.Valid {
		mods = append(mods, models.BuildWhere.ID.EQ(cond.ID.V))
	}
	if cond.IDIn.Valid {
		mods = append(mods, models.BuildWhere.ID.IN(cond.IDIn.V))
	}
	if cond.ApplicationID.Valid {
		mods = append(mods, models.BuildWhere.ApplicationID.EQ(cond.ApplicationID.V))
	}
	if cond.Commit.Valid {
		mods = append(mods, models.BuildWhere.Commit.EQ(cond.Commit.V))
	}
	if cond.CommitIn.Valid {
		mods = append(mods, models.BuildWhere.Commit.IN(cond.CommitIn.V))
	}
	if cond.ConfigHash.Valid {
		mods = append(mods, models.BuildWhere.ConfigHash.EQ(cond.ConfigHash.V))
	}
	if cond.Status.Valid {
		mods = append(mods, models.BuildWhere.Status.EQ(repoconvert.BuildStatusMapper.FromMust(cond.Status.V)))
	}
	if cond.Retriable.Valid {
		mods = append(mods, models.BuildWhere.Retriable.EQ(cond.Retriable.V))
	}
	if cond.Offset.Valid {
		mods = append(mods, qm.Offset(cond.Offset.V))
	}
	if cond.Limit.Valid {
		mods = append(mods, qm.Limit(cond.Limit.V))
	}
	if cond.SortAsc.Valid {
		if cond.SortAsc.V {
			mods = append(mods, qm.OrderBy(models.BuildTableColumns.QueuedAt+" ASC"))
		} else {
			mods = append(mods, qm.OrderBy(models.BuildTableColumns.QueuedAt+" DESC"))
		}
	}
	return mods
}

func (r *buildRepository) GetBuilds(ctx context.Context, cond domain.GetBuildCondition) ([]*domain.Build, error) {
	mods := []qm.QueryMod{qm.Load(models.BuildRels.Artifacts), qm.Load(models.BuildRels.RuntimeImage)}
	mods = append(mods, r.buildMods(cond)...)
	builds, err := models.Builds(mods...).All(ctx, r.db)
	if err != nil {
		return nil, oops.Wrapf(err, "getting builds")
	}
	return ds.Map(builds, repoconvert.ToDomainBuild), nil
}

func (r *buildRepository) GetLatestBuilds(ctx context.Context, appIDIn []string) ([]*domain.Build, error) {
	if len(appIDIn) == 0 {
		return nil, nil
	}
	// NOTE: safe to do raw sql building because appIDIn is always in form of app's ID
	inClause := strings.Join(
		ds.Map(appIDIn, func(s string) string { return `'` + s + `'` }),
		", ")
	builds, err := models.Builds(
		qm.SQL(`
SELECT b.*
FROM builds b
  JOIN (SELECT application_id, MAX(queued_at) AS queued_at
        FROM builds
        WHERE application_id IN (`+inClause+`)
        GROUP BY application_id) latest
    ON b.application_id = latest.application_id AND b.queued_at = latest.queued_at`),
	).All(ctx, r.db)
	if err != nil {
		return nil, oops.Wrapf(err, "listing latest builds")
	}
	return ds.Map(builds, repoconvert.ToDomainBuild), nil
}

func (r *buildRepository) GetBuild(ctx context.Context, buildID string) (*domain.Build, error) {
	build, err := models.Builds(
		models.BuildWhere.ID.EQ(buildID),
		qm.Load(models.BuildRels.Artifacts),
		qm.Load(models.BuildRels.RuntimeImage),
	).One(ctx, r.db)
	if err != nil {
		if isNoRowsErr(err) {
			return nil, notFound("build")
		}
		return nil, oops.Wrapf(err, "finding build")
	}
	return repoconvert.ToDomainBuild(build), nil
}

func (r *buildRepository) CreateBuild(ctx context.Context, build *domain.Build) error {
	mb := repoconvert.FromDomainBuild(build)
	err := mb.Insert(ctx, r.db, boil.Blacklist())
	if err != nil {
		return oops.Wrapf(err, "inserting build")
	}
	return nil
}

func (r *buildRepository) UpdateBuild(ctx context.Context, cond domain.GetBuildCondition, args domain.UpdateBuildArgs) (int64, error) {
	cols := make(models.M)
	if args.Status.Valid {
		cols[models.BuildColumns.Status] = repoconvert.BuildStatusMapper.FromMust(args.Status.V)
	}
	if args.StartedAt.Valid {
		cols[models.BuildColumns.StartedAt] = optional.IntoTime(args.StartedAt)
	}
	if args.UpdatedAt.Valid {
		cols[models.BuildColumns.UpdatedAt] = optional.IntoTime(args.UpdatedAt)
	}
	if args.FinishedAt.Valid {
		cols[models.BuildColumns.FinishedAt] = optional.IntoTime(args.FinishedAt)
	}
	if len(cols) == 0 {
		return 0, nil
	}

	n, err := models.Builds(r.buildMods(cond)...).UpdateAll(ctx, r.db, cols)
	if err != nil {
		return 0, oops.Wrapf(err, "updating build")
	}
	return n, nil
}

func (r *buildRepository) MarkCommitAsRetriable(ctx context.Context, applicationID string, commit string) error {
	_, err := models.Builds(
		models.BuildWhere.ApplicationID.EQ(applicationID),
		models.BuildWhere.Commit.EQ(commit),
	).UpdateAll(ctx, r.db, models.M{
		models.BuildColumns.Retriable: true,
	})
	if err != nil {
		return oops.Wrapf(err, "marking commit as retriable")
	}
	return nil
}

func (r *buildRepository) DeleteBuilds(ctx context.Context, cond domain.GetBuildCondition) error {
	builds, err := models.Builds(r.buildMods(cond)...).All(ctx, r.db)
	if err != nil {
		return oops.Wrapf(err, "getting builds")
	}
	_, err = builds.DeleteAll(ctx, r.db)
	if err != nil {
		return oops.Wrapf(err, "deleting builds")
	}
	return nil
}
