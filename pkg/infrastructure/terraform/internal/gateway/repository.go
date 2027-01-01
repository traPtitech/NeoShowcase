package gateway

import (
	"context"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

func GetOwnedRepositoryByURL(ctx context.Context, client pbconnect.APIServiceClient, repositoryURL string) (*pb.Repository, error) {
	response, err := client.GetRepositories(ctx, &pb.GetRepositoriesRequest{
		Scope: pb.GetRepositoriesRequest_MINE,
	})
	if err != nil {
		return nil, err
	}
	for _, repository := range response.GetRepositories() {
		if repository.GetUrl() == repositoryURL {
			return repository, nil
		}
	}
	return nil, nil
}
