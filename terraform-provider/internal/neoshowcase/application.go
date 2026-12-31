package neoshowcase

import (
	"context"
	"fmt"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
)

func (c *Client) CreateApplication(ctx context.Context, request *pb.CreateApplicationRequest) (*pb.Application, error) {
	response, err := c.rpc.CreateApplication(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("create NeoShowcase application: %w", err)
	}
	return response, nil
}

func (c *Client) GetApplication(ctx context.Context, applicationID string) (*pb.Application, error) {
	response, err := c.rpc.GetApplication(ctx, &pb.ApplicationIdRequest{Id: applicationID})
	if err != nil {
		return nil, fmt.Errorf("get NeoShowcase application %q: %w", applicationID, err)
	}
	return response, nil
}

func (c *Client) UpdateApplication(ctx context.Context, request *pb.UpdateApplicationRequest) error {
	_, err := c.rpc.UpdateApplication(ctx, request)
	if err != nil {
		return fmt.Errorf("update NeoShowcase application %q: %w", request.GetId(), err)
	}
	return nil
}

func (c *Client) DeleteApplication(ctx context.Context, applicationID string) error {
	_, err := c.rpc.DeleteApplication(ctx, &pb.ApplicationIdRequest{Id: applicationID})
	if err != nil {
		return fmt.Errorf("delete NeoShowcase application %q: %w", applicationID, err)
	}
	return nil
}

func (c *Client) GetApplicationEnvironmentVariables(ctx context.Context, applicationID string) ([]*pb.ApplicationEnvVar, error) {
	response, err := c.rpc.GetEnvVars(ctx, &pb.ApplicationIdRequest{Id: applicationID})
	if err != nil {
		return nil, fmt.Errorf("get NeoShowcase application %q environment variables: %w", applicationID, err)
	}
	return response.GetVariables(), nil
}

func (c *Client) SetApplicationEnvironmentVariable(ctx context.Context, applicationID, key, value string) error {
	_, err := c.rpc.SetEnvVar(ctx, &pb.SetApplicationEnvVarRequest{ApplicationId: applicationID, Key: key, Value: value})
	if err != nil {
		return fmt.Errorf("set NeoShowcase application %q environment variable %q: %w", applicationID, key, err)
	}
	return nil
}

func (c *Client) DeleteApplicationEnvironmentVariable(ctx context.Context, applicationID, key string) error {
	_, err := c.rpc.DeleteEnvVar(ctx, &pb.DeleteApplicationEnvVarRequest{ApplicationId: applicationID, Key: key})
	if err != nil {
		return fmt.Errorf("delete NeoShowcase application %q environment variable %q: %w", applicationID, key, err)
	}
	return nil
}

func (c *Client) StartApplication(ctx context.Context, applicationID string) error {
	_, err := c.rpc.StartApplication(ctx, &pb.ApplicationIdRequest{Id: applicationID})
	if err != nil {
		return fmt.Errorf("start NeoShowcase application %q: %w", applicationID, err)
	}
	return nil
}

func (c *Client) StopApplication(ctx context.Context, applicationID string) error {
	_, err := c.rpc.StopApplication(ctx, &pb.ApplicationIdRequest{Id: applicationID})
	if err != nil {
		return fmt.Errorf("stop NeoShowcase application %q: %w", applicationID, err)
	}
	return nil
}
