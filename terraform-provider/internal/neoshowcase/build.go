package neoshowcase

import (
	"context"
	"fmt"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
)

func (c *Client) GetApplicationBuilds(ctx context.Context, applicationID string) ([]*pb.Build, error) {
	response, err := c.rpc.GetBuilds(ctx, &pb.ApplicationIdRequest{Id: applicationID})
	if err != nil {
		return nil, fmt.Errorf("get builds for NeoShowcase application %q: %w", applicationID, err)
	}
	return response.GetBuilds(), nil
}

func (c *Client) GetBuild(ctx context.Context, buildID string) (*pb.Build, error) {
	response, err := c.rpc.GetBuild(ctx, &pb.BuildIdRequest{BuildId: buildID})
	if err != nil {
		return nil, fmt.Errorf("get NeoShowcase build %q: %w", buildID, err)
	}
	return response, nil
}
