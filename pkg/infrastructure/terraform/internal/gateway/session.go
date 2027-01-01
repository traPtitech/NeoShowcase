package gateway

import (
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

type Session struct {
	Client      pbconnect.APIServiceClient
	CurrentUser *pb.User
}
