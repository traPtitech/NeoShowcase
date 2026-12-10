package repoconvert

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/models"
	"github.com/traPtitech/neoshowcase/pkg/util/ds"
)

func TestToDomainWebsites_OrderedByURL(t *testing.T) {
	t.Parallel()
	row := func(id, fqdn, pathPrefix string) *models.Website {
		return &models.Website{ID: id, FQDN: fqdn, PathPrefix: pathPrefix, Authentication: models.WebsitesAuthenticationOff}
	}
	websites := toDomainWebsites([]*models.Website{
		row("1", "b.example.com", "/"),
		row("2", "a.example.com", "/v1"),
		row("3", "a.example.com", "/"),
	})
	assert.Equal(t, []string{"3", "2", "1"}, ds.Map(websites, func(w *domain.Website) string { return w.ID }))
}
