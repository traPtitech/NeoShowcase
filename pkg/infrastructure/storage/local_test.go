package storage

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
)

func TestLocalStorage(t *testing.T) {
	t.Parallel()
	s, err := NewLocalStorage(t.TempDir())
	require.NoError(t, err)

	const name = "buildlogs/some-build"
	require.NoError(t, s.Save(name, strings.NewReader("old, longer content")))
	require.NoError(t, s.Save(name, strings.NewReader("content")))

	r, err := s.Open(name)
	require.NoError(t, err)
	body, err := io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, r.Close())
	assert.Equal(t, "content", string(body))

	require.NoError(t, s.Delete(name))
	_, err = s.Open(name)
	require.ErrorIs(t, err, domain.ErrFileNotFound)
	require.ErrorIs(t, s.Delete(name), domain.ErrFileNotFound)
}
