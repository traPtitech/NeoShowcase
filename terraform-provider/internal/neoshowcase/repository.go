package neoshowcase

import (
	"context"
	"fmt"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
)

func (c *Client) CreateRepository(ctx context.Context, request *pb.CreateRepositoryRequest) (*pb.Repository, error) {
	response, err := c.rpc.CreateRepository(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("create NeoShowcase repository: %w", err)
	}
	return response, nil
}

func (c *Client) GetOwnedRepositoryByURL(ctx context.Context, repositoryURL string) (*pb.Repository, error) {
	response, err := c.rpc.GetRepositories(ctx, &pb.GetRepositoriesRequest{
		Scope: pb.GetRepositoriesRequest_MINE,
	})
	if err != nil {
		return nil, fmt.Errorf("list owned NeoShowcase repositories: %w", err)
	}
	for _, repository := range response.GetRepositories() {
		if repository.GetUrl() == repositoryURL {
			return repository, nil
		}
	}
	return nil, nil
}

func (c *Client) GetRepository(ctx context.Context, repositoryID string) (*pb.Repository, error) {
	response, err := c.rpc.GetRepository(ctx, &pb.RepositoryIdRequest{RepositoryId: repositoryID})
	if err != nil {
		return nil, fmt.Errorf("get NeoShowcase repository %q: %w", repositoryID, err)
	}
	return response, nil
}

func (c *Client) UpdateRepository(ctx context.Context, request *pb.UpdateRepositoryRequest) error {
	_, err := c.rpc.UpdateRepository(ctx, request)
	if err != nil {
		return fmt.Errorf("update NeoShowcase repository %q: %w", request.GetId(), err)
	}
	return nil
}

func (c *Client) DeleteRepository(ctx context.Context, repositoryID string) error {
	_, err := c.rpc.DeleteRepository(ctx, &pb.RepositoryIdRequest{RepositoryId: repositoryID})
	if err != nil {
		return fmt.Errorf("delete NeoShowcase repository %q: %w", repositoryID, err)
	}
	return nil
}
