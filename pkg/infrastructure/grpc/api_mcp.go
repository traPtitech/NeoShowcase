package grpc

import (
	"context"

	"connectrpc.com/connect/v2"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/traPtitech/neoshowcase/pkg/domain/web"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
)

func (s *APIService) CreateMCPToken(ctx context.Context, req *pb.CreateMCPTokenRequest) (*pb.CreateMCPTokenResponse, error) {
	if s.mcp == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, "MCP is disabled")
	}
	key, err := s.mcp.Create(ctx, web.GetUser(ctx), req.Name, req.ApplicationIds, req.ReadBuilds, int(req.LifetimeDays))
	if err != nil {
		return nil, handleUseCaseError(err)
	}
	info, _ := connect.CallInfoForServerContext(ctx)
	info.ResponseHeader().Set("Cache-Control", "no-store")
	return &pb.CreateMCPTokenResponse{Token: key}, nil
}

func (s *APIService) GetMCPTokens(ctx context.Context, _ *emptypb.Empty) (*pb.GetMCPTokensResponse, error) {
	if s.mcp == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, "MCP is disabled")
	}
	tokens, err := s.mcp.List(ctx, web.GetUser(ctx).ID)
	if err != nil {
		return nil, handleUseCaseError(err)
	}
	res := &pb.GetMCPTokensResponse{}
	for _, t := range tokens {
		res.Tokens = append(res.Tokens, &pb.MCPToken{
			Id: t.ID, Name: t.Name, ApplicationIds: t.ApplicationIDs,
			ReadBuilds: t.ReadBuilds, ExpiresAt: timestamppb.New(t.ExpiresAt),
		})
	}
	return res, nil
}

func (s *APIService) RevokeMCPToken(ctx context.Context, req *pb.RevokeMCPTokenRequest) (*emptypb.Empty, error) {
	if s.mcp == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, "MCP is disabled")
	}
	if err := s.mcp.Revoke(ctx, web.GetUser(ctx).ID, req.Id); err != nil {
		return nil, handleUseCaseError(err)
	}
	return &emptypb.Empty{}, nil
}
