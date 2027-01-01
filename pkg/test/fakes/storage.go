package fakes

import (
	"context"
	"sync"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
)

var (
	_ builder.RegistryClient = Registry{}
	_ domain.MariaDBManager  = (*DBManager)(nil)
	_ domain.MongoDBManager  = (*DBManager)(nil)
)

// Registry plays an image registry that nobody looks into.
type Registry struct{}

func (Registry) DeleteImage(context.Context, string, string) error { return nil }
func (Registry) GetTags(context.Context, string) ([]string, error) { return nil, nil }
func (Registry) GetImageSize(context.Context, string, string) (int64, error) {
	return runtimeImageSize, nil
}

// DBManager plays the database servers that applications use (not the one of NeoShowcase itself).
type DBManager struct {
	host string
	port int

	lock      sync.Mutex
	databases map[string]struct{}
}

func NewDBManager(host string, port int) *DBManager {
	return &DBManager{host: host, port: port, databases: make(map[string]struct{})}
}

func (m *DBManager) GetHost() (host string, port int) { return m.host, m.port }

func (m *DBManager) Create(_ context.Context, args domain.CreateArgs) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.databases[args.Database] = struct{}{}
	return nil
}

func (m *DBManager) Delete(_ context.Context, args domain.DeleteArgs) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	delete(m.databases, args.Database)
	return nil
}

func (m *DBManager) IsExist(_ context.Context, dbname string) (bool, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	_, ok := m.databases[dbname]
	return ok, nil
}

func (m *DBManager) Close(context.Context) error { return nil }
