package fakes

import (
	"context"
	"io"
	"sync"

	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
)

var _ domain.Backend = (*Backend)(nil)

// Backend plays the container platform (docker, kubernetes): containers that should run do so right away,
// until they are told otherwise with SetContainer.
type Backend struct {
	domains domain.AvailableDomainSlice
	ports   domain.AvailablePortSlice
	events  domain.PubSub[*domain.ContainerEvent]

	lock       sync.RWMutex
	containers map[string]container
}

type container struct {
	domain.Container
	// deployment changes when the container has to be replaced.
	deployment string
}

func NewBackend(domains domain.AvailableDomainSlice, ports domain.AvailablePortSlice) *Backend {
	return &Backend{
		domains:    domains,
		ports:      ports,
		containers: make(map[string]container),
	}
}

// SetContainer changes the state of a container, as when it crashes. It stays that way until the next deployment.
func (b *Backend) SetContainer(appID string, state domain.ContainerState, message string) error {
	b.lock.Lock()
	c, ok := b.containers[appID]
	c.State, c.Message = state, message
	if ok {
		b.containers[appID] = c
	}
	b.lock.Unlock()
	if !ok {
		return oops.Errorf("no container of app %s", appID)
	}
	b.events.Publish(&domain.ContainerEvent{ApplicationID: appID})
	return nil
}

func (b *Backend) Start(context.Context) error   { return nil }
func (b *Backend) Dispose(context.Context) error { return nil }

func (b *Backend) AvailableDomains() domain.AvailableDomainSlice { return b.domains }
func (b *Backend) AvailablePorts() domain.AvailablePortSlice     { return b.ports }

func (b *Backend) TLSTargetDomain(*domain.Website) (host string, ok bool) { return "", false }

func (b *Backend) ListenContainerEvents() (sub <-chan *domain.ContainerEvent, unsub func()) {
	return b.events.Subscribe()
}

func (b *Backend) Synchronize(_ context.Context, s *domain.DesiredState) error {
	b.lock.Lock()
	defer b.lock.Unlock()

	next := make(map[string]container, len(s.Runtime))
	for _, desired := range s.Runtime {
		app := desired.App
		// like the actual backends, which restart containers when the app was updated
		deployment := desired.ImageTag + "@" + app.UpdatedAt.String()
		c, ok := b.containers[app.ID]
		if !ok || c.deployment != deployment {
			c = container{
				Container:  domain.Container{ApplicationID: app.ID, State: domain.ContainerStateRunning},
				deployment: deployment,
			}
		}
		next[app.ID] = c
	}
	b.containers = next
	return nil
}

func (b *Backend) SynchronizeShared(context.Context, *domain.DesiredStateLeader) error { return nil }

func (b *Backend) GetContainer(_ context.Context, appID string) (*domain.Container, error) {
	b.lock.RLock()
	defer b.lock.RUnlock()
	c, ok := b.containers[appID]
	if !ok {
		return &domain.Container{ApplicationID: appID, State: domain.ContainerStateMissing}, nil
	}
	return &c.Container, nil
}

func (b *Backend) ListContainers(context.Context) ([]*domain.Container, error) {
	b.lock.RLock()
	defer b.lock.RUnlock()
	containers := make([]*domain.Container, 0, len(b.containers))
	for _, c := range b.containers {
		containers = append(containers, &c.Container)
	}
	return containers, nil
}

func (b *Backend) AttachContainer(context.Context, string, io.Reader, io.Writer, io.Writer) error {
	return oops.New("not supported by the fake")
}

func (b *Backend) ExecContainer(context.Context, string, []string, io.Reader, io.Writer, io.Writer) error {
	return oops.New("not supported by the fake")
}
