package neoshowcase

import "github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"

type Session struct {
	Client      *Client
	CurrentUser *pb.User
}
