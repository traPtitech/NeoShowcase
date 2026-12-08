package apiserver

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	"github.com/samber/lo"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/web"
	"github.com/traPtitech/neoshowcase/pkg/util/ds"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
	"github.com/traPtitech/neoshowcase/pkg/util/random"
)

func (s *Service) validateApp(ctx context.Context, app *domain.Application) error {
	si, err := s.systemInfo.Get(ctx, struct{}{})
	if err != nil {
		return oops.Wrapf(err, "getting system info")
	}
	err = app.Validate(si.AvailableDomains, si.AvailablePorts)
	if err != nil {
		return domain.NewError(domain.ErrorTypeBadRequest, "invalid application", err)
	}
	if err = s.validateConflicts(ctx, app); err != nil {
		return err
	}

	// Validate ref by making request
	repo, err := s.gitRepo.GetRepository(ctx, app.RepositoryID)
	if err != nil {
		return err
	}
	refMap, err := s.gitsvc.ResolveRefs(ctx, repo)
	if err != nil {
		return domain.NewError(domain.ErrorTypeBadRequest, "cannot fetch repository, check auth setting", err)
	}
	if _, ok := refMap[app.RefName]; !ok {
		return domain.NewError(domain.ErrorTypeBadRequest, fmt.Sprintf("ref %v not found", app.RefName), nil)
	}
	return nil
}

func (s *Service) validateConflicts(ctx context.Context, app *domain.Application) error {
	existingApps, err := s.appRepo.GetApplications(ctx, domain.GetApplicationCondition{})
	if err != nil {
		return oops.Wrapf(err, "getting existing applications")
	}
	if err = app.ValidateConflicts(existingApps); err != nil {
		return domain.NewError(domain.ErrorTypeBadRequest, "invalid application", err)
	}
	return nil
}

// CreateApplication creates the application in the group of groupID, which the user has to own,
// or, when groupID is not given, as a standalone application owned by the user and the owners of the repository.
func (s *Service) CreateApplication(ctx context.Context, app *domain.Application, groupID optional.Of[string]) (*TopAppInfo, error) {
	repo, err := s.gitRepo.GetRepository(ctx, app.RepositoryID)
	if err != nil {
		return nil, oops.Wrapf(err, "getting repository metadata")
	}

	for _, website := range app.Websites {
		website.Normalize()
	}

	// Validate
	user := web.GetUser(ctx)
	if !repo.CanCreateApp(user) {
		return nil, domain.NewError(domain.ErrorTypeForbidden, "you cannot create application from this repository", nil)
	}
	if groupID.Valid {
		group, err := s.groupRepo.GetApplicationGroup(ctx, groupID.V)
		if err != nil {
			return nil, err
		}
		if err = checkGroupOwner(ctx, group); err != nil {
			return nil, err
		}
		app.JoinGroup(group.ID)
	} else {
		app.LeaveGroup(lo.Uniq(append(slices.Clone(repo.OwnerIDs), user.ID)))
	}
	err = s.validateApp(ctx, app)
	if err != nil {
		return nil, err
	}

	// Create
	// Deletion drops only the databases named by system variables, so the
	// variables are stored with the application before any database is created.
	conns := s.newDatabaseConnections(app)
	envs := lo.FlatMap(conns, func(c databaseConnection, _ int) []*domain.Environment { return c.systemEnvs(app.ID) })
	err = s.appRepo.CreateApplication(ctx, app, envs)
	if err != nil {
		return nil, err
	}
	for _, c := range conns {
		err = c.manager.Create(ctx, domain.CreateArgs{Database: c.name, Password: c.password})
		if err != nil {
			return nil, err
		}
	}

	// Sync
	s.systemInfo.Purge()
	err = s.controller.FetchRepository(ctx, app.RepositoryID)
	if err != nil {
		return nil, oops.Wrapf(err, "requesting repository fetch")
	}

	return s.GetApplication(ctx, app.ID)
}

type databaseManager interface {
	GetHost() (host string, port int)
	Create(ctx context.Context, args domain.CreateArgs) error
	Delete(ctx context.Context, args domain.DeleteArgs) error
}

// applicationDatabase is a kind of database an application uses, and the keys
// of the system variables that give the application its connection settings.
type applicationDatabase struct {
	manager                                         databaseManager
	hostKey, portKey, userKey, passwordKey, nameKey string
}

func (s *Service) applicationDatabases(app *domain.Application) []applicationDatabase {
	var dbs []applicationDatabase
	if app.Config.BuildConfig.MariaDB() {
		dbs = append(dbs, applicationDatabase{
			manager:     s.mariaDBManager,
			hostKey:     domain.EnvMariaDBHostnameKey,
			portKey:     domain.EnvMariaDBPortKey,
			userKey:     domain.EnvMariaDBUserKey,
			passwordKey: domain.EnvMariaDBPasswordKey,
			nameKey:     domain.EnvMariaDBDatabaseKey,
		})
	}
	if app.Config.BuildConfig.MongoDB() {
		dbs = append(dbs, applicationDatabase{
			manager:     s.mongoDBManager,
			hostKey:     domain.EnvMongoDBHostnameKey,
			portKey:     domain.EnvMongoDBPortKey,
			userKey:     domain.EnvMongoDBUserKey,
			passwordKey: domain.EnvMongoDBPasswordKey,
			nameKey:     domain.EnvMongoDBDatabaseKey,
		})
	}
	return dbs
}

// databaseConnection is a database newly assigned to an application and the
// settings the application connects to it with.
type databaseConnection struct {
	applicationDatabase
	host           string
	port           int
	name, password string
}

func (s *Service) newDatabaseConnections(app *domain.Application) []databaseConnection {
	return lo.Map(s.applicationDatabases(app), func(db applicationDatabase, _ int) databaseConnection {
		host, port := db.manager.GetHost()
		return databaseConnection{
			applicationDatabase: db,
			host:                host,
			port:                port,
			name:                domain.DBName(app.ID),
			password:            random.SecureGeneratePassword(32),
		}
	})
}

func (c databaseConnection) systemEnvs(appID string) []*domain.Environment {
	return []*domain.Environment{
		{ApplicationID: appID, Key: c.hostKey, Value: c.host, System: true},
		{ApplicationID: appID, Key: c.portKey, Value: strconv.Itoa(c.port), System: true},
		{ApplicationID: appID, Key: c.userKey, Value: c.name, System: true},
		{ApplicationID: appID, Key: c.passwordKey, Value: c.password, System: true},
		{ApplicationID: appID, Key: c.nameKey, Value: c.name, System: true},
	}
}

type GetAppScopeType int

const (
	GetAppScopeMine GetAppScopeType = iota
	GetAppScopeAll
	GetAppScopeRepository
	GetAppScopeGroup
)

type GetAppScope struct {
	Scope        GetAppScopeType
	RepositoryID optional.Of[string]
	GroupID      optional.Of[string]
}

type TopAppInfo struct {
	App *domain.Application
	// OwnerIDs are the users who own the app: its own owners when it is standalone, the owners of its group otherwise.
	OwnerIDs    []string
	LatestBuild *domain.Build
}

func (s *Service) GetApplications(ctx context.Context, scope GetAppScope) ([]*TopAppInfo, error) {
	// Build fetch app condition
	var cond domain.GetApplicationCondition
	switch scope.Scope {
	case GetAppScopeMine:
		cond.UserID = optional.From(web.GetUser(ctx).ID)
	case GetAppScopeAll:
		// No scope
	case GetAppScopeRepository:
		if !scope.RepositoryID.Valid {
			return nil, domain.NewError(domain.ErrorTypeBadRequest, "repository id is required", nil)
		}
		cond.RepositoryID = scope.RepositoryID
	case GetAppScopeGroup:
		if !scope.GroupID.Valid {
			return nil, domain.NewError(domain.ErrorTypeBadRequest, "group id is required", nil)
		}
		cond.GroupID = scope.GroupID
	default:
		return nil, oops.New("unexpected scope type")
	}

	// Fetch apps
	apps, err := s.appRepo.GetApplications(ctx, cond)
	if err != nil {
		return nil, err
	}

	// Fetch latest builds
	appIDs := ds.Map(apps, func(app *domain.Application) string { return app.ID })
	builds, err := s.buildRepo.GetLatestBuilds(ctx, appIDs)
	if err != nil {
		return nil, err
	}
	buildsMap := lo.SliceToMap(builds, func(b *domain.Build) (string, *domain.Build) { return b.ApplicationID, b })

	// Fetch owners
	ownerships, err := domain.GetApplicationOwnerships(ctx, s.groupRepo, apps)
	if err != nil {
		return nil, err
	}

	// Construct
	return lo.Map(apps, func(app *domain.Application, i int) *TopAppInfo {
		return &TopAppInfo{
			App:         app,
			OwnerIDs:    ownerships[i].OwnerIDs(),
			LatestBuild: buildsMap[app.ID],
		}
	}), nil
}

func (s *Service) GetApplication(ctx context.Context, id string) (*TopAppInfo, error) {
	// Fetch app
	app, err := s.appRepo.GetApplication(ctx, id)
	if err != nil {
		return nil, err
	}
	// Fetch owners
	ownerships, err := domain.GetApplicationOwnerships(ctx, s.groupRepo, []*domain.Application{app})
	if err != nil {
		return nil, err
	}
	// Fetch latest build
	builds, err := s.buildRepo.GetLatestBuilds(ctx, []string{app.ID})
	if err != nil {
		return nil, err
	}
	// Construct
	info := &TopAppInfo{
		App:      app,
		OwnerIDs: ownerships[0].OwnerIDs(),
	}
	if len(builds) > 0 {
		info.LatestBuild = builds[0]
	}
	return info, nil
}

// UpdateApplication applies args to the application in one transaction.
// args.OwnerIDs is rejected for an application in a group, whose owners are those of the group.
func (s *Service) UpdateApplication(ctx context.Context, id string, args *domain.UpdateApplicationArgs) error {
	app, _, err := s.getOwnedApplication(ctx, id)
	if err != nil {
		return err
	}
	appBefore := *app
	app.Apply(args)

	for _, website := range app.Websites {
		website.Normalize()
	}
	// Validate
	if err = s.validateApp(ctx, app); err != nil {
		return err
	}
	// Validate immutable fields
	if appBefore.Config.BuildConfig.MariaDB() != app.Config.BuildConfig.MariaDB() {
		return domain.NewError(domain.ErrorTypeBadRequest, "use_mariadb is immutable", nil)
	}
	if appBefore.Config.BuildConfig.MongoDB() != app.Config.BuildConfig.MongoDB() {
		return domain.NewError(domain.ErrorTypeBadRequest, "use_mongodb is immutable", nil)
	}

	// Update
	err = s.appRepo.UpdateApplication(ctx, id, args)
	if err != nil {
		return oops.Wrapf(err, "updating application")
	}

	// Sync
	s.systemInfo.Purge()
	err = s.controller.FetchRepository(ctx, app.RepositoryID)
	if err != nil {
		return oops.Wrapf(err, "requesting fetch repository")
	}
	err = s.controller.SyncDeployments(ctx)
	if err != nil {
		return oops.Wrapf(err, "requesting sync deployments")
	}

	return nil
}

func (s *Service) deleteApplicationDatabase(ctx context.Context, app *domain.Application, envs []*domain.Environment) error {
	type target struct {
		manager databaseManager
		name    string
	}

	// Resolve every name before dropping anything, so that a refused name
	// does not leave the application with some of its databases dropped.
	var targets []target
	for _, db := range s.applicationDatabases(app) {
		name, err := systemDatabaseName(envs, db.nameKey)
		if err != nil {
			return err
		}
		targets = append(targets, target{manager: db.manager, name: name})
	}

	for _, t := range targets {
		err := t.manager.Delete(ctx, domain.DeleteArgs{Database: t.name})
		if err != nil {
			return err
		}
	}

	return nil
}

// systemDatabaseName reads the DB name only from a variable injected by
// NeoShowcase: a user-set value may name another application's DB.
func systemDatabaseName(envs []*domain.Environment, key string) (string, error) {
	env, ok := lo.Find(envs, func(e *domain.Environment) bool { return e.Key == key && e.System })
	if !ok {
		return "", domain.NewError(
			domain.ErrorTypeFailedPrecondition,
			"database name of the application is not managed by NeoShowcase; contact an administrator",
			oops.Errorf("system environment variable %s not found", key),
		)
	}
	return env.Value, nil
}

func (s *Service) deleteApplicationImages(ctx context.Context, app *domain.Application) error {
	if app.DeployType != domain.DeployTypeRuntime {
		return nil
	}

	imageName := s.image.ImageName(app.ID)
	tags, err := s.regclient.GetTags(ctx, imageName)
	if err != nil {
		return err
	}
	for _, tag := range tags {
		err := s.regclient.DeleteImage(ctx, imageName, tag)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) DeleteApplication(ctx context.Context, id string) error {
	// Validate
	err := s.isApplicationOwner(ctx, id)
	if err != nil {
		return err
	}

	app, err := s.appRepo.GetApplication(ctx, id)
	if err != nil {
		return err
	}
	if app.Running {
		return domain.NewError(domain.ErrorTypeBadRequest, "stop the application first before deleting", nil)
	}

	// Delete app database
	env, err := s.envRepo.GetEnv(ctx, domain.GetEnvCondition{ApplicationID: optional.From(id)})
	if err != nil {
		return err
	}
	err = s.deleteApplicationDatabase(ctx, app, env)
	if err != nil {
		return err
	}
	// Delete runtime app image in background
	go func() {
		err := s.deleteApplicationImages(context.WithoutCancel(ctx), app)
		if err != nil {
			slog.ErrorContext(ctx, "failed to delete application image", "app_name", app.Name, "app_id", app.ID, "error", err)
		}
	}()

	// delete artifacts
	artifacts, err := s.artifactRepo.GetArtifacts(ctx, domain.GetArtifactCondition{ApplicationID: optional.From(app.ID)})
	if err != nil {
		return err
	}
	for _, artifact := range artifacts {
		if artifact.DeletedAt.Valid {
			continue
		}
		err = domain.DeleteArtifact(s.storage, artifact.ID)
		if err != nil {
			slog.ErrorContext(ctx, "failed to delete artifact", "error", err) // fail-safe
		}
	}
	err = s.artifactRepo.HardDeleteArtifacts(ctx, domain.GetArtifactCondition{ApplicationID: optional.From(app.ID)})
	if err != nil {
		return err
	}
	// delete runtime images
	err = s.runtimeImageRepo.DeleteRuntimeImagesByAppID(ctx, app.ID)
	if err != nil {
		return err
	}
	// delete builds
	builds, err := s.buildRepo.GetBuilds(ctx, domain.GetBuildCondition{ApplicationID: optional.From(app.ID)})
	if err != nil {
		return err
	}
	for _, build := range builds {
		err = domain.DeleteBuildLog(s.storage, build.ID)
		if err != nil {
			slog.ErrorContext(ctx, "failed to delete build log", "error", err) // fail-safe
		}
	}
	err = s.buildRepo.DeleteBuilds(ctx, domain.GetBuildCondition{ApplicationID: optional.From(app.ID)})
	if err != nil {
		return err
	}
	// delete environments
	err = s.envRepo.DeleteEnv(ctx, domain.GetEnvCondition{ApplicationID: optional.From(app.ID)})
	if err != nil {
		return err
	}
	// delete websites, owners, application
	err = s.appRepo.DeleteApplication(ctx, app.ID)
	if err != nil {
		return err
	}

	// Sync
	s.systemInfo.Purge()

	return nil
}
