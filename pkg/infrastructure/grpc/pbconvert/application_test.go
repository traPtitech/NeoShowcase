package pbconvert_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pbconvert"
)

func TestFromPBUpdateApplicationRequest_Owners(t *testing.T) {
	t.Parallel()
	now := time.Now()

	t.Run("given owners replace the owners", func(t *testing.T) {
		t.Parallel()
		args := pbconvert.FromPBUpdateApplicationRequest(&pb.UpdateApplicationRequest{
			Id:       "app",
			OwnerIds: &pb.UpdateApplicationRequest_UpdateOwners{OwnerIds: []string{"u1", "u2"}},
		}, now)
		require.True(t, args.OwnerIDs.Valid)
		assert.Equal(t, []string{"u1", "u2"}, args.OwnerIDs.V)
	})

	t.Run("owners are left as they are unless given", func(t *testing.T) {
		t.Parallel()
		args := pbconvert.FromPBUpdateApplicationRequest(&pb.UpdateApplicationRequest{Id: "app"}, now)
		assert.False(t, args.OwnerIDs.Valid)
	})
}
