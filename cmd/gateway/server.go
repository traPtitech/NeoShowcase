package gateway

import (
	"context"
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/sync/errgroup"

	"github.com/traPtitech/neoshowcase/pkg/domain/web"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository"
)

type APIServer struct {
	*web.H2CServer
}

type Server struct {
	APIServer *APIServer
	DB        *sql.DB
}

// Start puts standalone applications with nested websites into groups, and then serves the API.
func (s *Server) Start(ctx context.Context) error {
	// Components of the version before groups nest standalone applications and give owners to applications in groups.
	// What they write before this start is fixed here; what they write after it is fixed at the next start.
	if err := repository.MigrateApplicationGroups(ctx, s.DB); err != nil {
		return err
	}
	return s.APIServer.Start(ctx)
}

func (s *Server) Shutdown(ctx context.Context) error {
	eg, ctx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		return s.APIServer.Shutdown(ctx)
	})
	eg.Go(func() error {
		return s.DB.Close()
	})

	return eg.Wait()
}
